# Operator Architecture Decision Records

One short file per decision, numbered, never rewritten after acceptance. To change a decision, add a new ADR that supersedes the old one and update the old one's status.

Format: Status, Context, Decision, Consequences. Copy `0000-template.md`.

| ADR | Title | Status |
|-----|-------|--------|
| [0001](0001-go-and-kubebuilder.md) | Implement the operator in Go with Kubebuilder | Accepted |
| [0002](0002-monorepo-and-release-tags.md) | Monorepo layout and independent release tags | Accepted |
| [0003](0003-api-group-and-versioning.md) | API group `openflake.io`, starting at v1alpha1 | Accepted |
| [0004](0004-thin-crd-env-passthrough.md) | Thin CRD with env passthrough | Accepted |
| [0005](0005-app-owns-migrations.md) | The application owns database migrations | Accepted |
| [0006](0006-managed-postgres-statefulset.md) | Operator-managed Postgres as a simple StatefulSet | Accepted |
| [0007](0007-platform-agnostic-openshift.md) | Kubernetes-agnostic with runtime OpenShift detection | Accepted |
| [0008](0008-testing-strategy.md) | Testing strategy across Kubernetes and OpenShift | Accepted |
| [0009](0009-service-naming-and-backend-host.md) | Per-instance resource names and an explicit nginx backend host | Accepted |
| [0010](0010-database-flavor.md) | Database flavor selected by platform | Accepted |
| [0011](0011-operator-distribution.md) | Where the operator is published | Accepted |
| [0012](0012-optional-user-roles.md) | Optional user-facing ClusterRoles are a separate, opt-in install | Accepted |
