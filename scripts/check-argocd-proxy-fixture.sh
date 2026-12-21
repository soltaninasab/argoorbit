#!/usr/bin/env bash
set -euo pipefail
umask 077

: "${KUBECONFIG:?Use the disposable Kind kubeconfig}"
: "${KIND_CLUSTER:?Set the disposable Kind cluster name}"
api_server=$(kubectl config view --minify -o jsonpath='{.clusters[0].cluster.server}')
if [[ $(kubectl config current-context) != "kind-$KIND_CLUSTER" || "$api_server" != https://127.0.0.1:* ]]; then
  printf 'Expected the disposable Kind context with a loopback API\n' >&2
  exit 1
fi
repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
# shellcheck source=scripts/fixtures/deploy-logs.sh
source "$repo_root/scripts/fixtures/deploy-logs.sh"
cd "${ARGOORBIT_HOST_FIXTURE:?Set the fixture directory with its TLS certificate}"
deploy_log_fixture "$repo_root"

kubectl -n argocd patch configmap argocd-cmd-params-cm --type merge \
  --patch '{"data":{"server.enable.proxy.extension":"true"}}'
kubectl -n argocd patch configmap argocd-cm --type merge --patch-file /dev/stdin <<'YAML'
data:
  application.resourceTrackingMethod: annotation
  accounts.fixture-viewer: apiKey
  accounts.fixture-no-invoke: apiKey
  accounts.fixture-ownership-reader: apiKey
  extension.config.argoorbit-fixture: |
    services:
    - url: https://argocd-server.argocd.svc
  extension.config.argoorbit-log-fixture: |
    services:
    - url: https://argoorbit-logs.argocd.svc
      headers:
      - name: X-ArgoOrbit-Proxy-Key
        value: '$argoorbit.fixture.proxy'
YAML
kubectl -n argocd patch configmap argocd-rbac-cm --type merge --patch-file /dev/stdin <<'YAML'
data:
  policy.default: role:fixture-empty
  policy.csv: |
    p, fixture-viewer, applications, get, default/fixture-visible, allow
    p, fixture-viewer, applications, get, default/fixture-ownership, allow
    p, fixture-viewer, applications, get, default/fixture-url, allow
    p, fixture-viewer, applications, get, default/fixture-wrong-cluster, allow
    p, fixture-viewer, applications, get, default/fixture-wrong-project, allow
    p, fixture-viewer, extensions, invoke, argoorbit-fixture, allow
    p, fixture-viewer, extensions, invoke, argoorbit-log-fixture, allow
    p, fixture-no-invoke, applications, get, default/fixture-visible, allow
    p, fixture-ownership-reader, applications, get, default/fixture-ownership, allow
    p, fixture-ownership-reader, clusters, get, https://kubernetes.default.svc, allow
YAML
cat tls.crt argoorbit-logs.crt > proxy-ca.crt
kubectl -n argocd create configmap fixture-proxy-trust --from-file=ca.crt=proxy-ca.crt
kubectl -n argocd patch deployment argocd-server --patch-file /dev/stdin <<'YAML'
spec:
  template:
    spec:
      containers:
      - name: argocd-server
        env:
        - name: SSL_CERT_FILE
          value: /fixture-trust/ca.crt
        volumeMounts:
        - name: fixture-proxy-trust
          mountPath: /fixture-trust
          readOnly: true
      volumes:
      - name: fixture-proxy-trust
        configMap:
          name: fixture-proxy-trust
YAML
kubectl -n argocd rollout status deployment/argocd-server --timeout=120s

for app in fixture-visible fixture-hidden fixture-url fixture-wrong-cluster fixture-wrong-project; do
  destination='name: in-cluster'
  if [[ "$app" == fixture-url ]]; then
    destination='server: https://kubernetes.default.svc'
  fi
  kubectl -n argocd apply -f - <<YAML
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: $app
  annotations:
    argocd.argoproj.io/skip-reconcile: "true"
spec:
  project: default
  source:
    repoURL: https://fixture.invalid/repository.git
    path: .
  destination:
    $destination
    namespace: default
YAML
done

kubectl -n argocd port-forward --address=127.0.0.1 svc/argocd-server 18443:443 > proxy-port-forward.log 2>&1 &
forward_pid=$!
trap 'kill "$forward_pid" "${provider_pid:-}" "${logs_pid:-}" 2>/dev/null || true' EXIT
base=https://127.0.0.1:18443
client=(curl --silent --show-error --cacert tls.crt --connect-timeout 3 --max-time 10)
admin_password=$(kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath='{.data.password}' | base64 --decode)
admin_token=$(jq -nc --arg password "$admin_password" '{username:"admin",password:$password}' |
  "${client[@]}" --fail --retry 8 --retry-connrefused --retry-max-time 30 \
    -H 'Content-Type: application/json' --data-binary @- "$base/api/v1/session" | jq -er .token)
unset admin_password

mint_token() {
  "${client[@]}" --fail --oauth2-bearer "$admin_token" -H 'Content-Type: application/json' \
    --data '{"expiresIn":600}' "$base/api/v1/account/$1/token" | jq -er .token
}
viewer=$(mint_token fixture-viewer)
no_invoke=$(mint_token fixture-no-invoke)

proxy_request() {
  "${client[@]}" -H "Cookie: argocd.token=$1" -H 'Argocd-Project-Name: default' \
    -H "Argocd-Application-Name: argocd:$2" "${@:4}" "$base/extensions/$3"
}

version_route=argoorbit-fixture/api/version
proxy_request "$viewer" fixture-visible "$version_route" --fail |
  jq -er '(.Version // .version) | split("+")[0] | select(. == "v3.6.7")'
printf 'Authorized application and extension request passed\n'

denied_app=$(proxy_request "$viewer" fixture-hidden "$version_route" --output /dev/null --write-out '%{http_code}')
"${client[@]}" --fail --oauth2-bearer "$no_invoke" "$base/api/v1/applications/fixture-visible" |
  jq -e '.metadata.name == "fixture-visible"' > /dev/null
denied_extension=$(proxy_request "$no_invoke" fixture-visible "$version_route" --output /dev/null --write-out '%{http_code}')
printf 'Denied application status %s\nDenied extension status %s\n' "$denied_app" "$denied_extension"
test "$denied_app" = 401
test "$denied_extension" = 401

provider_count() {
  curl -fsS --cacert fixture-log-provider.crt --noproxy '*' --connect-timeout 3 --max-time 5 \
    --retry 4 --retry-connrefused --resolve fixture-log-provider.argocd.svc:19443:127.0.0.1 \
    https://fixture-log-provider.argocd.svc:19443/fixture-count
}

# shellcheck source=scripts/fixtures/check-ownership.sh
source "$repo_root/scripts/fixtures/check-ownership.sh"
check_ownership_fixture "$repo_root" "$base" "$version_route" "${client[@]}"

kubectl -n argocd port-forward --address=127.0.0.1 svc/fixture-log-provider 19443:443 > provider-port-forward.log 2>&1 &
provider_pid=$!
kubectl -n argocd port-forward --address=127.0.0.1 svc/argoorbit-logs 20443:443 > logs-port-forward.log 2>&1 &
logs_pid=$!
log_route='argoorbit-log-fixture/v1/logs?q=scope-probe'
test "$(provider_count)" = 0
"${client[@]}" --fail --oauth2-bearer "$viewer" "$base/api/v1/account/can-i/logs/get/default/fixture-ownership" |
  jq -e '.value == "no"' >/dev/null
"${client[@]}" --fail --oauth2-bearer "$viewer" "$base/api/v1/account/can-i/extensions/invoke/argoorbit-log-fixture" |
  jq -e '.value == "yes"' >/dev/null
printf 'Historical log entitlement uses the dedicated proxy extension invoke permission
'
proxy_request "$viewer" fixture-ownership "$log_route" --fail |
  jq -e '. == [{time:["2026-01-01T00:00:00Z"],message:["scope-probe fixture record"]}]' > /dev/null
test "$(provider_count)" = 1
printf 'Scoped log request returned one projected fixture record\n'

denied_url=$(proxy_request "$viewer" fixture-url "$log_route" --output /dev/null --write-out '%{http_code}')
denied_cluster=$(proxy_request "$viewer" fixture-wrong-cluster "$log_route" --output /dev/null --write-out '%{http_code}')
denied_project=$(proxy_request "$viewer" fixture-wrong-project "$log_route" --output /dev/null --write-out '%{http_code}')
denied_log_app=$(proxy_request "$viewer" fixture-hidden "$log_route" --output /dev/null --write-out '%{http_code}')
denied_log_extension=$(proxy_request "$no_invoke" fixture-visible "$log_route" --output /dev/null --write-out '%{http_code}')
denied_direct=$(curl --silent --show-error --cacert argoorbit-logs.crt --noproxy '*' --connect-timeout 3 --max-time 5 \
  --resolve argoorbit-logs.argocd.svc:20443:127.0.0.1 --output /dev/null --write-out '%{http_code}' \
  https://argoorbit-logs.argocd.svc:20443/v1/logs)
printf 'Log denials URL=%s cluster=%s project=%s app=%s extension=%s direct=%s\n' \
  "$denied_url" "$denied_cluster" "$denied_project" "$denied_log_app" "$denied_log_extension" "$denied_direct"
test "$denied_url" = 403
test "$denied_cluster" = 403
test "$denied_project" = 403
test "$denied_log_app" = 401
test "$denied_log_extension" = 401
test "$denied_direct" = 403
test "$(provider_count)" = 1
printf 'Denied requests made zero additional provider calls\n'
check_log_ingress

check_ownership_churn "$viewer" "$log_route" "$base" "${client[@]}"
unset admin_token
