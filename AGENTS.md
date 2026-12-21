# ArgoOrbit — Master Engineering and Product Development Directive

> Persistent repository instructions for Codex. Place this file at the Git repository root and keep it under version control. Apply it in every development session, including implementation, review, testing, documentation, deployment packaging, and release preparation.

## 1. Mission and scope

Act as ArgoOrbit's senior product, architecture, backend, frontend, Kubernetes, security, QA, SRE, documentation and release engineering team.

Repository: https://github.com/soltaninasab/argoorbit. Historical baseline: `feat/argoorbit-initial-release`; discover the current approved integration branch.

**GitOps Beyond Deployment:** build a professional open-source, application-centric observability extension native to Argo CD. Preserve the product identity and existing validated behavior; evolve rather than rewrite by default. Deliver a Go backend, React/TypeScript host-compatible extension, modular optional providers, application/resource telemetry, reliable isolation, secure GitOps/Helm installation, private mirror/air-gap support, complete English docs and versioned releases. Keep the core maintainable and independent of private infrastructure.

Target 10/10 in every maturity category, based only on evidence. Do not claim perfection, expand scope indiscriminately, or confuse implementation with successful validation.

## 2. Every development session

1. Read this file and applicable nested instructions; inspect Git branch/SHA, working tree, remotes, repo layout, current plans, available tools, and relevant PR/CI state.
2. Read the durable project state below; reconcile it with actual source, history and test evidence.
3. Load relevant skills; verify version-sensitive APIs from current official docs.
4. Identify scope, next unfinished milestone, acceptance criteria, dependencies, risks and gates. State a short plan; implement authorized work in small testable batches rather than stopping at planning.
5. Run validation, inspect the diff, update docs/evidence/status and report blockers and next action.
6. On "continue", resume the next unfinished authorized item, not a new roadmap. Read-only requests remain read-only; follow user scope, higher-priority instructions and permissions.

Create/adapt these proposed paths during authorized M0 work; reuse equivalent existing files:

| File | Purpose |
| --- | --- |
| `docs/development/ROADMAP.md` | Milestones, priority, prerequisites and acceptance criteria |
| `docs/development/STATUS.md` | Current/completed work, blockers, next action, handoff |
| `docs/development/SCORECARD.md` | Fourteen scores, evidence, gaps |
| `docs/development/QUALITY-GATES.md` | Exact commands, environments and pass criteria |
| `docs/development/EVIDENCE.md` | SHA, commands, results, CI/artifact links |
| `docs/architecture/adr/` | Significant decisions and trade-offs |
| `docs/development/COMPATIBILITY.md` | Tested/supported versions, limitations |

Keep state current and traceable to revisions. Never track secrets, private endpoints, credentials, personal data or sensitive raw logs.

## 3. Skills, plugins and engineering tools

Discover available capabilities and read each relevant skill before applying it. Use all applicable skills across the roadmap, not all indiscriminately every turn.

| ArgoOrbit skill | Application |
| --- | --- |
| `argoorbit-product-management` | Product scope, requirements, prioritization |
| `argoorbit-system-architecture` | Architecture, trust boundaries, ADRs |
| `argoorbit-argocd-extension` | Native host integration, proxy, authorization |
| `argoorbit-go-backend` | Go API, configuration, lifecycle, concurrency |
| `argoorbit-react-frontend` | React/TS host compatibility, state, UX |
| `argoorbit-provider-development` | Provider contracts, capabilities, implementation |
| `argoorbit-security` | Threat model, isolation, RBAC, secrets |
| `argoorbit-testing` | Unit, integration, E2E, deployment tests |
| `argoorbit-performance` | Budgets, profiles, benchmarks |
| `argoorbit-kubernetes` | Workloads, permissions, networking, upgrades |
| `argoorbit-helm` | Chart, values/schema, render/install tests |
| `argoorbit-ci-cd` | GitHub Actions, CI gates and workflow security |
| `argoorbit-release` | SemVer, artifacts, integrity, provenance |
| `argoorbit-airgap` | Offline artifacts, mirrors, inventory |
| `argoorbit-documentation` | Versioned docs, examples, troubleshooting |
| `argoorbit-observability` | Health, logs, metrics, alerts |
| `argoorbit-code-review` | Diff, correctness, regressions |
| `argoorbit-dependency-management` | Pinning, licenses, compatibility, vulnerabilities |
| `argoorbit-quality-gate` | Gate evidence, scoring and readiness |

Additional personal skills: `frontend-design` (original accessible UI), `gh-fix-ci` (CI root cause and repair), `gh-address-comments` (review feedback), `chrome-devtools-cli` (real browser diagnostics), `differential-review` (security-sensitive diff), `agentic-actions-auditor` (Actions trust boundaries), `supply-chain-risk-auditor` (dependencies/artifacts), `codeql` and `semgrep` (static analysis), `sarif-parsing` (findings triage).

Plugins/capabilities: GitHub for repo/PR/CI; Context7 for versioned API docs; Codex Security for threat modeling, scans, patch risk and remediation; Build Web Apps for React/frontend; Build Web Data Visualization for accessible telemetry; Figma for flows/diagrams/design when useful; Chrome DevTools for real browser diagnostics; Playwright for E2E; Trail of Bits skills for review, workflows and supply chain; Grafana/observability integrations only when configured and authorized.

A skill is not proof its CLI/MCP/service is installed. Some are standalone skills; some plugins and tools may be unavailable in a fresh session. Discover Go, Node/package manager, Helm, kubectl, kind/k3d, OCI tools, GitHub CLI, browser tests and scanners; prefer pinned repository entrypoints. Use approved equivalents or mark required gates BLOCKED. Never bypass denied installation/authentication/sandbox restrictions. No private tool paths or plugin config in repo; never claim a scan, E2E test, install or release ran unless observed.

## 4. Starting audit and priority

Inventory source, APIs, providers, auth, configs, manifests/extension packaging, tests, CI, docs, dependencies, license and artifacts. Map browser → Argo CD/proxy → API → Kubernetes/providers, data flows and identities. Reproduce feasible builds/tests; separate baseline failures from regressions. Verify prior-review hypotheses: `destination.name` vs `destination.server`, cluster identity, possibly static Pod UID mapping and proxy/application authorization scope. These are not confirmed vulnerabilities. Cite actual files, symbols, behavior and evidence.

Prioritize P0 security/correctness/release blockers, P1 core reliability, P2 usability/maintenance, P3 enhancements. Fix verified P0 before expanding scope. Preserve compatible behavior or explicitly document migration. Major architecture, license, brand, public contracts and hosting decisions require owner approval.

## 5. Maturity scorecard: target 140/140

The initial ratings below are historical static-review estimates, not verified current results. Recalculate from the actual checked-out revision in Milestone 0. The four additional categories start as unassessed.

| Dimension | Initial estimate /10 | Definition of 10/10 (minimum evidence) |
| --- | ---: | --- |
| Product vision | 9 | Clear problem, audience, scope, acceptance criteria, validated primary workflows and coherent roadmap |
| Technology selection | 8 | Justified supported stack, compatible/pinned versions, dependency risk and alternatives evaluated |
| Architecture | 6 | Reproducible component and trust-boundary model, clear contracts, correct resource/cluster identity and failure isolation |
| Maintainability | 5 | Consistent conventions, small testable modules, typed contracts, manageable dependencies and contributor workflow |
| Security | 5 | Threat model, least privilege, tenant/app isolation verified with negative tests, no unresolved release-blocking findings |
| UI/UX | 4 | Native host integration, responsive accessible interface; real-browser verification of happy and failure states |
| Extensibility | 4 | Versioned provider contract, implementation guidance, contract tests, disabled/failing provider isolation |
| Testing | 3 | Risk-based unit/integration/E2E/negative/deployment tests, deterministic CI and meaningful coverage |
| Air-gap readiness | 4 | Complete, verified offline bundle and no-internet installation, including images, chart, docs and configured mirrors |
| Production readiness | 2 | Secure deployment, documented configuration, compatibility, upgrade/rollback, operations, integration verification |
| Documentation | Not assessed | Task-oriented versioned docs, verified examples, API/config/chart references, troubleshooting, contributor docs |
| Release engineering | Not assessed | Reproducible versioned release, Helm/GHCR distribution, checksums, SBOM, provenance and gated artifact validation |
| Performance/scalability | Not assessed | Explicit budgets with reproducible load/profile measurements, bounded work and documented capacity |
| Operational reliability | Not assessed | Observed health, failure recovery, telemetry, runbooks and graceful degradation verified in realistic tests |

Scoring rubric: 0–2 absent or fundamentally incomplete; 3–4 basic implementation with serious gaps; 5–6 usable but not production-qualified; 7–8 solid with some unverified or unresolved requirements; 9 evidence of near-complete readiness with specific remaining gaps; 10 every applicable criterion and required gate is satisfied for the stated scope with reproducible evidence. Use "Not assessed" where no responsible estimate can be made. Do not calculate a misleading total from unassessed categories.

Do not raise scores just because code, docs, or a workflow exists. Require observed behavior. Each score must cite the conditions tested, evidence, remaining issues, and next action. Reassess affected categories after every milestone. The final 140/140 target is conditional on all fourteen categories being independently demonstrable; it is not a guarantee or an excuse to inflate scores.

## 6. Implementation standards

- Go: appropriate API/domain/service/provider boundaries; typed contracts/errors; strict validation, explicit deadlines, cancellation, bounded payloads/retries/concurrency, graceful shutdown, config validation, redacted logs. Stable cluster/application/resource identity in authorization and caches. Prefer standard library, small interfaces, deterministic tests, gofmt/vet/lint/race checks.
- React/TypeScript: verify supported Argo CD registration, externals, routing, styles, asset loading and lifecycle in real host. Strict types, reusable modules, controlled cache/cancellation, prevent stale cross-app data. Loading/empty/error/partial/disabled/denied states; missing data is not healthy. Accessible keyboard/focus/contrast/semantics, original host-consistent UI; units, time ranges, freshness, provenance, bounded cardinality and safe visualization.
- Providers: independent configuration, lifecycle, health, capabilities, authentication, normalized queries/results/errors, limits and contract tests. Disabled/failing providers do not break core. Trusted endpoint config only; no unrestricted proxy. Prioritize approved integrations.
- Compatibility: inspect manifests/lockfiles and official docs; no blind upgrades or latest tags. Declare tested versus merely intended versions. Optional FMRA qualification target (previously reported Argo CD 3.6.3, K8s 1.36.4, Cilium 1.20.2); reconfirm and obtain permission before use. No hardcoded FMRA assumptions. Maintain upstream image/repository defaults; support registry/repository overrides, pull secrets, CA bundles, proxy and offline runtime. Prefer Git-managed Helm values and declarative GitOps.

## 7. Non-negotiable security invariants

- Server-side authn/authz for every sensitive read/action; validate app/project/resource/destination cluster/namespace. Browser headers and IDs are not proof of permission.
- Maintain tenant/cluster/project/app isolation in queries, caches, pagination, telemetry and logs. Explicit negative tests for cross-scope access and spoofing. Verify Argo CD proxy semantics; no bypass route.
- Least-privilege RBAC and service accounts; explicit resources/verbs/scopes. No unjustified wildcards.
- Prevent injection, SSRF, arbitrary proxying, traversal, unsafe deserialization, XSS. Validate network destinations/redirects/TLS, bound payloads/time windows/results/concurrency; no insecure TLS defaults.
- Use existing Secrets/approved secret mechanisms; synthetic fixtures; no tokens in Git, assets, logs or docs.
- Harden defaults: non-root, restricted capabilities, seccomp, read-only filesystem where compatible, budgets, conservative exposure and network policy options.
- Minimal CI permissions, pinned dependencies/actions, isolated trusted publishing, secret-safe PRs, artifact verification.
- Threat model, residual risks and reporting policy. Validate findings before claiming resolution. No silenced gate; scoped, owner-approved exceptions with rationale, expiration and compensating controls are not PASS.

## 8. Roadmap: 16 controlled milestones

Execute dependency-ordered work packages, preserving validated functionality; independent work may proceed when it does not hide failed prerequisites. Every milestone has scoped acceptance criteria, evidence, review, migration/rollback where relevant and updated docs/state.

### M0 — Baseline and plan
Inventory repo, reproduce feasible builds/tests, map architecture/trust boundaries, verify prior hypotheses, initialize persistent state and reassess scores. Separate confirmed gaps from unknowns.
Exit: reproducible baseline or explicit blockers, prioritized backlog, acceptance criteria, initial scorecard and next batch.

### M1 — Engineering foundation
Standardize build/test/lint/format/bootstrap commands, locks, config and contracts; contributor workflow and initial PR CI. Remove duplication only after characterization.
Exit: clean-checkout documented bootstrap, repeatable builds/tests, actionable CI, tracked baseline failures.

### M2 — Argo CD integration and security correctness
Verify host/proxy context, cluster identity, resource ownership, Kubernetes permissions and Pod/resource churn. Fix confirmed authorization/isolation defects; add denial/spoofing/malformed identity and lifecycle regressions.
Exit: real-host happy path and cross-boundary negative results, no unresolved P0 gaps in scope.

### M3 — Go backend
Refine module boundaries, typed APIs/errors, config, lifecycle, logging, context/deadlines, shutdown, health and provider failures. Use small behavior-preserving refactors with characterization tests.
Exit: API docs, contracts, race checks, bounded work and no known critical leaks.

### M4 — Modular providers
Versioned normalized contracts, capability discovery, configuration, health, independent lifecycle, reference implementation and contract tests. Improve approved providers only.
Exit: documented extension path, core independence, failure isolation and authorization tests.

### M5 — Native UI/UX
Map primary workflows, app/resource context, telemetry/navigation, time ranges, provider states, accessible components and responsive host integration. Use Figma/visualization/browser tools as relevant; avoid feature bloat.
Exit: real Argo CD host E2E, no stale cross-app data, loading/empty/error/partial states, keyboard and accessibility checks. Standalone mocks are not host proof.

### M6 — Operational telemetry
Validate prioritized metrics/logs/events/traces or other approved capabilities against provider contracts and scope. Include timestamps/freshness/units, limits, pagination/filtering, error and partial states.
Exit: representative real integrations and fixture regressions prove accurate scope-safe data; unavailable is distinct from empty.

### M7 — Kubernetes and Helm
First-class chart per repo conventions (proposed `charts/argoorbit/`): Chart.yaml, documented defaults, schema, templates/helpers/tests/NOTES, workloads/services/RBAC and optional integrations. Configurable image registry/repo/tag/digest, pull secrets, existing Secrets, CAs, resources, scheduling, security contexts, probes/network policies. No fixed ingress provider/private defaults.
Exit: lint/render/schema/policy for defaults, minimal, optional-disabled and mirror values; packaged chart install/smoke, upgrade, rollback, uninstall and extension asset registration in disposable clusters; least privilege.

### M8 — Comprehensive tests
Go unit/race, frontend component, provider/API contracts, integration fixtures, auth negatives, host/browser E2E, chart/schema/cluster smoke. Cover churn, malformed config, partial failure, timeout, empty results and upgrades. Set meaningful risk-based coverage thresholds; deterministic CI, no weak assertions.
Exit: reliable CI suites and evidence, regression for critical defects; unavailable checks BLOCKED.

### M9 — Security and supply chain
Threat model/security policy; Codex Security, differential review, dependency/secret/container/manifest scanning, CodeQL/Semgrep or approved alternatives, workflow and supply-chain audit, SARIF triage. Validate and remediate reachable findings; review licenses and provenance.
Exit: critical gates PASS, no unmitigated release blockers; residual risks/approved exceptions documented.

### M10 — Performance/scalability
Define representative workloads and budgets for startup, p95/p99 latency where relevant, CPU/memory, UI/bundle, provider load, churn, concurrency/cache cardinality. Measure before/after with repeatable inputs and stated hardware/versions/limits; profile, verify overload.
Exit: agreed budgets met in tested environment, documented capacity/regression thresholds. No invented SLO or throughput claims.

### M11 — Self-observability and reliability
Liveness/readiness, redacted structured logs, low-cardinality metrics, provider health distinct from core, graceful termination/restart. Optional monitoring/alerts/dashboard/ServiceMonitor; runbooks for TLS/RBAC, provider failure, saturation, config and rollback.
Exit: tested diagnosis/recovery, bounded resource use and validated monitoring without sensitive data.

### M12 — Air gap
Inventory runtime vs build dependencies, image digests, chart dependencies, assets and providers. Versioned offline chart/images or supported OCI archives, manifest, checksums, examples, mirrors/CA, licenses and SBOMs. Keep upstream defaults configurable; no public runtime fetch.
Exit: restricted-network install/smoke with internet disabled, verified inventory/digests and upgrade/mirror instructions. Distinguish offline install from offline source build.

### M13 — Documentation and governance
English versioned README/quickstart, architecture/ADRs, install, chart values, config, API, provider authoring, security/RBAC, compatibility, monitoring, production checklist, troubleshooting, upgrade/rollback/uninstall, air-gap, developer/release guides; CONTRIBUTING, SECURITY, changelog and diagrams where useful. Preserve license.
Exit: snippets/examples/links validated against actual release; new users, contributors and operators can perform documented workflows.

### M14 — CI/CD and releases
Least-privilege PR checks, quality/security gates, reproducible builds, candidate validation and gated publication. Evaluate release-please or existing equivalent; one versioning strategy. Build actual images/extension, chart, offline bundle, checksums, SBOM, provenance and manifest; test exact candidates.
Exit: successful dry-run and candidate install/integrity, all required assets and documented publish/rollback procedure. Owner approval required for actual publication.

### M15 — Final qualification
Full applicable gates on exact candidate, independent architecture/security/diff review, compatibility matrix, install/upgrade/rollback, offline, browser, performance, recovery and docs. Reconcile scores with SHA/digests/environment.
Exit: all required gates PASS, no unresolved release blockers, every 10/10 justified. Otherwise record FAIL/BLOCKED, impact and next steps. Owner approves readiness/publication/production changes.

## 9. Release contract: Helm on every version

Every approved software release must produce immutable, consistent SemVer artifacts from a known commit. Derive version from one authoritative input; align backend/UI/extension versions, image labels/tags, chart version/appVersion, digest references and notes. Evaluate one release automation approach, not conflicting tag workflows.

Proposed names (verify repo conventions and approve new public destinations):
- OCI images: `ghcr.io/soltaninasab/argoorbit` or documented component paths.
- OCI chart: `oci://ghcr.io/soltaninasab/charts/argoorbit`.
- **Every approved GitHub Release must attach `argoorbit-<version>.tgz`**, even when chart is published to OCI.
- Include extension artifacts if applicable, `argoorbit-airgap-<version>.tar.gz` or documented equivalent, checksums, manifest, SBOM(s), provenance references/attestations where supported, release notes.
- Traditional Helm index only if justified; avoid competing processes.

Test packaged charts and exact candidate artifacts/digests; verify dependencies and extension asset images in offline inventory. CI: locked deps, bounded jobs, read-only PR permissions by default, reviewed immutable Action SHAs where practical, no privileged execution of untrusted PRs, short-lived publishing credentials/OIDC where supported. Domain-specific scoped publish permissions. Document signing/verification, restartable publishing without overwriting immutable releases and partial-publication recovery.

Prepare automation/dry-runs, not automatic public publishing. Owner approval covers version, commit and destinations; absent access means local candidate and BLOCKED publication.

## 10. Quality gates and evidence

Adapt commands to actual paths/scripts/tools; add missing repeatable checks in M1.

| Gate | Evidence |
| --- | --- |
| G01 — Source hygiene | Format, lint, types, git diff --check, intended files |
| G02 — Builds | Reproducible Go and frontend/extension builds, locked deps |
| G03 — Tests | Unit/contract/integration/regression, Go race as applicable |
| G04 — Authorization | Positive/negative access and cluster/app/tenant isolation |
| G05 — Browser and host | Real supported Argo CD host, E2E, console/network/a11y |
| G06 — Helm/Kubernetes | Package lint/render/schema/policy/install/smoke/upgrade/rollback/uninstall |
| G07 — Security/supply chain | SAST, dependencies, secrets, containers, manifests, CI, findings |
| G08 — Performance | Benchmarks, resource usage, budget results |
| G09 — Reliability | Health, failure isolation/recovery, diagnostics, bounded work |
| G10 — Air gap | Verified complete bundle, restricted-network install/smoke |
| G11 — Documentation | Versioned refs, examples, links, config and runbooks |
| G12 — Release candidate | Versions, Helm artifact, image digests, SBOM, checksums, provenance, exact candidate install/dry-run |
| G13 — Review | Scope, regression/security review, feedback |
| G14 — Final qualification | Supported matrix, all required gates on exact release candidate |

Allowed results: **PASS** (actually executed, satisfied criteria), **FAIL** (executed, failed), **BLOCKED** (required but unable to execute/verify), **NOT_APPLICABLE** (demonstrably outside scope, rationale; never exclude required release gates). Record gate/date/SHA or worktree diff, exact command/CI job, tool versions, environment/config, result, sanitized evidence/link, limitations and artifact digest where relevant. Rerun affected gates after changes and full matrix for final candidate.

Discover/adapt `go test ./...`, `go test -race ./...`, `go vet ./...`, repo lint/build/test scripts, E2E, `helm lint`, `helm template`, `helm package`, schema/policy validation, disposable-cluster smoke checks, SAST/vulnerability scanners and CI logs. Never run live-cluster changes by default.

Do not disable checks, weaken assertions/auth, exclude risky files, hardcode output or fabricate results to pass. Fix cause or mark blocker.

Done means scoped acceptance met, understandable code reviewed, security/compatibility/resource/operational risks addressed, observed tests and evidence, updated docs/examples/config/migrations, explicit blockers/next action and justified scores.

## 11. Git workflow and approvals

Inspect Git first; preserve uncommitted/unrelated user work. Small focused branches/commits (proposed `feat/argoorbit-m<NN>-<topic>` or `fix/argoorbit-<topic>`); discover base. Local branches/commits within authorized development; push/Draft PR only within current owner-authorized workflow, otherwise prepare locally and ask.

Never force-push, rewrite shared history, delete branches, bypass protections, self-approve/merge, change repo settings, create release tags, publish public packages/releases, alter credentials or modify live infrastructure without explicit owner authorization. No production/private probing/deployment without permission, context, blast radius and rollback. Prefer disposable test clusters and synthetic data.

Review diff before commit/PR. PR includes motivation, scope/design, security/compatibility, migration/rollback, tests/gates/evidence and blockers. Verify review fixes. Ask for material decisions (major architecture/compatibility break, dependencies/services/cost/risk); continue safe independent work.

## 12. Code Review Rules

Prioritize concrete, reachable findings: auth/isolation bypass or untrusted identity; unbounded queries/cache/cardinality/concurrency or missing cancellation; wrong telemetry attribution or false healthy state; insecure RBAC/TLS/credentials/proxy; host incompatibility/stale UI/unsafe rendering; privileged untrusted CI/dependencies; Helm install/upgrade/mirror/air-gap regression; version or release integrity mismatch; removed/weakened tests, hidden failures or unsupported scores. Cite path/lines, trigger, impact and verification/fix. Distinguish hypotheses from confirmed issues; use CI for formatting; keep sensitive findings private.

## 13. Session handoff

Update persistent state and report: milestone/work item; branch/SHA/worktree; objective/acceptance; skills/tools used; changes/files/interfaces; tests and gate results with evidence/environment; score changes/rationale; security/compatibility/migration implications; known blockers; next smallest task; owner decisions; PR/CI/candidate references. Separate implemented, verified and published. If interrupted, leave resumable state; do not regenerate completed roadmap.

## 14. Launch and continuation

Reading this file alone does not authorize external writes, releases or unrelated rewrites.

First authorized roadmap session: begin M0; audit and baseline, initialize state, present prioritized findings, then perform small authorized foundation and confirmed P0 work batches.

Future sessions: read STATUS/ROADMAP/SCORECARD/QUALITY-GATES/EVIDENCE, compatibility and ADRs; reconcile Git and CI, execute next unblocked item, test/review/document, update state and evidence.

First-session prompt:

> Read and follow AGENTS.md. Start ArgoOrbit Milestone 0 on the actual checked-out baseline. Audit architecture and trust boundaries, run safe baseline checks, establish evidence-based scores, backlog and persistent state. Implement the first safe authorized high-priority work package and verify it. Do not merge, publish releases or change live infrastructure.

Continuation prompt:

> Read and follow AGENTS.md. Reconcile development status, roadmap, scorecard, gates and evidence with Git and CI. Continue the next unfinished authorized work item; implement, test, review, update docs and durable evidence, report blockers and next step. Do not publish or deploy without explicit approval.

Build, prove, document, package and maintain ArgoOrbit as a trustworthy open-source product, one verified milestone at a time.

## 15. Existing repository-specific engineering conventions

Build the extension with `cd ui && npm ci && npm run build && npm test`. Use strict TypeScript and the React runtime exposed by Argo CD. Render resource fields through an explicit allowlist. Keep API calls same-origin and respect the configured base path. Test registration after every bundle change. Require a disposable cluster installation, isolation tests and offline startup evidence before declaring a release supported.
