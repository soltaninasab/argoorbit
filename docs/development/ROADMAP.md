# ArgoOrbit development roadmap

The milestone scope and release contract in [AGENTS.md](../../AGENTS.md) govern execution. The baseline is `f087746`. Use [STATUS.md](STATUS.md) to resume work, [QUALITY-GATES.md](QUALITY-GATES.md) for commands and pass criteria, and [EVIDENCE.md](EVIDENCE.md) to record outcomes.

## Prioritized backlog

| Priority | Item | Evidence and dependency | Acceptance |
| --- | --- | --- | --- |
| P0 · M0-01 | Fail closed on ambiguous log destination and repeated proxy identity | The backend uses a static cluster-name grant, and upstream documents the patched proxy boundary. | Valid named grant queries the provider with exact existing filters. Missing, mismatched, conflicting or repeated context receives 403 without contacting the provider. Document the practical compatibility and rollback. |
| P0 · M2-01 | Qualify the Argo CD proxy and backend boundary | Verified on disposable Kind. Native proxy RBAC, packaged scoped logs, Secret injection, exact provider-call counting and ingress policy passed. Handler tests cover malformed context. [Packaged fixture evidence](EVIDENCE.md#2026-12-18-m2-01-packaged-log-path-and-ingress) | Registered extension works under native authorization. Normal operator access succeeds. Denied app/project/cluster, malformed or repeated context, direct backend access, and URL-only destination cases cannot disclose logs or reach the provider. Verify the configured secret injection and network policy. |
| P0 · M2-02 | Establish stable application, resource, and cluster identity for logs | Owner approved current ownership only and scoped read access. Disposable Argo CD/Kubernetes ownership API and recreation prerequisites passed. The first direct Pod resolver is implemented and locally tested, including immutable Application/cluster UID binding and live tracking checks. Hosted fixture qualification and bounded controller owner-chain support remain open. [Accepted ADR](../architecture/adr/0002-authoritative-log-ownership.md) · [Ownership evidence](EVIDENCE.md#2026-12-21-m2-02-scoped-ownership-authority) | Design reviewed before adding privileges. Verify project reassignment, cluster identity changes, Application recreation and Pod UID churn fail closed or resolve to current authorized scope. Demonstrate that extension invoke has the intended log entitlement. |
| P0 · M9-01 | Clear release and redistribution blockers | In progress. Development image, dependency, automated redacted history and manifest checks have evidence. BusyBox dependency removed and rescanned. Source security review, license and candidate qualification remain open. [Evidence](EVIDENCE.md#2026-12-21-m9-01-development-supply-chain-checks) | Owner approves license and public destinations. Dependency, CI, secret, container and manifest review reports reproducible results, with no unresolved release blockers. Published artifacts require separate owner authorization. |
| P1 · M1-01 | Reproducible bootstrap and initial PR gate coverage | Completed source and Helm CI with pinned tools, bounded jobs and documented local checks. [Run evidence](EVIDENCE.md#2026-12-18-m1-01) | Clean-checkout formatting, locked frontend build/test, Go vet/race/build, and Helm package validation pass in read-only PR CI. |
| P1 · M1-02 | Resolve historical module and image-owner names | Owner decision for public naming and OCI destinations. Existing paths are recorded in [COMPATIBILITY.md](COMPATIBILITY.md). | Confirm canonical paths and apply a compatible migration after approval. |
| P1 · M3-01 | Validate provider configuration and response contracts | Partial completion. Response bounds, incomplete/malformed/oversized responses and slot release have regression evidence. Config, transport timeout and cancellation remain open. | Invalid config has actionable errors. Test exact output bounds, malformed/partial/oversize responses, cancellation, timeout, and slot release. Document limits and keep scoped output stable. |
| P1 · M5-01 | Verify host navigation and lifecycle | Inventory test covers the standalone fixture. `Inspector` log key uses namespace/name/project; render path has no lifecycle check for same-key Application recreation. | Validate registration, navigation and API routing at root/subpath using real Argo CD. Cover same-identity lifecycle and rapid switching, error/empty/denied states, keyboard and responsive behavior. |
| P1 · M7-01 | Qualify deployment and hardening | Chart renders a Deployment, ClusterIP Service and ingress policy. Schema, dedicated readiness, image defaults and modular integrations need qualification. | Render and validate minimum, default, mirror and disabled variants; install exact package and test rollback/upgrade/uninstall and ingress isolation. Verify trust bundles, scheduling, image digest and existing Secret handling. |
| P2 · M13-01 | Contributor and operator documentation | README describes a development installation. Versioned operator reference, troubleshooting, maintenance and governance are incomplete. | Verify links, examples, credential/identity guidance and recovery against qualified versions and a clean clone. |
| P3 · M4/M6 | Extend providers and telemetry after the core boundary is qualified | Current Go path embeds one Elasticsearch adapter. Other modules are product proposals in [PLAN.md](../../PLAN.md). | Approve order and use cases, version contracts, then prove optional failures cannot break inventory or expose out-of-scope data. |

## Milestone sequence

Dates depend on observed exit gates. M1 tooling can proceed while M2 fixture access is blocked. M2 gates any expansion of sensitive telemetry, and M9 gates delivery of an approved candidate.

| Milestone | Prerequisites | Exit evidence |
| --- | --- | --- |
| M0 Baseline and plan | Existing draft branch and source | Source/trust inventory; reproducible baseline with explicit blockers; scored categories; durable state; M0-01 validated and reviewed. |
| M1 Engineering foundation | M0 | Clean bootstrap, deterministic source checks, pinned inputs and actionable CI. |
| M2 Argo CD integration and security correctness | M0 containment, M1 harness, disposable cluster | Real host positive/negative evidence and lifecycle isolation. No unresolved in-scope P0. |
| M3 Go backend | M1, verified M2 authority model | Typed contracts, bounded work, operational errors, lifecycle and race tests. |
| M4 Modular providers | M2–M3, approved provider scope | Versioned contracts, capabilities, independent config, contract and failure isolation tests. |
| M5 Native UI/UX | M2 host, M3–M4 contracts as applicable | Real host/browser workflows, lifecycle, error states and accessibility evidence. |
| M6 Operational telemetry | M2, M4, approved telemetry scope | Scope-safe representative integration and accurate freshness, bounds and failure states. |
| M7 Kubernetes and Helm | M1, M2 deployment assumptions | Render/policy/schema matrix, disposable install and lifecycle, least privilege and mirror inputs. |
| M8 Comprehensive tests | M2–M7 interfaces and fixtures | Risk-based deterministic CI matrix with tests for critical regressions and documented blocked cases. |
| M9 Security and supply chain | M1 onward, exit after reviewed candidate controls | Threat model, policy, reachable-finding review, license and supply-chain gates, tracked residual risk. |
| M10 Performance and scalability | M3–M8 representative harness | Agreed budgets and reproducible browser/backend/provider load and capacity evidence. |
| M11 Observability and reliability | M3–M10 operational requirements | Health, redacted diagnostics, failure isolation, termination and recovery demonstrated. |
| M12 Air gap | M7 and verified image/chart candidates | Complete verified transfer inventory and restricted-network install and upgrade. |
| M13 Documentation and governance | Qualified interfaces and workflows | Versioned documentation and validated snippets for users, contributors and operators. |
| M14 CI/CD and releases | M7–M13 release inputs | One versioning and release strategy, approved destinations, exact candidate dry-run with Helm package, checksums, SBOM and provenance. |
| M15 Final qualification | M0–M14 | All required gates on exact artifacts, compatibility support matrix, independent review and evidence-based scores. Owner decides readiness and publication. |
