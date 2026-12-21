# Sourced by the disposable proxy fixture. No production credentials are used.

check_ownership_fixture() {
  local base=$1 version_route=$2
  local -a client=("${@:3}")
  local revision reader app_uid pod_uid cluster_uid denied_app denied_tree denied_extension
  local repo_url=https://fixture-log-provider.argocd.svc/repo/fixture.git
  revision=$(git -C ownership-source rev-parse HEAD)
  jq -n --rawfile cert fixture-log-provider.crt '{data:{"fixture-log-provider.argocd.svc":$cert}}' |
    kubectl -n argocd patch configmap argocd-tls-certs-cm --type merge --patch-file /dev/stdin
  kubectl -n argocd rollout restart deployment/argocd-repo-server
  kubectl -n argocd rollout status deployment/argocd-repo-server --timeout=90s
  kubectl -n argocd apply -f - <<YAML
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
  denied_app=$("${client[@]}" --oauth2-bearer "$reader" --output /dev/null --write-out '%{http_code}' \
    "$base/api/v1/applications/fixture-hidden?appNamespace=argocd")
  denied_tree=$("${client[@]}" --oauth2-bearer "$reader" --output /dev/null --write-out '%{http_code}' \
    "$base/api/v1/applications/fixture-hidden/resource-tree?appNamespace=argocd")
  denied_extension=$(proxy_request "$reader" fixture-ownership "$version_route" --output /dev/null --write-out '%{http_code}')
  printf 'Scoped ownership reader: unrelated app=%s tree=%s extension=%s\n' "$denied_app" "$denied_tree" "$denied_extension"
  test "$denied_app" = 403
  test "$denied_tree" = 403
  test "$denied_extension" = 401
  test "$(provider_count)" = 1
  printf 'Scoped ownership API returned the current Application and managed Pod UIDs; independent kube-system UID was available\n'
}
