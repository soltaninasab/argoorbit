# Development status

**Milestone** M2-01 fixture verified, M2-02 awaiting an ownership decision · **Branch** `feat/argoorbit-initial-release` · **Baseline** `f087746bc7d5513c9111d65b0e14ad95e0916e3f` · [Draft PR #1](https://github.com/soltaninasab/argoorbit/pull/1)

## Completed work

- Reconciled source and Git history with the draft PR, branch-head CI and existing plan. Reviewed Go, frontend, provider configuration, manifests, build and transfer definitions, tests, dependency inputs and repository governance.
- Reproduced locked frontend, preview-browser and chart checks. Recorded the Windows/Ubuntu evidence, limitations, and fourteen baseline scores in [EVIDENCE.md](EVIDENCE.md) and [SCORECARD.md](SCORECARD.md).
- Established the [architecture and trust boundaries](../architecture/BASELINE.md), [compatibility matrix](COMPATIBILITY.md), [quality gates](QUALITY-GATES.md), [prioritized roadmap](ROADMAP.md), and [first decision record](../architecture/adr/0001-require-unambiguous-named-log-destination.md).
- Implemented and locally validated M0-01 in the Go handler with 12 authorization cases plus formatting, vet and build. Log search denies server-address or ambiguous destination contexts and repeated identity headers before contacting Elasticsearch. The configured named grant retains its existing query and output contract. Use the guidance in [README.md](../../README.md) when evaluating an experimental install. [M0-01 source commit](https://github.com/soltaninasab/argoorbit/commit/e9150d2e95b4244e5db7028e710c8722ada5b181)
- Completed M1-01. PR CI uses immutable Action references, pinned Go and Node, and a separate checksum-pinned Helm job. Both Ubuntu jobs passed, and Helm rendered the packaged and source charts identically on Windows and Ubuntu. [M1-01 evidence](EVIDENCE.md#2026-12-18-m1-01)
- Verified the first M2-01 cases in disposable Kind. Argo CD 3.6.7 served HTTPS, the native proxy accepted a permitted app and extension request, and it returned HTTP 401 for a different app and an account without extension invoke. The fixture uses Argo CD's version endpoint and deletes the cluster on exit. [Native proxy evidence](EVIDENCE.md#2026-12-18-m2-01-native-proxy-rbac)
- Verified the packaged ArgoOrbit backend through the patched Argo CD proxy in disposable Kind. Its Secret-backed key and private CA settings worked. One authorized request returned the exact scoped record and six denied requests added zero provider calls. Ingress was blocked for an unrelated pod in the Argo CD namespace and a matching label in another namespace. [Packaged fixture evidence](EVIDENCE.md#2026-12-18-m2-01-packaged-log-path-and-ingress)
- Advanced M9-01 independently of M2-02. Pinned both OCI builders and runtime base indexes, verified the copied extension bundle, and added npm, Go and High/Critical OCI advisory gates. The local redacted history scan and corrected manifest lint passed. [Evidence](EVIDENCE.md#2026-12-21-m9-01-development-supply-chain-checks)

## Open work and blockers

- M2-02 requires a decision on eligibility for departed Pods and authority to read current ownership and stable cluster identity. Keep live log access outside qualification scope. [Proposed ADR](../architecture/adr/0002-authoritative-log-ownership.md)
- Three BusyBox advisory matches remain open (one Medium, two Low). The supported replacement or a smaller init runtime needs verification; full candidate security qualification remains open.
- Production qualification is open across host browser, deployment lifecycle, full security and dependency review, performance, operations, offline and release-candidate gates. The maturity score is **57/140**.
- License, canonical module path and public distribution destinations remain owner decisions. Existing module and chart defaults are documented in [COMPATIBILITY.md](COMPATIBILITY.md). The FMRA environment does not have authorization for this work.

## Exact next action

If the owner approves [ADR 0002](../architecture/adr/0002-authoritative-log-ownership.md), use the disposable host to verify scoped Application and resource-tree lookup and an immutable cluster binding, then add an Application recreation denial regression. While that decision is pending, continue M9-01 by qualifying a pinned BusyBox replacement against the three advisory matches and the extension copy test, then automate the redacted history and manifest checks in CI. [Roadmap](ROADMAP.md#prioritized-backlog)

## Tools and handoff

Used Git, the GitHub connector and GitHub Actions API, PowerShell, Node/npm, Playwright with installed Edge, and checksum-verified Go and Helm. Applied Codex Security threat modeling and the React best-practices review guidance. ArgoOrbit project skills listed in `AGENTS.md` were not discovered in the repository or local skill roots.

M1 and M2 fixture work also used actionlint, upstream release metadata and registry manifest digests. The workflow review reused the CI trust boundary in the [architecture model](../architecture/BASELINE.md).
