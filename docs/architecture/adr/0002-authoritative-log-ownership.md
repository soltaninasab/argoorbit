# ADR 0002 — Authoritative ownership for log grants

**Status** Accepted for the current-ownership-only contract on 2026-12-21. The owner approved scoped authoritative read access. Implementation and qualification remain in progress.

The experimental M0 grant keys map a namespace and Application name to a project, a destination name and static Pod UIDs. A recreated Application can reuse that name and project. A destination name can be rebound to another cluster. The provider query needs evidence for the current Application UID, destination binding and Pod ownership before this feature can be qualified.

## Proposed first supported contract

Limit the first qualified version to logs for Pods that an authoritative lookup currently associates with the granted Application. Bind authorization to the Argo CD instance, Application namespace/name and UID, project, destination namespace, an immutable cluster identity and Pod UID. Before querying the provider, compare the verified proxy context and grant with the current Application and destination. Intersect configured Pod UIDs with the current resource tree and require the collector's trusted cluster identity to match. Fail closed before provider work when the authorities disagree, return incomplete data or become unavailable.

The candidate reads are the namespaced Application and its resource tree via the private Argo CD API, with a dedicated credential scoped to configured applications. Establish freshness and ownership semantics for the tree before relying on it. Confirm how native RBAC and the extension privilege combine for sensitive log access. Argo CD 3.6.7 exposes resource-tree nodes with optional UIDs and relationships. Its internal cluster ID is excluded from the public API, so the cluster-name-to-ID binding needs a separate verified source. Keep that source under operator control and give the backend a read-only identity view. Reading credential-bearing Argo CD cluster Secrets falls outside this proposal. [Pinned Argo CD endpoint](https://github.com/argoproj/argo-cd/blob/803c55c4f03d8800ec228b9c24dd302c23df2ec1/server/application/application.proto) · [Pinned Argo CD identity types](https://github.com/argoproj/argo-cd/blob/803c55c4f03d8800ec228b9c24dd302c23df2ec1/pkg/apis/application/v1alpha1/types.go)

For Argo CD 3.6.7, the Application GET uses a Kubernetes client read. ResourceTree instead authorizes via the informer and loads the application's resource view, which is cached by Application identity name. Treat it as a candidate ownership view requiring independent live confirmation, including the Pod UID, deletion state and current resource tracking or owner chain. A cluster alias lookup exposes a server address but no immutable cluster ID. The disposable fixture tests a separately authorized Kubernetes read of the `kube-system` namespace UID as an identity signal, and verifies a named Argo CD cluster's server. Production must bind the alias and the authenticated Kubernetes endpoint to the expected identity and reject uncertainty or rebinding. [Pinned Argo CD Application API implementation](https://github.com/argoproj/argo-cd/blob/803c55c4f03d8800ec228b9c24dd302c23df2ec1/server/application/application.go) · [Pinned cluster API implementation](https://github.com/argoproj/argo-cd/blob/803c55c4f03d8800ec228b9c24dd302c23df2ec1/server/cluster/cluster.go)

## Owner decision and validation

The approved first contract removes access when current ownership can no longer be verified. This affects operators who currently use static grants for completed or deleted Pods. Verify a stable cluster identity source in a disposable fixture. Any later retained-ownership design requires separate approval, including expiry, revocation and tenant isolation.

The acceptance cases cover Application recreation at the same name, project or namespace reassignment, cluster alias rebinding, Pod replacement, stale or missing resource-tree data, denial of direct backend access and the intended entitlement for log viewing. Assert exact provider-call counts and test concurrent ownership changes without a shared cross-tenant cache. Publish grant migration and rollback guidance before declaring compatibility. During rollback keep the log proxy disabled if the earlier backend lacks the validated ownership checks.

## Direct Pod resolver increment

The first implementation limits grants to Applications in the configured Argo CD control namespace and directly tracked Pods without owner references. The operator sets the expected installation ID, Application UID and kube-system namespace UID, exact Argo CD and destination Kubernetes HTTPS origins, and a dedicated destination token. The collector's cluster field must carry that immutable UID. A grant contains at most 16 unique Pod UIDs. Old static-only grants fail startup.

The resolver reads the Application, named cluster server, live cluster identity, resource tree and each live Pod through scoped HTTPS reads. A self-referencing tracking annotation and installation ID must match. Any unavailable, stale or mismatched identity denies the request before provider work; a second read pass after successful provider work suppresses records if ownership changed. The handler retains the eight per-replica slots and uses three-second verification and ten-second overall deadlines. No ownership cache is used. Because these are separate authorities, the checks cannot make a transactional assertion across the search. An operator must control tracking configuration, resource mutation privileges, collector attribution and grants.

Controller-owned Pods, Applications in other namespaces, and additional lifecycle and entitlement cases remain unfinished. The next increment must validate a bounded live controller owner chain with exact UID and tracking identity, avoiding broad read permissions.

## Deployment owner-chain increment

The next implementation accepts the fixed Pod → ReplicaSet → Deployment relationship. It requires exactly one controller reference at each child, apps/v1 owner references, same-namespace tree entries and exact live object names and UIDs. It verifies root tracking and installation identity and rejects conflicting child tracking. It rejects deleting or untracked ancestors, ambiguous or unknown controllers and missing scoped reads. Only exact named ReplicaSet and Deployment get permissions are needed. No general traversal, list permission or dynamic API discovery is added.

This keeps the explicit Pod UID grant and fail-closed behavior on churn. Other workload controllers remain denied pending scoped qualification.

## Historical-log entitlement

The dedicated proxy extension invoke permission and the native Application get permission jointly authorize entering the historical-log route. The operator must grant the extension permission only to roles entitled to historical logs, independently of native logs/get. The scoped authority reader has neither extension invoke nor log access. The disposable fixture checks the viewer's effective permissions through the Argo CD account authorization API and requires the positive log response and denied app/extension cases. [Argo CD RBAC](https://argo-cd.readthedocs.io/en/release-3.6/operator-manual/rbac/#the-extensions-resource)

A namespace UID identifies the live cluster in the tested environment. Restoring or cloning a cluster from shared etcd state can preserve object identities. Configuration rejects reuse of a cluster UID or reader credential variable across distinct granted Kubernetes endpoints. Operators must ensure distinct collector cluster identities even for clusters outside the granted configuration, and must not ingest cloned identities into the same provider scope.
