# shellcheck shell=bash
# Sourced by the disposable proxy fixture. No production credentials are used.

check_ownership_fixture() {
  local repo_root=$1 base=$2 version_route=$3
  local -a client=("${@:4}")
  local revision reader app_uid pod_uid cluster_uid denied_app denied_tree denied_extension
  local repo_url=https://fixture-log-provider.argocd.svc/repo/fixture.git
  revision=$(git -C ownership-source rev-parse HEAD)
  jq -n --rawfile cert fixture-log-provider.crt '{data:{"fixture-log-provider.argocd.svc":$cert}}' |
    kubectl -n argocd patch configmap argocd-tls-certs-cm --type merge --patch-file /dev/stdin
  kubectl -n argocd rollout restart deployment/argocd-repo-server
  kubectl -n argocd rollout status deployment/argocd-repo-server --timeout=90s
  cat > ownership-application.yaml <<YAML
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: fixture-ownership
spec:
  project: default
  source:
    repoURL: $repo_url
    targetRevision: $revision
    path: .
  destination:
    name: in-cluster
    namespace: default
  syncPolicy:
    automated:
      prune: false
      selfHeal: true
YAML
  kubectl -n argocd apply -f ownership-application.yaml
  if ! kubectl -n argocd wait --for=jsonpath='{.status.sync.status}'=Synced application/fixture-ownership --timeout=120s; then
    kubectl -n argocd get application fixture-ownership -o json | jq '{status:.status.sync.status,conditionTypes:[.status.conditions[]?.type]}' >&2
    return 1
  fi
  kubectl -n default wait --for=condition=Ready pod/ownership-fixture-pod --timeout=60s
  reader=$(mint_token fixture-ownership-reader)
  app_uid=$(kubectl -n argocd get application fixture-ownership -o jsonpath='{.metadata.uid}')
  pod_uid=$(kubectl -n default get pod ownership-fixture-pod -o jsonpath='{.metadata.uid}')
  cluster_uid=$(kubectl get namespace kube-system -o jsonpath='{.metadata.uid}')
  test -n "$app_uid" && test -n "$pod_uid" && test -n "$cluster_uid"

  "${client[@]}" --fail --oauth2-bearer "$reader" \
    "$base/api/v1/applications/fixture-ownership?appNamespace=argocd" |
    jq -e --arg uid "$app_uid" '.metadata.uid == $uid and .metadata.namespace == "argocd" and .spec.project == "default" and .spec.destination.name == "in-cluster" and .spec.destination.namespace == "default"' >/dev/null
  "${client[@]}" --fail --oauth2-bearer "$reader" \
    "$base/api/v1/applications/fixture-ownership/resource-tree?appNamespace=argocd" |
    jq -e --arg uid "$pod_uid" 'any(.nodes[]; .kind == "Pod" and .namespace == "default" and .name == "ownership-fixture-pod" and .uid == $uid)' >/dev/null
  "${client[@]}" --fail --oauth2-bearer "$reader" \
    "$base/api/v1/clusters/in-cluster?id.type=name" |
    jq -e '.name == "in-cluster" and .server == "https://kubernetes.default.svc"' >/dev/null
  denied_app=$("${client[@]}" --oauth2-bearer "$reader" --output /dev/null --write-out '%{http_code}' \
    "$base/api/v1/applications/fixture-hidden?appNamespace=argocd")
  denied_tree=$("${client[@]}" --oauth2-bearer "$reader" --output /dev/null --write-out '%{http_code}' \
    "$base/api/v1/applications/fixture-hidden/resource-tree?appNamespace=argocd")
  denied_extension=$(proxy_request "$reader" fixture-ownership "$version_route" --output /dev/null --write-out '%{http_code}')
  printf 'Scoped ownership reader: unrelated app=%s tree=%s extension=%s\n' "$denied_app" "$denied_tree" "$denied_extension"
  test "$denied_app" = 403
  test "$denied_tree" = 403
  test "$denied_extension" = 401
  check_live_identity "$pod_uid" "$cluster_uid"
  install_log_backend "$repo_root" "$app_uid" "$pod_uid" "$cluster_uid" "$reader"
  printf 'Scoped ownership API returned the current Application and managed Pod UIDs; independent kube-system UID was available\n'
}

check_ownership_churn() {
  local viewer=$1 log_route=$2 base=$3 old_app old_pod current
  local -a client=("${@:4}")
  old_app=$(kubectl -n argocd get application fixture-ownership -o jsonpath='{.metadata.uid}')
  old_pod=$(kubectl -n default get pod ownership-fixture-pod -o jsonpath='{.metadata.uid}')
  kubectl -n default delete pod ownership-fixture-pod --wait=true --timeout=60s
  test "$(proxy_request "$viewer" fixture-ownership "$log_route" --output /dev/null --write-out '%{http_code}')" = 403
  test "$(provider_count)" = 1
  current=$(kubectl -n default get pod ownership-fixture-pod --ignore-not-found -o jsonpath='{.metadata.uid}')
  test "$current" != "$old_pod"
  printf 'Deleted or replaced Pod UID was denied without provider access
'
  kubectl -n argocd delete application fixture-ownership --wait=true --timeout=30s
  kubectl -n argocd create -f ownership-application.yaml
  "${client[@]}" --fail --oauth2-bearer "$(mint_token fixture-ownership-reader)" \
    "$base/api/v1/applications/fixture-ownership?appNamespace=argocd" |
    jq -e --arg old "$old_app" '.metadata.uid != $old and (.metadata.uid | length > 0) and .metadata.name == "fixture-ownership"' >/dev/null
  test "$(proxy_request "$viewer" fixture-ownership "$log_route" --output /dev/null --write-out '%{http_code}')" = 403
  test "$(provider_count)" = 1
  printf 'Recreated Application was denied without provider access
'
}

check_live_identity() {
  local pod_uid=$1 cluster_uid=$2 token server
  local -a kube_client
  kubectl -n default create serviceaccount fixture-owner-read
  kubectl -n default create role fixture-owner-read --verb=get --resource=pods --resource-name=ownership-fixture-pod
  kubectl -n default create rolebinding fixture-owner-read --role=fixture-owner-read --serviceaccount=default:fixture-owner-read
  kubectl create clusterrole fixture-cluster-id-read --verb=get --resource=namespaces --resource-name=kube-system
  kubectl create clusterrolebinding fixture-cluster-id-read --clusterrole=fixture-cluster-id-read --serviceaccount=default:fixture-owner-read
  token=$(kubectl -n default create token fixture-owner-read --duration=10m)
  printf '%s' "$token" > kube-read.token
  server=$(kubectl config view --minify -o jsonpath='{.clusters[0].cluster.server}')
  kubectl config view --raw --minify --flatten -o jsonpath='{.clusters[0].cluster.certificate-authority-data}' | base64 --decode > fixture-kube-ca.crt
  kube_client=(curl --silent --show-error --connect-timeout 3 --max-time 10 --cacert fixture-kube-ca.crt --oauth2-bearer "$token")
  "${kube_client[@]}" --fail "$server/api/v1/namespaces/default/pods/ownership-fixture-pod" |
    jq -e --arg uid "$pod_uid" '.metadata.uid == $uid and .metadata.deletionTimestamp == null and .metadata.annotations["argocd.argoproj.io/tracking-id"] == "fixture-ownership:/Pod:default/ownership-fixture-pod" and (.metadata.ownerReferences // [] | length) == 0' >/dev/null
  "${kube_client[@]}" --fail "$server/api/v1/namespaces/kube-system" |
    jq -e --arg uid "$cluster_uid" '.metadata.uid == $uid' >/dev/null
  for path in /api/v1/namespaces/default/pods /api/v1/namespaces/default/secrets /api/v1/namespaces/default; do
    test "$("${kube_client[@]}" --output /dev/null --write-out '%{http_code}' "$server$path")" = 403
  done
  printf 'Live scoped Kubernetes reads matched the Pod and kube-system UIDs and denied unrelated lists and namespace reads\n'
}
