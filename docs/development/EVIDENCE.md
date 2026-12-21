# Validation evidence

## 2026-12-18 baseline

- Branch `feat/argoorbit-initial-release`, initially clean after cloning into the empty workspace. Baseline `f087746bc7d5513c9111d65b0e14ad95e0916e3f`, base `c4354841f5d6e305023a80212cced06ba542a7e9`. `git log --all --oneline --decorate`, `git diff --stat origin/main...HEAD`, `git ls-files` and the GitHub PR API show four commits, one shared base commit, and an open draft whose head equals the development ref. The repo had no Git tags or GitHub releases. [Draft PR #1](https://github.com/soltaninasab/argoorbit/pull/1)
- Reviewed all tracked implementation surfaces. Go stdlib HTTPS service and handler test, React/TS registrations and CSS, npm manifest/lock, browser fixtures, Actions workflow, Helm values/templates, integration examples, OCI builds, offline shell script, README, product plan and screenshots. No tracked license, `SECURITY.md`, values schema, release automation, or nested `AGENTS.md` at baseline. See the [architecture and trust boundaries](../architecture/BASELINE.md).
- CI is `pull_request`/manual, Ubuntu runner, `contents: read`, and version-tagged Actions. Source jobs cover Go and UI. Package/host/security/offline jobs are absent. The GitHub Actions runs and jobs APIs showed successful exact-head source steps for `npm ci && npm run build && npm test` and `go vet ./... && go test -race ./... && go build ./...`. [Baseline source job](https://github.com/soltaninasab/argoorbit/actions/runs/50348123614/job/155317983629)

| Gate subset | Exact check and environment | Result |
| --- | --- | --- |
| G01–G03 frontend | Windows x64, Node 26.15.0, npm 11.21.3, in `ui/` run `npm ci`, `npm run build`, `npm test`. | **PASS.** TypeScript and esbuild completed, one registration test passed. npm 11.21.3 flagged esbuild's install-script policy, and the build and tests completed with the locked binary. |
| G02–G03 Go CI | Ubuntu source job on exact baseline SHA; `go vet ./... && go test -race ./... && go build ./...`, in `backend/`. | **PASS.** CI reported successful step. This is GitHub runner evidence. |
| G03 Go baseline local | Windows x64, Go 1.25.5. In `backend/` from the baseline snapshot, `go test -count=1 ./...`. | **PASS.** The original handler test passed with its local TLS fixture. |
| G03 preview browser | Windows x64, Edge 159.0.4402.55, Playwright 1.66.0. Set `CHROMIUM_PATH` to the installed Edge executable and ran `npm run test:e2e` in `ui/` in a baseline `git archive f087746` snapshot with the baseline bundle and installed locked dependencies. | **PASS.** 2 tests covering inventory query/project filtering across light/dark preview themes. Screenshots were written to the snapshot. G05 remains **BLOCKED**. |
| G06 chart lint/render/package | Windows x64 Helm v3.19.4+g7cfb6e4. Ran `helm lint charts/argoorbit --strict`, `helm template argoorbit charts/argoorbit --namespace argocd`, `helm package charts/argoorbit --destination <scratch-dir>`, and `helm show chart <scratch-dir>/argoorbit-0.1.0-dev.0.tgz`. | **PASS.** Chart `0.1.0-dev.0` packaged with SHA-256 `8fc7580bd629a322572d7705b273075c401c03e889c327bf927454a398ec35d9` for this execution. Cluster lifecycle subset **BLOCKED**. |
| G07 npm advisories | In `ui/`, `npm audit --json` using npm 11.21.3 and the npm registry. | **PASS.** Registry audit reported zero advisories at execution. Broader security gates remain open. |

## 2026-12-18 M0-01

Validated the handler worktree diff recorded as [`e9150d2`](https://github.com/soltaninasab/argoorbit/commit/e9150d2e95b4244e5db7028e710c8722ada5b181). The Windows x64 Go 1.25.5 toolchain came from the official Go module proxy and matched Go's checksum database. The provider fixture used local HTTPS and synthetic data. For the current combined source and documentation revision, see [draft PR checks](https://github.com/soltaninasab/argoorbit/pull/1/checks).

| Gate subset | Exact check | Result |
| --- | --- | --- |
| G01 Go hygiene | In `backend/`, `gofmt -l .` and `go vet ./...`. | **PASS.** No unformatted files or vet errors. |
| G02 Go source build | In `backend/`, `go build ./...`. | **PASS.** Build succeeded with Go 1.25.5. |
| G03/G04 handler regression | In `backend/`, `go test -count=1 -v ./...`. | **PASS.** 12 authorization subtests. The authorized request reached the provider with exact scope and query filters and only returned projected fields. Denials made zero provider requests. |
| G03 local race | In `backend/`, `go test -race ./...`. | **BLOCKED** on Windows. Command rejected the local CGO-disabled environment, and a suitable C compiler was unavailable. Use the Ubuntu PR race check for exact-head evidence. |
| G11 documentation links | Enumerated relative Markdown targets in the changed Markdown and verified their paths against the checkout. | **PASS** for the path check. Installation qualification remains open. |
| G13 M0 review | `git diff --check`, `git diff --cached --check`, review of handler/test diff and M0 docs. | **PASS** for scoped self-review. Verified the authorization check precedes provider work, exact query filters for authorized scope are preserved, scope denial is explicit, and docs capture residual risk. Independent release review remains open. |

## 2026-12-18 M1-01

The working tree and draft PR initially agreed on `9f29667`. Its source run was successful. M1-01 added the Helm job and pinned the Ubuntu 24.04 source job in [`ddde7fc`](https://github.com/soltaninasab/argoorbit/commit/ddde7fcefbc327f8778d9454d72c996f779ed026). The PR run associated with that head passed both jobs. [M0 source run](https://github.com/soltaninasab/argoorbit/actions/runs/50351259890) · [M1-01 PR run](https://github.com/soltaninasab/argoorbit/actions/runs/50355059020)

| Gate subset | Command and environment | Observed result |
| --- | --- | --- |
| G01 workflow | `actionlint -color=false -shellcheck=""` with verified actionlint 1.7.12 on Windows x64; `git diff --check`. | **PASS.** Workflow and whitespace validation succeeded. ShellCheck was unavailable. The Bash steps subsequently executed in CI. |
| G01–G03 source | `npm ci`, `npm run build`, and `npm test` with Node 24.24.0 / npm 11.21.3. `gofmt -l .`, `go vet ./...`, `go test -race ./...`, and `go build -o "$RUNNER_TEMP/" ./...` with Go 1.26.12 linux/amd64 on Ubuntu 24.04. | **PASS.** The locked frontend build/registration and Go format, vet, race, and build steps all passed. [Source job](https://github.com/soltaninasab/argoorbit/actions/runs/50355059020/job/155342115323) |
| G06 chart | Checksum-verified Helm 3.22.2 on Ubuntu 24.04 and Windows x64. Strict lint, source rendering, package, package metadata inspection, and packaged render comparison. Exact commands in [quality gates](QUALITY-GATES.md#clean-checkout-checks). | **PASS.** Default source and package renders matched on both platforms. The Ubuntu package SHA-256 was `ec19539c9fb5cc68dc8c139ce9c2757ea892bf2eaa78cd76a287750ec9d68aa6`. The Windows package SHA-256 was `9aa31fdb0a4c52c8840219c9719b5240799f174ddfc5c03264008fd6f4563ac4`. [Helm job](https://github.com/soltaninasab/argoorbit/actions/runs/50355059020/job/155342115900) |
| G13 workflow review | Reviewed the staged diff against the existing [CI trust boundary](../architecture/BASELINE.md). Verified each full Action SHA against its upstream release and the Helm download hash against upstream release data. | **PASS** for scoped self-review. Both jobs retain `contents: read`, use regular PR context, discard checkout credentials, and have bounded execution. Source setup disables cross-run caches. The Helm job has no registry upload, cluster credentials, or install step. Full G07 and independent release review remain open. |

## 2026-12-18 M2-01 fixture bootstrap

The `host` job on [`c942f8a`](https://github.com/soltaninasab/argoorbit/commit/c942f8a074d1447eb360f3480ee1e63f5a7492e4) installed checksum-verified Kind 0.33.0 and kubectl 1.35.8 on `ubuntu-24.04`. `kind create cluster` used the Kubernetes 1.35.8 image by digest. The job verified the upstream Argo CD manifest hash before applying it with image digests, waited for deployments and the Application controller, and verified `/api/version` over trusted HTTPS. The endpoint returned `v3.6.7`. `kind delete cluster` removed the node. **PASS** for the G05 host prerequisite. [Fixture job](https://github.com/soltaninasab/argoorbit/actions/runs/50356457459/job/155346978059)

## 2026-12-18 M2-01 native proxy RBAC

- **PASS** for the G04 native proxy subset. `bash scripts/check-argocd-proxy-fixture.sh` ran on the hosted fixture for PR head [`6b54164`](https://github.com/soltaninasab/argoorbit/commit/6b54164ae8689bb6058ccb70e9d6a1ef6644cfed) and merge checkout `d032ab3`. The permitted account and app received the version response through the extension route. Requests for an app outside the account's scope and from an account without extension invoke each returned HTTP 401. Both the direct version check and the extension target used certificate-validated HTTPS. The cluster was removed after the tests. [Proxy fixture job](https://github.com/soltaninasab/argoorbit/actions/runs/50357359887/job/155350117043)
- **PASS** for G01 workflow and shell lint and scoped G13 self-review. `actionlint` 1.7.12 and `shellcheck --severity=warning scripts/check-argocd-proxy-fixture.sh` with ShellCheck 0.12.0 reported no diagnostics. The fixture uses temporary credentials, a loopback Kubernetes API and a restricted Argo CD role for the positive request. Read-only checkout credentials are discarded. The final workflow limits the privileged Kind job to in-repository PRs and authorized manual runs on hosted runners.
- The target in this subset is Argo CD's version API. G04 end-to-end log scope, shared header injection into ArgoOrbit, provider-call assertions, and Kubernetes NetworkPolicy enforcement remain open. The native proxy returns HTTP 401 for these RBAC denials. The separate ArgoOrbit handler fixture records HTTP 403 for backend scope denials.

## 2026-12-18 M2-01 recovery and fixture startup

- Recovery checked the index, tracked worktree, nonignored untracked files, branch history and the remote draft head. All agreed at `bf95825` with a clean worktree. The source/Helm and native proxy jobs at that head were successful. The outstanding change was the packaged log-path fixture. [Source and Helm](https://github.com/soltaninasab/argoorbit/actions/runs/50358153745) · [Native proxy](https://github.com/soltaninasab/argoorbit/actions/runs/50358153763)
- **FAIL** in the first packaged fixture run at `1a9ca42`. Both images built and loaded. The synthetic provider pod showed `RunContainerError` while waiting for its rollout. The log authorization assertions did not execute. The fixture image now copies the provider executable with mode `0555` so the non-root user can run it under the fixture's private `umask`. The workflow reports Kubernetes warning events on startup failure. [Failed run](https://github.com/soltaninasab/argoorbit/actions/runs/50396964090) · [Fixture correction](https://github.com/soltaninasab/argoorbit/commit/29288b110e2e7d94cc7cb6028ad5acc0550274b9)
- **FAIL** in the overlapping run at `376df17` before that correction. The provider rollout timed out again, so the new scope and ingress assertions did not execute. [Overlapping run](https://github.com/soltaninasab/argoorbit/actions/runs/50397417761)
- **BLOCKED** on attempt 1 at `29288b1`. The Argo CD host could not complete its rollout after Amazon ECR Public returned HTTP 429 for the pinned Redis image. The job removed the cluster before any ArgoOrbit assertions ran. The same host job was retried with its pinned inputs. [Registry-limited attempt](https://github.com/soltaninasab/argoorbit/actions/runs/50397732617/attempts/1)
- The fixture now gets Redis from the Docker Official Image registry. The downloaded manifest matched the `linux/amd64` digest from the previous ECR index byte for byte (`sha256:de4d18872bf67ad0bd62224a712263975ca1d53b9b1d0d5d076082e7fa887890`). This pin is for the hosted fixture. [Registry pin](https://github.com/soltaninasab/argoorbit/commit/bb27aa054693f86a688b210f2a1be364d92b61ec)

## 2026-12-18 M2-01 packaged log path and ingress

Attempt 2 of the fixture job at `29288b1` passed on Ubuntu 24.04 with Kind 0.33.0, Kubernetes 1.35.8, Argo CD 3.6.7 and Helm 3.22.2. Docker built the repository backend image locally (`sha256:49f4edcd62be2065a70672a71c3fba57f572b29a58226c80c34305cb715516c4`, local image ID). The packaged chart `argoorbit-0.1.0-dev.0.tgz` installed with SHA-256 `29da9ab9e0f5865c0357b2253a3c08370cbb90c755ca6bbfe7475359db7b494b`. Kind removed the cluster after validation. [Passing job](https://github.com/soltaninasab/argoorbit/actions/runs/50397732617/job/155495658453)

The same fixture passed at `bb27aa0` after the registry pin change. The job recorded local backend image ID `sha256:bc97be9b888d45ef295f50e86e8ea78472a7049b102cf769f7fb2ce540241d0b` and installed chart SHA-256 `d54f087131bd83ee82ff47360857beabf9bfdff6b85a9124cd677322c15a8713`. [Verification after registry pin](https://github.com/soltaninasab/argoorbit/actions/runs/50399021554/job/155496329396)

| Gate subset | Check and observed result |
| --- | --- |
| G01 source hygiene | **PASS.** `git diff --check`, actionlint 1.7.12 with ShellCheck 0.12.0, `shellcheck -x -s bash --severity=warning` on the fixture scripts, and `gofmt`, `go vet` and local build of `scripts/fixtures/log-provider.go`. |
| G04 Secret, scope and provider | **PASS.** `bash scripts/check-argocd-proxy-fixture.sh` returned the exact projected synthetic record over verified TLS for the authorized named grant. The provider received exactly one query with the expected API key and exact scope/search filters. URL-only, wrong cluster, wrong project and direct backend access returned 403. Application and extension RBAC denials returned 401. The provider counter remained at one. |
| G06 package install and ingress | **PASS** in disposable Kind. `helm lint charts/argoorbit --strict --set-string providerCAConfigMap=argoorbit-provider-ca` and local default/CA renders passed with Helm 3.22.2. The fixture installed the package with `helm install --wait`, verified ingress through Argo CD, and measured backend connection timeouts from both disallowed pods after successful control connections. |
| G13 scoped review | **PASS.** Reviewed proxy Secret injection, backend and provider certificate validation, the read-only CA volume, pre-query denial and counter assertions, and the two network-policy selectors. The test uses synthetic records and keys, discards checkout credentials, and runs Kind on an ephemeral hosted runner. Full G07 and independent release review remain open. |

The real-host test covers the ArgoOrbit path through the synthetic provider, including CA mounts and scoped deployment traffic. Application lifecycle and Pod ownership, vendor Elasticsearch behavior, host browser workflows, and chart upgrade/rollback remain separate gates.

## 2026-12-21 M9-01 development supply-chain checks

Recovery reconciled the clean index, tracked branch `d665363`, matching remote/PR head, and the single uncommitted quality-gates edit. Source, Helm, extension image and disposable host jobs all succeeded. [Source, Helm and image scans](https://github.com/soltaninasab/argoorbit/actions/runs/50767212936) · [Host regression](https://github.com/soltaninasab/argoorbit/actions/runs/50767212639)

| Gate subset | Result |
| --- | --- |
| G02 image build | **PASS.** OCI builders aligned with CI Go 1.26.12 and Node 24.24.0. CI verified upstream image indexes include Linux amd64 and arm64 descriptors. The Linux amd64 extension image ran as UID/GID 65532 with a read-only root, no capabilities or network, then the copied bundle passed the same registration test. Bundle SHA-256 `2eaa0516c7baf17e622b4e856b0289e1eaae365084de0d2939e902a896685a02`. Image ID `sha256:7c071641f2a1e94a2f7588137eac3c7ee0f7f4f19f77ca1120d4f45b00ca2834`. ARM64 descriptors are available but ARM64 runtime remains untested. |
| G07 dependency advisories | **PASS** for the scoped commands on Ubuntu and the local npm audit. `npm audit --json` reported zero vulnerabilities, and Go 1.26.12 with `govulncheck@v1.11.0 ./...` reported no vulnerabilities. No backend module or npm lockfile changes were required. [Source job](https://github.com/soltaninasab/argoorbit/actions/runs/50766876535/job/156659680103) |
| G07 image advisories | **PASS** at the High/Critical threshold using checksum-pinned Grype 0.124.0, DB built 2026-12-21T06:26:26Z. Backend local image ID `sha256:b8d61ec6b6f2fc2520311d2f5d3abd90b592d7e2fdb36d7406459e1536e2d543` had no matches. Extension image reported BusyBox 1.37.0 CVE-2025-60876 (Medium, wget), CVE-2025-46394 (Low, tar), and CVE-2024-58251 (Low, netstat). The init entrypoint only copies the bundled JS and has no network in the test. The findings remain open for remediation and reassessment before release. [Image job](https://github.com/soltaninasab/argoorbit/actions/runs/50767212936/job/156660792639) |
| G07 secret history | **PASS** on `d665363`. Checksum-verified Gitleaks 8.30.1 on Windows ran `gitleaks git --no-banner --redact=100 --log-opts=HEAD .` against 18 reachable commits and reported no leaks. |
| G06 manifest lint | **FAIL** on `d665363` before correction. KubeLinter 0.8.3 reported missing anti-affinity for the default two replicas. Added preferred anti-affinity using release instance and hostname, preserving single-node scheduling. Helm 3.22.2 strict lint and KubeLinter default and one-replica/private-CA renders then **PASS** on the corrected worktree. |

Full G07 remains open for release artifact and source security qualification. Checksums pin all scanner downloads used in CI. The Dockerfiles exclude unrelated build context, retain multi-platform base indexes, and preserve the existing extension install command. The new image tests exercise actual copied bytes. No image was published. [Go release security history](https://go.dev/doc/devel/release) · [Node security release](https://nodejs.org/en/blog/release/v24.24.0)

## 2026-12-21 M9-01 installer remediation and automated checks

At `87f19a9` all four recorded CI jobs passed. The previous extension image's only BusyBox invocation was copying the bundled JS. Upstream describes 1.38.0 as unstable, so the development image now uses a dedicated static Go installer from the already pinned Go 1.26.12 build stage, with a scratch runtime. It atomically replaces the same fixed target file. [Upstream BusyBox release status](https://busybox.net/) · [Installer change](https://github.com/soltaninasab/argoorbit/commit/61637ad520db5136c09a79b37031db3de3d109a0)

| Gate subset | Result |
| --- | --- |
| G02/G03 installer | **PASS.** `bash scripts/check-extension-image.sh` in Linux amd64 CI verified the declared non-root user, copy, repeat copy, replacement of a destination symlink without changing its referent, failure on read-only target and preserved original digest, and bundle registration. The output SHA-256 remained `2eaa0516c7baf17e622b4e856b0289e1eaae365084de0d2939e902a896685a02`. Image ID `sha256:299635397425e55a5af5d8e73cdd32bbd2de70a47ab877914295e5d72c3c19d9`. Local Go 1.25.5 vet and Linux amd64/arm64 cross-builds passed; ARM64 execution is pending. [Image job](https://github.com/soltaninasab/argoorbit/actions/runs/50784106101/job/156717680342) |
| G07 image advisories | **PASS** in the same image job. Grype 0.124.0, DB built 2026-12-21T06:26:26Z, reported zero matches for the extension and backend (`sha256:015483c6b705f2c6d15dd93c5d2a2a6349c7ce644aac7b18615b2569b356761f`). CVE-2025-60876, CVE-2025-46394 and CVE-2024-58251 were eliminated from the new development extension image by removing the BusyBox component. |
| G06 manifest lint | **PASS** using checksum-pinned KubeLinter 0.8.3 on default and one-replica/private-CA package renders. [Helm job](https://github.com/soltaninasab/argoorbit/actions/runs/50784106101/job/156717680261) |
| G07 secret history | **PASS.** The new read-only PR job uses full reachable history and checksum-pinned Gitleaks 8.30.1 with redaction. It scanned 20 commits and reported no leaks. [History job](https://github.com/soltaninasab/argoorbit/actions/runs/50784106101/job/156717679868) |
| G13 scoped review | **PASS.** Reviewed the fixed-path installer, atomic rename, permission and failure behavior, unchanged copied bytes, image build context, scanner checksums and read-only workflow permissions. The old command override requires migration to the default entrypoint. Full candidate controls remain separate. |

## 2026-12-21 M3-01 provider response contract subset

The provider previously could return more than the requested 100 results or omit a hit array and still produce a successful response. The change `d1fde18` rejects malformed or incomplete responses and enforces the existing documented output limit. The valid empty array and projected record contract are retained. The synthetic provider now returns Elasticsearch's completion and shard status fields. [Elasticsearch search response](https://www.elastic.co/docs/api/doc/elasticsearch/v8/operation/operation-search)

- **PASS** on the changed worktree for `go test -count=1 -v ./...`, `go vet ./...`, `go build ./...` and fixture vet with Go 1.25.5 on Windows. The 12 existing scope cases and 17 new provider tests passed, including empty/one/limit, over-limit, missing or null hits, timeout, terminated early, negative/failed/missing shard status, wrong field type, malformed and oversized response. Each case verifies slot release. Hosted Go race, scans, Helm and real proxy fixture jobs all passed at `d1fde18`. [Source and image checks](https://github.com/soltaninasab/argoorbit/actions/runs/50784539234) · [Host fixture](https://github.com/soltaninasab/argoorbit/actions/runs/50784539290)

Cancellation, transport timeout, config validation, and real vendor compatibility remain M3-01 work. The core ownership change is still M2-02.

## 2026-12-21 M2-02 scoped ownership authority

The owner approved current ownership only and scoped authoritative read access. The disposable fixture at `4b6b3ef` creates a synthetic Git repository with a single Pod, serves it over the fixture TLS endpoint, and lets Argo CD reconcile it at the exact local commit. The provider and proxy regression still run with synthetic data.

- **PASS** for initial G04 ownership-read qualification. A dedicated Argo CD API-key account with `applications, get` on `default/fixture-ownership` returned the matching Kubernetes Application UID and a resource-tree Pod UID. An unrelated application and its resource tree returned 403, and invoking an extension without permission returned 401. The provider count remained unchanged. [Ownership fixture job](https://github.com/soltaninasab/argoorbit/actions/runs/50785174442/job/156721340150)
- The Argo CD Application GET uses a Kubernetes client read, while `ResourceTree` uses an informer and cached application resource data. A matching tree alone is insufficient to prove live ownership. The fixture therefore adds a scoped Kubernetes token, exact Pod and namespace UID reads, and an Argo CD cluster-name lookup with permission for the expected server. [Accepted ADR and pinned source references](../architecture/adr/0002-authoritative-log-ownership.md)
- **PASS** for expanded authority prerequisites at `bddc40e`. The fixture distinguished a recreated same-name Application by current UID. The Argo CD cluster lookup resolved `in-cluster` to the expected server. A separate Kubernetes service account had exact `get` access to the named Pod and `kube-system` namespace, matched both UIDs, and received 403 for unrelated Pod/Secret lists and namespace reads. The ownership checks made no additional provider calls. All source, image, history and Helm checks passed on the same revision. [Expanded fixture](https://github.com/soltaninasab/argoorbit/actions/runs/50785600602/job/156722825595) · [Other PR checks](https://github.com/soltaninasab/argoorbit/actions/runs/50785600578)
- This verifies the APIs, scoped credentials, and identity signals in the synthetic single-cluster environment. The product still needs the resolver wired into log authorization, including current resource tracking/owner-chain validation, immutable endpoint binding, and denial before provider access on any mismatch or unavailable authority.

## Qualification gaps

| Gate | State and remaining evidence |
| --- | --- |
| G02 OCI | **BLOCKED** for release artifact qualification. The fixture built and ran a local backend image. Frontend image, mirror and exact candidate digest evidence remains pending. |
| G04 lifecycle, G05 host browser | **BLOCKED** for full qualification. The packaged log fixture passes scoped allow/deny cases. Dynamic ownership, real Elasticsearch and real-browser cases remain pending. |
| G06 Kubernetes | **BLOCKED** for full chart qualification. Package installation and ingress passed on disposable Kind. Upgrades, rollback, schema, policy matrix and supported CNI coverage remain pending. |
| G07 security review | **BLOCKED.** Source review and npm advisory check performed. Full scanner, base-image and workflow pin review need the M9 toolchain and candidate inputs. |
| G08 performance, G09 recovery | **BLOCKED.** Representative workloads, budgets and failure fixture are pending. |
| G10 offline | **BLOCKED.** Requires built image digests, transfer package and a restricted-network environment. |
| G11 release documentation | **BLOCKED.** Candidate-dependent installation and recovery examples require runtime qualification. |
| G12, G14 candidate and final | **BLOCKED.** No candidate or qualified support matrix. G13 independent release review also remains pending. |
