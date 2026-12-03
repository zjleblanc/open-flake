# 0001. Implement the operator in Go with Kubebuilder

- Status: Accepted
- Date: 2026-12-03

## Context

Options were a Helm-based operator (fastest start) or Go with controller-runtime. We need status conditions, generated Secrets, DB-readiness gating, upgrade ordering and runtime API discovery (see ADR 0007), none of which fit declarative Helm templating well.

## Decision

Go and Kubebuilder (controller-runtime). Scaffold with `kubebuilder`; OLM bundles are produced later with `operator-sdk` tooling.

## Consequences

- Contributors need a Go toolchain (pinned in `operator/go.mod`); the Python/TS app contributors do not.
- Generated code (CRDs, deepcopy, RBAC) is committed and CI fails if it is stale.
- Full control of reconcile logic, at the cost of more code than a Helm chart.
