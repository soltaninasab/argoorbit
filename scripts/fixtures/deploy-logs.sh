# shellcheck shell=bash
# Sourced by check-argocd-proxy-fixture.sh after it verifies the cluster.

deploy_log_fixture() {
  local repo_root=$1
  local app

  mkdir -p provider-image chart
  create_ownership_repository
  CGO_ENABLED=0 GOTOOLCHAIN=local go build -trimpath -o provider-image/provider "$repo_root/scripts/fixtures/log-provider.go"
  docker build -t argoorbit-log-provider:ci -f - provider-image <<'DOCKERFILE'
FROM scratch
COPY --chmod=0555 provider /provider
COPY --chmod=0555 fixture.git /repo/fixture.git
USER 65532:65532
ENTRYPOINT ["/provider"]
DOCKERFILE
  docker build -t argoorbit-backend:ci -f "$repo_root/images/backend.Dockerfile" "$repo_root"
  docker image inspect argoorbit-backend:ci --format 'ArgoOrbit backend image ID {{.Id}}'
  kind load docker-image --name "$KIND_CLUSTER" argoorbit-backend:ci argoorbit-log-provider:ci

  openssl rand -hex 32 | tr -d '\n' > proxy.key
  openssl rand -hex 32 | tr -d '\n' > elastic.key
  for app in argoorbit-logs fixture-log-provider; do
    openssl req -x509 -newkey rsa:2048 -noenc -days 1 -subj "/CN=$app.argocd.svc" \
      -addext "subjectAltName=DNS:$app.argocd.svc" -keyout "$app.key" -out "$app.crt" 2>/dev/null
    kubectl -n argocd create secret tls "$app-tls" --key="$app.key" --cert="$app.crt"
  done
  kubectl -n argocd create secret generic argoorbit-credentials \
    --from-file=ARGOORBIT_PROXY_KEY=proxy.key --from-file=ELASTIC_API_KEY=elastic.key
  kubectl -n argocd create secret generic fixture-provider-credentials --from-file=ELASTIC_API_KEY=elastic.key
  jq -n --rawfile key proxy.key '{stringData:{"argoorbit.fixture.proxy":$key}}' |
    kubectl -n argocd patch secret argocd-secret --type merge --patch-file /dev/stdin
  kubectl -n argocd apply -f - <<'YAML'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: fixture-log-provider
spec:
  replicas: 1
  selector:
    matchLabels: {app: fixture-log-provider}
  template:
    metadata:
      labels: {app: fixture-log-provider}
    spec:
      automountServiceAccountToken: false
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
        seccompProfile: {type: RuntimeDefault}
      containers:
      - name: provider
        image: argoorbit-log-provider:ci
        imagePullPolicy: Never
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          capabilities: {drop: ["ALL"]}
        envFrom:
        - secretRef: {name: fixture-provider-credentials}
        readinessProbe:
          httpGet: {path: /healthz, port: 8443, scheme: HTTPS}
        volumeMounts:
        - {name: tls, mountPath: /tls, readOnly: true}
      volumes:
      - name: tls
        secret: {secretName: fixture-log-provider-tls}
---
apiVersion: v1
kind: Service
metadata:
  name: fixture-log-provider
spec:
  selector: {app: fixture-log-provider}
  ports: [{name: https, port: 443, targetPort: 8443}]
YAML
  kubectl -n argocd rollout status deployment/fixture-log-provider --timeout=90s
}

install_log_backend() {
  local repo_root=$1 app_uid=$2 pod_uid=$3 cluster_uid=$4 reader=$5 managed_uid=$6
  cat fixture-log-provider.crt tls.crt fixture-kube-ca.crt > backend-ca.crt
  kubectl -n argocd create configmap argoorbit-provider-ca --from-file=ca.crt=backend-ca.crt
  printf '%s' "$reader" > argo-read.token
  kubectl -n argocd create secret generic ownership-read \
    --from-file=ARGOORBIT_ARGOCD_READ_TOKEN=argo-read.token \
    --from-file=ARGOORBIT_KUBE_TOKEN_IN_CLUSTER=kube-read.token
  kubectl -n argocd set env deployment/fixture-log-provider \
    "FIXTURE_POD_UID=$pod_uid" "FIXTURE_CLUSTER_UID=$cluster_uid" "FIXTURE_MANAGED_UID=$managed_uid"
  kubectl -n argocd rollout status deployment/fixture-log-provider --timeout=90s

  jq -n --arg app "$app_uid" --arg pod "$pod_uid" --arg managed "$managed_uid" --arg cluster "$cluster_uid" '
    def grant($project; $alias):
      {Project:$project,Cluster:$alias,Namespace:"default",ApplicationUID:$app,ClusterUID:$cluster,PodUIDs:[$pod,$managed]};
    def destination:
      {Server:"https://kubernetes.default.svc",UID:$cluster,TokenEnv:"ARGOORBIT_KUBE_TOKEN_IN_CLUSTER"};
    {Endpoint:"https://fixture-log-provider.argocd.svc",Index:"fixture-logs",TimeField:"timestamp",
     MessageField:"message",ClusterField:"cluster",NamespaceField:"namespace",PodUIDField:"pod_uid",
     ArgoCDURL:"https://argocd-server.argocd.svc",ArgoCDNamespace:"argocd",
     Clusters:{"in-cluster":destination,"another-cluster":destination},
     Applications:{"argocd:fixture-ownership":grant("default"; "in-cluster"),
       "argocd:fixture-visible":grant("default"; "in-cluster"),
       "argocd:fixture-hidden":grant("default"; "in-cluster"),
       "argocd:fixture-url":grant("default"; "in-cluster"),
       "argocd:fixture-wrong-cluster":grant("default"; "another-cluster"),
       "argocd:fixture-wrong-project":grant("another-project"; "in-cluster")}}' > config.json
  kubectl -n argocd create configmap argoorbit-config --from-file=config.json
  helm package "$repo_root/charts/argoorbit" --destination chart
  packages=(chart/*.tgz)
  test "${#packages[@]}" -eq 1
  sha256sum "${packages[0]}"
  helm install argoorbit-logs "${packages[0]}" --namespace argocd --wait --timeout 90s \
    --set-string image=argoorbit-backend:ci --set replicas=1 \
    --set-string tlsSecret=argoorbit-logs-tls --set-string providerCAConfigMap=argoorbit-provider-ca \
    --set-string ownershipCredentialsSecret=ownership-read
}

create_ownership_repository() {
  mkdir -p ownership-source
  cat > ownership-source/pod.yaml <<'YAML'
apiVersion: v1
kind: Pod
metadata:
  name: ownership-fixture-pod
spec:
  automountServiceAccountToken: false
  securityContext:
    runAsNonRoot: true
    runAsUser: 65532
    seccompProfile: {type: RuntimeDefault}
  containers:
  - name: sleeper
    image: docker.io/library/redis@sha256:de4d18872bf67ad0bd62224a712263975ca1d53b9b1d0d5d076082e7fa887890
    command: [sleep, "3600"]
    securityContext:
      allowPrivilegeEscalation: false
      readOnlyRootFilesystem: true
      capabilities: {drop: ["ALL"]}
    resources:
      requests: {cpu: 10m, memory: 16Mi}
      limits: {cpu: 100m, memory: 64Mi}
YAML
  cat > ownership-source/deployment.yaml <<'YAML'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: ownership-fixture-deployment
spec:
  replicas: 1
  selector:
    matchLabels: {app: ownership-fixture-deployment}
  template:
    metadata:
      labels: {app: ownership-fixture-deployment}
    spec:
      automountServiceAccountToken: false
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
        seccompProfile: {type: RuntimeDefault}
      containers:
      - name: sleeper
        image: docker.io/library/redis@sha256:de4d18872bf67ad0bd62224a712263975ca1d53b9b1d0d5d076082e7fa887890
        command: [sleep, "3600"]
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          capabilities: {drop: ["ALL"]}
        resources:
          requests: {cpu: 10m, memory: 16Mi}
          limits: {cpu: 100m, memory: 64Mi}
YAML
  git -C ownership-source init --initial-branch=main
  git -C ownership-source add pod.yaml deployment.yaml
  git -C ownership-source -c user.name='ArgoOrbit fixture' -c user.email=fixture@example.invalid commit -m 'Synthetic ownership fixture'
  git clone --bare ownership-source provider-image/fixture.git
  git --git-dir=provider-image/fixture.git update-server-info
}

check_log_ingress() {
  local backend_ip
  backend_ip=$(kubectl -n argocd get pods -l app.kubernetes.io/instance=argoorbit-logs \
    -o jsonpath='{.items[0].status.podIP}')
  kubectl -n argocd exec deploy/fixture-log-provider -- /provider check-ingress "$backend_ip"
  kubectl create namespace argoorbit-fixture-other
  kubectl -n argoorbit-fixture-other apply -f - <<YAML
apiVersion: batch/v1
kind: Job
metadata:
  name: check-log-ingress
spec:
  backoffLimit: 0
  activeDeadlineSeconds: 30
  template:
    metadata:
      labels: {app.kubernetes.io/name: argocd-server}
    spec:
      restartPolicy: Never
      automountServiceAccountToken: false
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
        seccompProfile: {type: RuntimeDefault}
      containers:
      - name: probe
        image: argoorbit-log-provider:ci
        imagePullPolicy: Never
        args: [check-ingress, "$backend_ip"]
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          capabilities: {drop: ["ALL"]}
YAML
  if ! kubectl -n argoorbit-fixture-other wait --for=condition=complete job/check-log-ingress --timeout=40s; then
    kubectl -n argoorbit-fixture-other logs job/check-log-ingress >&2
    return 1
  fi
  kubectl -n argoorbit-fixture-other logs job/check-log-ingress
  printf 'Ingress denied for an unlabeled pod and a matching label in another namespace\n'
}
