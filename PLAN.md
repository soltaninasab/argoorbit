# ArgoOrbit implementation plan

Current engineering milestones, release blockers, and reproducible results are maintained in the [development roadmap](docs/development/ROADMAP.md), [status](docs/development/STATUS.md), and [evidence log](docs/development/EVIDENCE.md). The notes below describe the initial implementation.

| Phase | Acceptance evidence | Status |
| --- | --- | --- |
| Foundation | Buildable source, engineering rules, brand | In progress |
| Argo CD integration | Extension loading and authorization in a disposable cluster | Pending |
| Observability | Authorized inventory, metrics, historical logs, events and alerts | Pending |
| Networking and security | Hubble, topology, Trivy, Kyverno and resource inspection | Pending |
| UI quality | Interaction tests and reviewed light/dark screenshots | Pending |
| Production readiness | Isolation, offline, HA and rollback tests | Pending |
| Delivery | Remote commits, CI and release artifacts | Pending |

## Development branch evidence
- The TypeScript extension builds and passes its bundle registration test. Inventory, managed resource listings, owner references and bounded Elasticsearch message search have source implementations.
- The backend, development chart, image definitions, CI workflow and offline transfer script are present. Production release qualification and the remaining product modules are pending.
- Local verification passed for Go tests, vet and build, strict TypeScript build, bundle registration, light/dark browser interactions, Helm lint, template rendering and chart packaging. Cluster, provider, offline and release validation are outstanding.
