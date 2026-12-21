# Quality gates

Run commands at the repository root unless a directory is specified. Pin the environment when reproducing results. Record the revision or tested diff, tool versions, test configuration, observed result, limitations and artifact digest in [EVIDENCE.md](EVIDENCE.md). Use the result definitions from [AGENTS.md](../../AGENTS.md). An observed subset cannot pass a broader gate.

## Clean checkout checks

Install Git, Node 24.24.0 with its bundled npm 11.21.3, Go 1.26.12 with a C compiler on a race-supported platform, and Helm 3.22.2. Check the [PR workflow](../../.github/workflows/ci.yml) for current pins and the [Helm release](https://github.com/helm/helm/releases/tag/v3.22.2) for per-platform checksums. The commands below use Bash and start at the checkout root.

```bash
set -euo pipefail
scratch=$(mktemp -d)
(cd ui && npm ci && npm run build && npm test)
(
  cd backend
  export GOTOOLCHAIN=local
  unformatted=$(gofmt -l .)
  if [[ -n "$unformatted" ]]; then
    printf 'Run gofmt on these files:\n%s\n' "$unformatted" >&2
    exit 1
  fi
  go vet ./...
  go test -race ./...
  go build -o "$scratch/" ./...
)
```

The Ubuntu `source` job runs Go with the race detector. If a local Go installation lacks CGO and a suitable compiler, record local race as blocked and use the PR job for that result.

```bash
set -euo pipefail
chart=charts/argoorbit
scratch=$(mktemp -d)
helm lint "$chart" --strict
helm template argoorbit "$chart" --namespace argocd > "$scratch/source.yaml"
helm package "$chart" --destination "$scratch"
shopt -s nullglob
packages=("$scratch"/*.tgz)
test "${#packages[@]}" -eq 1
helm show chart "${packages[0]}"
helm template argoorbit "${packages[0]}" --namespace argocd > "$scratch/package.yaml"
diff -u "$scratch/source.yaml" "$scratch/package.yaml"
sha256sum "${packages[0]}"
```

The `helm` job verifies the Linux Helm archive before executing it. Render equivalence covers the default chart values and release identity. The reported digest identifies the archive from that run. Archive reproducibility, schema and policy checks, and cluster lifecycle have separate gates.

The [Argo CD fixture workflow](../../.github/workflows/argocd-fixture.yml) creates a single-use Kind 0.33.0 cluster with Kubernetes 1.35.8 on Ubuntu 24.04. It verifies the digest-pinned Argo CD 3.6.7 deployment over certificate-validated HTTPS and removes the cluster on job exit. [The proxy fixture test](../../scripts/check-argocd-proxy-fixture.sh) checks the version route, installs the packaged backend, and exercises `/v1/logs` through the Secret-backed Argo CD proxy against a synthetic TLS provider. The provider accepts the exact scope and search filters and counts search attempts.

Require the authorized named destination to return the projected fixture record and make exactly one provider call. Expect 401 from Argo CD for app and extension RBAC denials, and 403 from the ArgoOrbit backend for an incompatible destination, project, or cluster and for a direct request without its proxy credentials. After those requests the count must still be one. The ingress cases require a successful in-cluster control connection followed by a timed-out backend connection for a same-namespace pod with an unrelated label and for a matching label in another namespace. The successful proxy request verifies ingress from the allowed Argo CD server pod. Application and ownership lifecycle qualification belongs to M2-02.

M2-02 adds `scripts/fixtures/check-ownership.sh` to the same hosted fixture. It reconciles a pinned synthetic Pod manifest and checks the scoped reader's Application and resource-tree UIDs, scoped cluster lookup, separate live Kubernetes identity reads, denied unrelated reads, and Application recreation. The direct Pod resolver fixture installs the backend with the observed Application, cluster and Pod UIDs and checks the actual log route after Pod deletion and Application recreation. The Deployment increment adds a synthetic Deployment and verifies two granted Pods, exact scoped reads of their live identities and the named ReplicaSet and Deployment, and managed Pod churn. The lifecycle sequence requires independently observed authorization again after revoking and restoring reader permissions, changing and restoring tracking, and recreating and explicitly regranting a same-name Application. The recreated Application must retain both Pod UIDs while access is denied. Provider counts must remain unchanged for each denial, and the fixture checks the distinct native log and proxy extension permissions. Require the exact provider query to carry the immutable cluster UID. The Go TLS authority tests additionally isolate identity mismatches, authority failure, stale tracking and ownership loss during provider work.

## Gate matrix

| Gate | Command or scenario | Pass condition |
| --- | --- | --- |
| G01 Source hygiene | `git diff --check`; `gofmt -l ./backend`; in `ui/`, `npm run build`; in `backend/`, `go vet ./...`. Run the equivalent cached and commit-range diff checks before and after commit. | No whitespace, Go formatting, type or vet errors; diff contains intended paths only. |
| G02 Builds | In `ui/`, `npm ci`, then `npm run build`. In `backend/`, `go build ./...`. From the repository root, run `docker build -f images/backend.Dockerfile -t argoorbit-backend:ci .` and `bash scripts/check-extension-image.sh` on a disposable Linux Docker runner. The extension check executes the image's init command as its declared non-root user and checks the copied bundle. The Argo CD fixture installs the locally built backend. | Locked builds, valid copied extension registration, and a working packaged backend. Preserve base index digests and record local image IDs and the bundle hash. Perform qualification separately on exact candidate artifacts and supported platforms. |
| G03 Tests | In `backend/`, `go test ./...`, including `go test -run TestLogProviderResponse -v ./cmd/argoorbit`, and `go test -race ./...` on a supported CGO/runner configuration. In `ui/`, `npm test` against a freshly built bundle, then `npm run test:e2e` with a supported Chromium executable. | All scoped tests pass. Preview is a separate result from Argo CD host testing. Browser tests write screenshots, so run in a disposable checkout or snapshot. |
| G04 Authorization | `go test -run '^(TestLogScope|TestAuthoritativeLogScope|TestDeploymentOwnedLogScope|TestOwnershipConfig|TestOwnershipRejectsSharedClusterIdentity|TestOwnershipCancellation)$' -v ./cmd/argoorbit` in `backend/`. Run the Argo CD fixture workflow for native proxy RBAC, exact scoped logs, Secret injection and denied-request call counts. Qualify authoritative identities and churn in [M2-02](ROADMAP.md#prioritized-backlog). | Only authorized requests return matching records. Wrong or ambiguous scope, churn, and direct unauthorized access cannot yield results or provider calls. |
| G05 Browser and host | Build extension image, install via [sample integration values](../../deploy/examples/argocd-values.yaml) in a disposable pinned Argo CD host, and cover root path and subpath. Inspect browser console/network, navigation, error/empty/disabled states, keyboard, and cross-application display. | Asset registration and same-origin routing work across both root settings with no host runtime, lifecycle or critical accessibility defects. |
| G06 Helm and Kubernetes | Run the chart commands in [clean checkout checks](#clean-checkout-checks) or inspect the `helm` PR job, which runs checksum-pinned KubeLinter 0.8.3 on default and one-replica/private-CA package renders. In M7 qualify schema, variants, policy and exact-package install, upgrade, rollback and uninstall in disposable Kubernetes. | Commands succeed, the source and package render equivalently, manifests meet schema/policy, and the exact package passes the lifecycle suite. |
| G07 Security and supply chain | In `ui/`, run `npm audit --json` on the committed lockfile. In `backend/` with Go 1.26.12, `GOTOOLCHAIN=local go install golang.org/x/vuln/cmd/govulncheck@v1.11.0`, then run `govulncheck ./...`. After the two development builds, `bash scripts/scan-ci-images.sh argoorbit-backend:ci argoorbit-extension:ci` scans the local image filesystems with pinned Grype and records the database state. The history job executes checksum-pinned Gitleaks 8.30.1 with `gitleaks git --no-banner --redact=100 --log-opts=HEAD .` over full reachable history. Review source, licenses and provenance separately. | Source advisory and secret-history commands exit successfully. The image scan fails on High and Critical findings and reports the rest. Full qualification requires all applicable checks against the exact release candidate and triage of findings and coverage gaps. |
| G08 Performance | Establish workload, hardware, budget and repeatable benchmark/profile commands in M10. Exercise startup, latency, provider load, concurrency, CPU/memory and bundle/UI behavior. | Evidence meets agreed budgets with repeatable inputs and reveals overload behavior. |
| G09 Reliability | In the disposable stack, observe health, bounded overload, upstream timeout/failure, replica restart and graceful termination. Add exact fixture commands in M11. | Recovery in stated bounds; optional provider failures are isolated and diagnostics are usable without exposing secrets or logs. |
| G10 Air gap | With approved candidate image digests, run `bash scripts/offline.sh pack <transfer-dir>`, then `bash <transfer-dir>/offline.sh verify <transfer-dir>` and `bash <transfer-dir>/offline.sh import <transfer-dir>` in the target test environment. Install from a private mirror with public network access disabled. | Verified inventory and digests, reproducible disconnected install and smoke tests with no public runtime fetch. |
| G11 Documentation | Verify relative Markdown references and documented build/render commands. Validate installation, API, configuration and recovery steps against the actual candidate in M13. | Links, commands and examples work with stated prerequisites, versions, privileges and limitations. |
| G12 Release candidate | M14 defines a pinned, approval-gated dry-run for exact artifacts, version alignment, chart attachment, SBOM, checksums, provenance and candidate install. | Every required artifact is tested and traceable to the same candidate without publishing. |
| G13 Review | `git diff --stat`, `git diff --check`, and `git diff --cached` or exact commit comparison. Inspect source-to-tests behavior, security impact, file scope, docs and compatibility. Obtain independent release review before M15. | Scoped review records limitations and all unresolved findings; independent release review complete at release gate. |
| G14 Final qualification | Run the full matrix at the exact candidate revision and artifact digests. Reconcile support claims and scorecard, then request owner readiness decision. | All required gates pass for declared scope, no release blockers, and all fourteen scores independently justified. |
