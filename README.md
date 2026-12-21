![ArgoOrbit](assets/argoorbit.svg)

# ArgoOrbit
GitOps Beyond Deployment

ArgoOrbit adds a searchable application inventory and a read-only resource tab to Argo CD. This development branch also contains an experimental Elasticsearch log search. See the [development status](docs/development/STATUS.md) for current evidence and the [implementation plan](PLAN.md) for product scope.

![Sample inventory](docs/screenshots/inventory-light.png)

## Build and validate
Run `npm ci && npm run build && npm test` in `ui/`. The extension uses the React runtime provided by Argo CD. Run `go test ./... && go build ./cmd/argoorbit` in `backend/`.

The [development checks](docs/development/QUALITY-GATES.md#clean-checkout-checks) list the pinned CI toolchain, local commands, and expected results.

## Try the extension in a disposable cluster
Build the extension image from the repository root with `docker build -f images/extension.Dockerfile -t registry.example.com/argoorbit-extension:0.1.0-dev.0 .`. Push it to your registry, then merge [the integration values](deploy/examples/argocd-values.yaml) into the existing Argo CD release, preserving other init containers and mounts. Set the image to your published digest and allow the init container to write its volume through the pod's fsGroup. Reconcile all server replicas. Open ArgoOrbit in the sidebar or the ArgoOrbit tab on a resource. Remove the added values to uninstall.

The extension image contains a dedicated installer that atomically replaces `/target/extension-argoorbit.js`. Use the default image entrypoint and a writable target volume. Existing deployments that override the previous `cp` command must remove that override before adopting this image.

## Historical log search
The Go service accepts HTTPS on 8443. Supply ARGOORBIT_CONFIG with the path to a mounted [configuration file](deploy/examples/elasticsearch.json), TLS_CERT_FILE and TLS_KEY_FILE with server certificate paths, and ARGOORBIT_PROXY_KEY with a random shared secret of at least 32 bytes. Set ELASTIC_API_KEY from a Secret and restrict its index privileges. SSL_CERT_FILE can point to a custom CA bundle. Use a private Service accessible only from Argo CD servers and configure their trust store for the serving certificate.

Enable server.enable.proxy.extension and register an extension named argoorbit with its HTTPS backend URL. Configure X-ArgoOrbit-Proxy-Key as a server-injected secret header. Grant extensions/invoke for argoorbit only to roles that need historical logs. The caller also needs applications/get. This dedicated extension permission is the historical-log entitlement, separate from Argo CD's native logs/get permission. [Argo CD RBAC](https://argo-cd.readthedocs.io/en/release-3.6/operator-manual/rbac/#the-extensions-resource) Search runs from the Application resource tab and returns at most 100 records from the past hour. Select exact-match keyword fields and a log message field retrievable via Elasticsearch fields. The operator grants an exact Application UID, immutable cluster UID and up to 16 Pod UIDs. The backend verifies the current identities before searching and again before returning records. Log messages may contain sensitive application output. Configure ingestion redaction before enabling access.

The log provider must return an explicit hit array, a completed search (`timed_out: false`), and zero failed shards. Partial, malformed, oversized (more than 2 MiB), or over-limit responses fail with HTTP 502. A complete search with no hits returns an empty array.

Set the header value in `argocd-cm` to a Secret key reference such as `'$argoorbit.proxy.key'`. Store the matching secret value under `argoorbit.proxy.key` in `argocd-secret` and supply the same value to the backend through its existing credentials Secret. [Argo CD proxy header configuration](https://argo-cd.readthedocs.io/en/release-3.6/developer-guide/extensions/proxy-extensions/#extensionsbackendservicesheadersvalue-string)

For any backend HTTPS endpoint using a private CA, create a ConfigMap in the ArgoOrbit release namespace with the PEM bundle at `ca.crt` and set the Helm value `providerCAConfigMap` to its name. Include the trusted Argo CD and Kubernetes API CA roots in the same backend bundle. Configure the Argo CD server's trust store separately for the ArgoOrbit service certificate. Restart the affected pods after replacing a trust bundle so the clients reload their roots.

### Ownership configuration and migration

The development backend supports directly tracked Pods and Pods owned by a ReplicaSet and Deployment in a named destination, for Applications in the configured Argo CD control namespace. Configure Argo CD with annotation or annotation+label resource tracking and set ArgoCDInstallationID to the installation ID (empty for an installation without an ID). Other controller types and Applications in other namespaces currently receive no log access. The backend requires matching resource-tree and live UIDs, a self-referencing tracking annotation on the direct Pod or root Deployment, and an unambiguous live owner chain for Deployment Pods. Deleting resources or conflicting tracking evidence deny the grant.

Populate ArgoCDURL and each Clusters.Server with the exact authenticated HTTPS origin (without a path or trailing slash). The server must match the Argo CD named cluster lookup. Obtain the expected cluster UID from that cluster's kube-system namespace and the Application and Pod UIDs from their respective live objects. Configure ClusterField to an exact-match keyword field containing that same immutable cluster UID from trusted ingestion. Existing alias-valued cluster fields must be migrated before enabling logs for this backend.

Supply ARGOORBIT_ARGOCD_READ_TOKEN in an existing Secret with dedicated Argo CD application get permissions for the granted apps and cluster get for the configured servers. Each Clusters.TokenEnv names a separate Kubernetes read token beginning with ARGOORBIT_KUBE_TOKEN_. Its RBAC requires get for the exact granted Pod names in the destination namespace and get for the kube-system namespace. For a Deployment Pod, grant get for its specific ReplicaSet (replicasets.apps) and Deployment (deployments.apps) names as well. No list or write verbs are required for these checks. Use the chart's ownershipCredentialsSecret to mount these values as environment variables. Provide short-lived credentials using the approved Secret management workflow and restart the backend after rotating credentials or grants.

Existing static-only grants fail startup until migrated. Before deploying the new image, disable the log proxy, update the immutable grant and collector field, verify the scoped credentials and CA bundle, and restart the backend. Re-enable the proxy in the disposable fixture after validation. If rolling back to an older backend, keep historical logs disabled. The resolver denies the entire request if any granted Pod is missing or fails a live check, and it does not cache ownership results. Each verification pass has a three-second deadline and the request has a ten-second deadline. Separate authorities cannot provide an atomic transaction across the provider query; changes observed during the second verification suppress the response.

Limit log search to disposable environments with synthetic data until host isolation is qualified. Use an Argo CD version patched for [GHSA-fjhc-m6c2-3224](https://github.com/argoproj/argo-cd/security/advisories/GHSA-fjhc-m6c2-3224), and keep the backend private to Argo CD. Each log grant requires a named Application destination (`spec.destination.name`) that matches the configured `Cluster`. Server-address destinations, conflicting destination headers, and repeated identity headers receive HTTP 403. Inventory can still display Applications that use `spec.destination.server`.

## Status
No Argo CD version or Kubernetes distribution has completed runtime qualification. Elasticsearch support is experimental with explicit grants and live direct Pod and Deployment ownership checks. Metrics, Loki, Hubble, events, alerts, Trivy, Kyverno, interactive topology, release publishing and offline validation remain open. No published images or supported chart release are available. Apache-2.0 is proposed pending owner approval.

## Development chart and offline transfer
Create the three existing configuration and credential resources named in charts/argoorbit/values.yaml. Build and push both image definitions to a registry accessible from the disposable cluster. Install the backend with `helm upgrade --install argoorbit ./charts/argoorbit -n argocd --set-string image=REGISTRY/argoorbit-backend@sha256:DIGEST` after substituting its real registry and digest. Configure the extension init image separately. For disconnected installations, set BACKEND_IMAGE and EXTENSION_IMAGE to published digest references and run `bash scripts/offline.sh pack transfer` from the repository root. Transfer the directory using a trusted channel, verify the manifest independently, and run `bash transfer/offline.sh import transfer`. Mirror the imported platform-specific tags listed in images.txt to the internal registry and update both image references. End-to-end offline deployment remains unverified.
