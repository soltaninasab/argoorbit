# Compatibility

| Surface | Verified development evidence | Limitation |
| --- | --- | --- |
| Go backend | Ubuntu 24.04 CI and the OCI build use Go 1.26.12. The module declares Go 1.24. The Linux amd64 fixture passed. | Supported compiler, platform and release image qualification remain open. |
| Frontend | Ubuntu 24.04 CI and the OCI builder use Node 24.24.0. The source and copied extension bundle registration tests pass. | React 19.3.1 in the preview is a development fixture. Argo CD supplies the real runtime. |
| Argo CD | Argo CD 3.6.7 served native version and Secret-backed ArgoOrbit log proxy requests over trusted HTTPS on the disposable CI host. Its scoped Application and resource-tree API reads returned matching UIDs. Use a patched version for experimental logs, including upstream patch versions 3.4.19, 3.5.13 or 3.6.7 in those branches. | Host registration at root and subpath, product enforcement of live ownership and release support remain open. Baseline log scopes support named destinations only. [Upstream advisory](https://github.com/argoproj/argo-cd/security/advisories/GHSA-fjhc-m6c2-3224) |
| Helm and Kubernetes | Development chart `0.1.0-dev.0` linted, rendered and packaged with Helm 3.22.2 on Windows x64 and Ubuntu 24.04. The exact package with a private provider CA installed and passed ingress checks on Kind 0.33.0 with Kubernetes 1.35.8. | Chart upgrade/rollback and a supported Kubernetes/CNI matrix remain open. Helm 3 security support ends February 10, 2027. [Helm 3 support timeline](https://helm.sh/blog/helm-v3-end-of-life/) |
| Elasticsearch | The packaged handler reached a synthetic TLS endpoint with the exact query, expected API key, and configured field mapping. | Elasticsearch versions, vendor authentication and log ingestion remain to be qualified against a real instance. |
| OCI and offline | Both local development images build and execute on Linux amd64. Base image indexes include Linux amd64 and arm64 descriptors. The static Go extension installer passes copy, replacement and read-only failure checks with networking disabled. | ARM64 execution, published release digests, mirrors and disconnected install require qualification. Overrides of the historical `cp` init command must be removed before using the new installer image. |

The FMRA versions named in `AGENTS.md` are historical context. Any private or production environment qualification requires owner authorization.

The backend module is `github.com/A-Soltani255/argoorbit/backend`, and the development chart defaults to `ghcr.io/a-soltani255/argoorbit-backend:0.1.0-dev.0`. Decisions on the public module path and OCI destinations are tracked in [M1-02](ROADMAP.md#prioritized-backlog). Use an explicitly built image in disposable installations.
