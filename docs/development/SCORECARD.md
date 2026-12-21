# Maturity scorecard

The baseline at `f087746`, assessed on 2026-12-18, was **56/140**. The current score is **57/140** using the scale in [AGENTS.md](../../AGENTS.md) and the conditions in [EVIDENCE.md](EVIDENCE.md).

Testing advances from 4 to 5 after repeatable hosted tests deployed the packaged backend, verified the exact scoped log response and provider call counts, and measured ingress controls. Security still has an open P0 ownership/lifecycle gap and requires full supply-chain qualification. [Packaged fixture results](EVIDENCE.md#2026-12-18-m2-01-packaged-log-path-and-ingress)

M9-01 now has development image and dependency scanner evidence. The score remains 57/140 while the unresolved ownership contract, scanner findings, candidate and platform qualification remain open. [Supply-chain evidence](EVIDENCE.md#2026-12-21-m9-01-development-supply-chain-checks)

The owner approved current ownership only and scoped authoritative read access. Development-level installer advisories were removed and source, image, history and manifest gates passed, with additional provider contract coverage and successful ownership API prerequisites. The score remains 57/140 with successful direct Pod and Deployment owner-chain host qualification. Independent lifecycle, entitlement and full candidate security work remain open. [Installer remediation](EVIDENCE.md#2026-12-21-m9-01-installer-remediation-and-automated-checks) · [Provider contract](EVIDENCE.md#2026-12-21-m3-01-provider-response-contract-subset) · [Ownership evidence](EVIDENCE.md#2026-12-21-m2-02-scoped-ownership-authority)

| Dimension | Score /10 | Evidence and gap | Next evidence |
| --- | ---: | --- | --- |
| Product vision | 7 | Plan and README define application-centric workflows and scope. Preview tests exercise primary inventory interactions. Operator/tenant workflows lack host validation. | Validate core use cases and acceptance with the supported host in M2/M5. |
| Technology selection | 6 | Go standard library and locked TS stack build in CI. React externals are verified in the registration test. Container, local and CI compiler versions differ and host compatibility is open. | Pin and justify supported runtimes and qualify exact builds in M1/M2. |
| Architecture | 5 | UI, Argo CD and provider have identifiable boundaries and bounded fixture behavior. Configured identities are static and provider code is embedded in the handler. | Qualify trust boundaries and document authoritative lifecycle identity in M2. |
| Maintainability | 5 | Small source tree, locked builds and reproducible test entry points. Backend implementation and contract tests have limited separation and breadth. | Standardize check commands and characterize behavior before refactoring in M1/M3. |
| Security | 3 | Packaged destination, scope, TLS and ingress controls passed in disposable Kind. Authoritative ownership, tenant lifecycle and supply-chain qualification remain open. | Verify M2-02 and close M9 release gates. |
| UI/UX | 4 | Standalone registration, light/dark inventory interactions, and log identity reset/cancellation regression. Real host, subpath, failure states and accessibility are unqualified. | Execute host and accessibility scenarios in M5. |
| Extensibility | 3 | Core inventory calls native Argo CD independently. Logs are hardwired to Elasticsearch with no tested capability or provider contract. | Introduce and test a documented contract in M4. |
| Testing | 5 | Hosted CI installs the exact chart package and checks the live proxy, log scope and ingress on a disposable host. Lifecycle and real-browser regression coverage remain limited. | Add ownership churn, browser and deployment lifecycle suites in M2/M5/M7/M8. |
| Air-gap readiness | 2 | Transfer script and build definitions exist. No offline asset inventory or observed disconnected deployment. | Qualify and verify exact transfer package in M12. |
| Production readiness | 2 | Development chart lint/render/package and bounded backend implementation. Compatibility, deployment/recovery, isolation and legal release readiness are open. | Run disposable install and lifecycle qualifications before candidate use. |
| Documentation | 5 | README, examples, screenshots and plan are useful for development. Versioned operator references, API/provider and troubleshooting guides are missing. | Validate complete operator and contributor docs against qualified versions in M13. |
| Release engineering | 3 | OCI build definitions, source CI and packaged development chart. No reproducible candidate, publishing automation, manifest or provenance. | Dry-run exact artifacts and verify integrity in M14. |
| Performance/scalability | 3 | Backend applies time, response and concurrency limits. No capacity budget, benchmark or overload evidence. | Define representative workloads and run M10 measurements. |
| Operational reliability | 4 | HTTPS probes, bounded provider timeout and graceful shutdown in source. Restart/recovery, provider failure and diagnostics are unqualified. | Exercise provider failure, termination, restart and recovery in M11. |
