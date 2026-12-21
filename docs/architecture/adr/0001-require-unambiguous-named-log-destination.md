# ADR 0001 — Require unambiguous named destinations for historical logs

**Status** Accepted for the experimental M0 backend.

The static grant's `Cluster` is a name used both for comparison with proxy context and for the Elasticsearch filter. Argo CD exposes named and server-address destinations separately. The application list displays either form. The static log grant has no trusted name-to-server mapping. [Argo CD proxy contract](https://argo-cd.readthedocs.io/en/release-3.4/developer-guide/extensions/proxy-extensions/) · [Upstream security advisory](https://github.com/argoproj/argo-cd/security/advisories/GHSA-fjhc-m6c2-3224)

Require one value for the proxy credential, Application, project, and cluster name. Deny any request containing the target-cluster URL header. Deny before querying Elasticsearch. A valid named grant retains its existing privilege and query. Operators testing log search must use a patched Argo CD proxy and synthetic data in a disposable environment. The upstream minimum patch levels are security prerequisites, with no ArgoOrbit support claim.

Mapping URLs to names with browser-supplied data would cross the authority boundary. An authoritative destination and ownership resolver would need a stable cluster identifier, scoped credentials, and lifecycle validation. That design is deferred to M2. If this change interrupts an experimental install, disable the log proxy registration while adjusting the test configuration. Preserve fail-closed behavior during rollback.
