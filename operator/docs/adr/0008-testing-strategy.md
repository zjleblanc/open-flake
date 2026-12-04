# 0008. Testing strategy across Kubernetes and OpenShift

- Status: Accepted
- Date: 2026-12-03

## Context

The operator targets vanilla Kubernetes first and OpenShift second (ADR 0007). Maintainers have a local CRC/MicroShift cluster and a full OCP cluster available, but those are not reachable from GitHub-hosted CI.

## Decision

| Layer | Environment | Runs |
|-------|-------------|------|
| Unit and `envtest` | In-process API server | Every PR (CI) |
| e2e on vanilla Kubernetes | `kind` | Every PR touching `operator/**` or `deploy/**`; nightly against `latest` images |
| e2e on OpenShift | CRC/MicroShift (local), OCP (shared) | Manual before each operator release, following the release checklist in `operator/docs/operator.md`; results noted in the release PR |

OpenShift-specific behaviour (Route creation, `restricted-v2` SCC admission) is covered by unit tests with a fake discovery client in CI, and verified for real on CRC/OCP manually.

## Consequences

- OpenShift regressions can reach a PR undetected until the manual pass; the release checklist is the gate.
- If a self-hosted or cloud OpenShift runner becomes available, the manual layer can move into CI by superseding this ADR.
