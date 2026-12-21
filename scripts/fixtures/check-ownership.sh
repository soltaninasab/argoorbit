# shellcheck shell=bash
# Sourced by the disposable proxy fixture. No production credentials are used.

check_ownership_fixture() {
  local repo_root=$1 base=$2 version_route=$3
  local -a client=("${@:4}")
  local revision reader app_uid pod_uid cluster_uid denied_app denied_tree denied_extension
  local managed_pod managed_uid rs_name rs_uid dep_uid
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
  kubectl -n default rollout status deployment/ownership-fixture-deployment --timeout=90s
  managed_pod=$(kubectl -n default get pod -l app=ownership-fixture-deployment -o jsonpath='{.items[0].metadata.name}')
  managed_uid=$(kubectl -n default get pod "$managed_pod" -o jsonpath='{.metadata.uid}')
  rs_name=$(kubectl -n default get pod "$managed_pod" -o jsonpath='{.metadata.ownerReferences[0].name}')
  rs_uid=$(kubectl -n default get replicaset "$rs_name" -o jsonpath='{.metadata.uid}')
  dep_uid=$(kubectl -n default get deployment ownership-fixture-deployment -o jsonpath='{.metadata.uid}')
  test -n "$managed_uid" && test -n "$rs_uid" && test -n "$dep_uid"
  reader=$(mint_token fixture-ownership-reader)
  app_uid=$(kubectl -n argocd get application fixture-ownership -o jsonpath='{.metadata.uid}')
  pod_uid=$(kubectl -n default get pod ownership-fixture-pod -o jsonpath='{.metadata.uid}')
  cluster_uid=$(kubectl get namespace kube-system -o jsonpath='{.metadata.uid}')
  test -n "$app_uid" && test -n "$pod_uid" && test -n "$cluster_uid"

  "${client[@]}" --fail --oauth2-bearer "$reader" \
    "$base/api/v1/applications/fixture-ownership?appNamespace=argocd" |
    jq -e --arg uid "$app_uid" '.metadata.uid == $uid and .metadata.namespace == "argocd" and .spec.project == "default" and .spec.destination.name == "in-cluster" and .spec.destination.namespace == "default"' >/dev/null
  local attempt
  for attempt in {1..15}; do
    if "${client[@]}" --fail --oauth2-bearer "$reader" \
      "$base/api/v1/applications/fixture-ownership/resource-tree?appNamespace=argocd" |
      jq -e --arg direct "$pod_uid" --arg managed "$managed_uid" --arg rs "$rs_uid" --arg dep "$dep_uid" '
        any(.nodes[]; .kind == "Pod" and .namespace == "default" and .name == "ownership-fixture-pod" and .uid == $direct) and
        any(.nodes[]; .kind == "Pod" and .namespace == "default" and .uid == $managed) and
        any(.nodes[]; .kind == "ReplicaSet" and .namespace == "default" and .uid == $rs) and
        any(.nodes[]; .kind == "Deployment" and .namespace == "default" and .uid == $dep)' >/dev/null; then
      break
    fi
    test "$attempt" -lt 15 || return 1
    sleep 2
  done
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
  check_live_identity "$pod_uid" "$cluster_uid" "$managed_pod" "$managed_uid" "$rs_name" "$rs_uid" "$dep_uid"
  install_log_backend "$repo_root" "$app_uid" "$pod_uid" "$cluster_uid" "$reader" "$managed_uid"
  printf 'Scoped ownership API returned the current Application and managed Pod UIDs; independent kube-system UID was available\n'
}

# Each lifecycle denial starts from a verified authorization and asserts that
# the provider count remains unchanged. Restoring/regranting is fixture-only.
check_ownership_churn() {
  local viewer=$1 log_route=$2 base=$3 old_app new_app direct_uid managed_uid managed_pod reader
  local -a client=("${@:4}")
  local expected=1
  old_app=$(kubectl -n argocd get application fixture-ownership -o jsonpath='{.metadata.uid}')
  direct_uid=$(kubectl -n default get pod ownership-fixture-pod -o jsonpath='{.metadata.uid}')
  managed_pod=$(kubectl -n default get pod -l app=ownership-fixture-deployment -o jsonpath='{.items[0].metadata.name}')
  managed_uid=$(kubectl -n default get pod "$managed_pod" -o jsonpath='{.metadata.uid}')
  reader=$(mint_token fixture-ownership-reader)

  kubectl -n default delete rolebinding fixture-deployment-read
  wait_owner_read no
  test "$(proxy_request "$viewer" fixture-ownership "$log_route" --output /dev/null --write-out '%{http_code}')" = 403
  test "$(provider_count)" = "$expected"
  printf 'Revoked Deployment read authority was denied without provider access
'
  kubectl -n default create rolebinding fixture-deployment-read --role=fixture-deployment-read --serviceaccount=default:fixture-owner-read
  wait_owner_read yes
  check_restored_log "$viewer" "$log_route" "$((++expected))"

  kubectl -n argocd patch application fixture-ownership --type merge \
    --patch '{"spec":{"syncPolicy":{"automated":{"enabled":false}}}}'
  kubectl -n default annotate pod ownership-fixture-pod --overwrite \
    argocd.argoproj.io/tracking-id=foreign:/Pod:default/ownership-fixture-pod
  test "$(kubectl -n default get pod ownership-fixture-pod -o jsonpath='{.metadata.uid}')" = "$direct_uid"
  test "$(proxy_request "$viewer" fixture-ownership "$log_route" --output /dev/null --write-out '%{http_code}')" = 403
  test "$(provider_count)" = "$expected"
  printf 'Reassigned Pod tracking was denied without provider access
'
  kubectl -n default annotate pod ownership-fixture-pod --overwrite \
    argocd.argoproj.io/tracking-id=fixture-ownership:/Pod:default/ownership-fixture-pod
  wait_owned_pods "$base" "$reader" "$direct_uid" "$managed_uid" "${client[@]}"
  check_restored_log "$viewer" "$log_route" "$((++expected))"

  kubectl -n argocd delete application fixture-ownership --wait=true --timeout=30s
  kubectl -n argocd create -f ownership-application.yaml
  kubectl -n argocd wait --for=jsonpath='{.status.sync.status}'=Synced application/fixture-ownership --timeout=120s
  new_app=$(kubectl -n argocd get application fixture-ownership -o jsonpath='{.metadata.uid}')
  test "$new_app" != "$old_app"
  test "$(kubectl -n default get pod ownership-fixture-pod -o jsonpath='{.metadata.uid}')" = "$direct_uid"
  test "$(kubectl -n default get pod "$managed_pod" -o jsonpath='{.metadata.uid}')" = "$managed_uid"
  wait_owned_pods "$base" "$reader" "$direct_uid" "$managed_uid" "${client[@]}"
  test "$(proxy_request "$viewer" fixture-ownership "$log_route" --output /dev/null --write-out '%{http_code}')" = 403
  test "$(provider_count)" = "$expected"
  printf 'Recreated Application with unchanged Pod UIDs was denied without provider access
'

  # Deliberately regrant the new Application UID so the final Pod churn case
  # cannot pass merely because the Application grant is stale.
  jq --arg uid "$new_app" '.Applications["argocd:fixture-ownership"].ApplicationUID = $uid' config.json > regrant.json
  kubectl -n argocd create configmap argoorbit-config --from-file=config.json=regrant.json --dry-run=client -o yaml |
    kubectl -n argocd apply -f -
  kubectl -n argocd rollout restart deployment/argoorbit-logs
  kubectl -n argocd rollout status deployment/argoorbit-logs --timeout=90s
  check_regranted_log "$viewer" "$log_route" "$((++expected))"

  kubectl -n default delete pod "$managed_pod" --wait=true --timeout=60s
  test "$(kubectl -n argocd get application fixture-ownership -o jsonpath='{.metadata.uid}')" = "$new_app"
  test "$(kubectl -n default get pod ownership-fixture-pod -o jsonpath='{.metadata.uid}')" = "$direct_uid"
  test "$(proxy_request "$viewer" fixture-ownership "$log_route" --output /dev/null --write-out '%{http_code}')" = 403
  test "$(provider_count)" = "$expected"
  printf 'Deleted Deployment Pod UID was denied without provider access
'
}

wait_owner_read() {
  local expected=$1 attempt actual
  for attempt in {1..15}; do
    actual=$(kubectl -n default auth can-i get deployments.apps/ownership-fixture-deployment \
      --as=system:serviceaccount:default:fixture-owner-read || true)
    if [[ "$actual" == "$expected" ]]; then
      return 0
    fi
    sleep 1
  done
  printf 'Deployment read authority did not reach expected state: %s
' "$expected" >&2
  return 1
}

wait_owned_pods() {
  local base=$1 reader=$2 direct_uid=$3 managed_uid=$4 attempt
  local -a client=("${@:5}")
  for attempt in {1..15}; do
    if "${client[@]}" --fail --oauth2-bearer "$reader" \
      "$base/api/v1/applications/fixture-ownership/resource-tree?appNamespace=argocd" |
      jq -e --arg direct "$direct_uid" --arg managed "$managed_uid" '
        any(.nodes[]; .kind == "Pod" and .uid == $direct) and
        any(.nodes[]; .kind == "Pod" and .uid == $managed)' >/dev/null; then
      return 0
    fi
    sleep 2
  done
  printf 'Expected Pod UIDs did not return to the Application resource tree
' >&2
  return 1
}

check_restored_log() {
  local viewer=$1 log_route=$2 expected=$3
  proxy_request "$viewer" fixture-ownership "$log_route" --fail |
    jq -e '. == [{time:["2026-01-01T00:00:00Z"],message:["scope-probe fixture record"]}]' >/dev/null
  test "$(provider_count)" = "$expected"
  printf 'Authorized log access restored with the expected provider count
'
}

check_regranted_log() {
  local viewer=$1 log_route=$2 expected=$3 attempt status count
  local before=$((expected - 1))
  # The proxy may briefly retain an unavailable backend endpoint after rollout.
  # Retry only HTTP 502 with no additional provider call; other results fail.
  for attempt in {1..10}; do
    status=$(proxy_request "$viewer" fixture-ownership "$log_route" --output regrant-response.json --write-out '%{http_code}')
    count=$(provider_count)
    if [[ "$status" == 200 ]]; then
      test "$count" = "$expected"
      jq -e '. == [{time:["2026-01-01T00:00:00Z"],message:["scope-probe fixture record"]}]' regrant-response.json >/dev/null
      printf 'Authorized log access restored after deliberate regrant
'
      return 0
    fi
    if [[ "$status" != 502 || "$count" != "$before" ]]; then
      printf 'Unexpected regrant response: HTTP %s, provider count %s
' "$status" "$count" >&2
      return 1
    fi
    printf 'Backend rollout transition: HTTP 502 without provider access (attempt %s)
' "$attempt"
    sleep 1
  done
  printf 'Backend did not recover within the regrant retry bound
' >&2
  return 1
}

check_live_identity() {
  local pod_uid=$1 cluster_uid=$2 managed_pod=$3 managed_uid=$4 rs_name=$5 rs_uid=$6 dep_uid=$7 token server
  local -a kube_client
  local path
  kubectl -n default create serviceaccount fixture-owner-read
  kubectl -n default create role fixture-owner-read --verb=get --resource=pods --resource-name=ownership-fixture-pod --resource-name="$managed_pod"
  kubectl -n default create rolebinding fixture-owner-read --role=fixture-owner-read --serviceaccount=default:fixture-owner-read
  kubectl -n default create role fixture-rs-read --verb=get --resource=replicasets.apps --resource-name="$rs_name"
  kubectl -n default create rolebinding fixture-rs-read --role=fixture-rs-read --serviceaccount=default:fixture-owner-read
  kubectl -n default create role fixture-deployment-read --verb=get --resource=deployments.apps --resource-name=ownership-fixture-deployment
  kubectl -n default create rolebinding fixture-deployment-read --role=fixture-deployment-read --serviceaccount=default:fixture-owner-read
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
  "${kube_client[@]}" --fail "$server/api/v1/namespaces/default/pods/$managed_pod" |
    jq -e --arg uid "$managed_uid" --arg owner "$rs_uid" '.metadata.uid == $uid and any(.metadata.ownerReferences[]; .uid == $owner and .kind == "ReplicaSet" and .controller)' >/dev/null
  "${kube_client[@]}" --fail "$server/apis/apps/v1/namespaces/default/replicasets/$rs_name" |
    jq -e --arg uid "$rs_uid" --arg owner "$dep_uid" '.metadata.uid == $uid and any(.metadata.ownerReferences[]; .uid == $owner and .kind == "Deployment" and .controller)' >/dev/null
  "${kube_client[@]}" --fail "$server/apis/apps/v1/namespaces/default/deployments/ownership-fixture-deployment" |
    jq -e --arg uid "$dep_uid" '.metadata.uid == $uid and .metadata.annotations["argocd.argoproj.io/tracking-id"] == "fixture-ownership:apps/Deployment:default/ownership-fixture-deployment"' >/dev/null
  for path in /api/v1/namespaces/default/pods /api/v1/namespaces/default/secrets /api/v1/namespaces/default /apis/apps/v1/namespaces/default/deployments /apis/apps/v1/namespaces/default/replicasets; do
    test "$("${kube_client[@]}" --output /dev/null --write-out '%{http_code}' "$server$path")" = 403
  done
  printf 'Live scoped Kubernetes reads matched the direct Pod, Deployment Pod, ReplicaSet, Deployment and kube-system UIDs and denied unrelated lists and namespace reads\n'
}
