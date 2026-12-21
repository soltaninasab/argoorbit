# Development status

**Milestone** M2-01 fixture verified, M2-02 direct Pod and Deployment validated, isolated lifecycle checks in qualification · **Branch** `feat/argoorbit-initial-release` · **Baseline** `f087746bc7d5513c9111d65b0e14ad95e0916e3f` · [Draft PR #1](https://github.com/soltaninasab/argoorbit/pull/1)

## Completed work

- Reconciled source and Git history with the draft PR, branch-head CI and existing plan. Reviewed Go, frontend, provider configuration, manifests, build and transfer definitions, tests, dependency inputs and repository governance.
- Reproduced locked frontend, preview-browser and chart checks. Recorded the Windows/Ubuntu evidence, limitations, and fourteen baseline scores in [EVIDENCE.md](EVIDENCE.md) and [SCORECARD.md](SCORECARD.md).
- Established the [architecture and trust boundaries](../architecture/BASELINE.md), [compatibility matrix](COMPATIBILITY.md), [quality gates](QUALITY-GATES.md), [prioritized roadmap](ROADMAP.md), and [first decision record](../architecture/adr/0001-require-unambiguous-named-log-destination.md).
- Implemented and locally validated M0-01 in the Go handler with 12 authorization cases plus formatting, vet and build. Log search denies server-address or ambiguous destination contexts and repeated identity headers before contacting Elasticsearch. The configured named grant retains its existing query and output contract. Use the guidance in [README.md](../../README.md) when evaluating an experimental install. [M0-01 source commit](https://github.com/soltaninasab/argoorbit/commit/e9150d2e95b4244e5db7028e710c8722ada5b181)
- Completed M1-01. PR CI uses immutable Action references, pinned Go and Node, and a separate checksum-pinned Helm job. Both Ubuntu jobs passed, and Helm rendered the packaged and source charts identically on Windows and Ubuntu. [M1-01 evidence](EVIDENCE.md#2026-12-18-m1-01)
- Verified the first M2-01 cases in disposable Kind. Argo CD 3.6.7 served HTTPS, the native proxy accepted a permitted app and extension request, and it returned HTTP 401 for a different app and an account without extension invoke. The fixture uses Argo CD's version endpoint and deletes the cluster on exit. [Native proxy evidence](EVIDENCE.md#2026-12-18-m2-01-native-proxy-rbac)
- Verified the packaged ArgoOrbit backend through the patched Argo CD proxy in disposable Kind. Its Secret-backed key and private CA settings worked. One authorized request returned the exact scoped record and six denied requests added zero provider calls. Ingress was blocked for an unrelated pod in the Argo CD namespace and a matching label in another namespace. [Packaged fixture evidence](EVIDENCE.md#2026-12-18-m2-01-packaged-log-path-and-ingress)
- Advanced M9-01 independently of M2-02. Pinned both OCI builders and runtime base indexes, verified the copied extension bundle, and added npm, Go and High/Critical OCI advisory gates. The local redacted history scan and corrected manifest lint passed. [Evidence](EVIDENCE.md#2026-12-21-m9-01-development-supply-chain-checks)
- Replaced the BusyBox extension runtime with a static Go installer that preserves the output path and copied bytes. Image, manifest, and redacted history checks passed in hosted CI. [Installer and automated checks](EVIDENCE.md#2026-12-21-m9-01-installer-remediation-and-automated-checks)
- Advanced M3-01 provider response validation. The 12 existing authorization tests and 17 new provider-response cases passed, as did source and packaged-fixture CI. [Evidence](EVIDENCE.md#2026-12-21-m3-01-provider-response-contract-subset)
- Started approved M2-02. The real Argo CD fixture proves scoped Application and managed resource-tree UID reads, expected cluster-name lookup, matching live Pod and cluster namespace UID reads, denied unrelated reads, and identification of a recreated same-name Application. [Ownership evidence](EVIDENCE.md#2026-12-21-m2-02-scoped-ownership-authority)

- Implemented the first direct Pod resolver increment: immutable grant validation, scoped live Argo CD and Kubernetes ownership reads before and after the provider request, exact cluster UID filtering, and denied controller-owned Pods pending owner-chain support. Local TLS authority regression tests, configuration tests, Go build/vet, Helm and shell/manifest lint passed. Hosted fixture, Go race, image, history and Helm checks passed at c864e80. [Evidence](EVIDENCE.md#2026-12-21-m2-02-direct-pod-resolver)

- Advanced M5-01 independently. The log view keys local state to the Application UID, project and named destination, disables unavailable identity contexts, and aborts old requests on scope changes. Locked build, registration and three local preview-browser tests passed. Real-host browser qualification remains open. [Evidence](EVIDENCE.md#2026-12-21-m5-01-log-view-identity)

## Open work and blockers

- The owner approved current Pod ownership only and scoped authoritative read access on 2026-12-21. M2-02 now has direct Pod host evidence. The bounded Deployment owner path passed local and hosted tests at 191bcf3. The expanded fixture verified dedicated log entitlement, authority revocation/restoration, tracking reassignment/restoration, and recreated Application with unchanged Pod UIDs. It failed with HTTP 502 immediately after the deliberate regrant rollout. A bounded provider-count-checked rollout retry is pending hosted validation. Collector and broader compatibility qualification remain open. [Accepted ADR](../architecture/adr/0002-authoritative-log-ownership.md)
- The three BusyBox advisory matches were eliminated from the development image by replacing the multi-call runtime with a static Go installer. Full candidate security and source review remain open.
- Production qualification is open across host browser, deployment lifecycle, full security and dependency review, performance, operations, offline and release-candidate gates. The maturity score is **57/140**.
- License, canonical module path and public distribution destinations remain owner decisions. Existing module and chart defaults are documented in [COMPATIBILITY.md](COMPATIBILITY.md). The FMRA environment does not have authorization for this work.

## Exact next action

Qualify the independent lifecycle and entitlement fixture. After it passes, review M2-02 acceptance and address any missing project/cluster reassignment or concurrency cases as needed before proceeding to real-host frontend lifecycle. Other controller kinds remain denied pending qualification. [Roadmap](ROADMAP.md#prioritized-backlog)

## Tools and handoff

Used Git, the GitHub connector and GitHub Actions API, PowerShell, Node/npm, Playwright with installed Edge, and checksum-verified Go and Helm. Applied Codex Security threat modeling and the React best-practices review guidance. ArgoOrbit project skills listed in `AGENTS.md` were not discovered in the repository or local skill roots.

M1 and M2 fixture work also used actionlint, upstream release metadata and registry manifest digests. The workflow review reused the CI trust boundary in the [architecture model](../architecture/BASELINE.md).
