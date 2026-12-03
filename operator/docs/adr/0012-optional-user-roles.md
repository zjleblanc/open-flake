# 0012. Optional user-facing ClusterRoles are a separate, opt-in install

- Status: Accepted
- Date: 2026-12-03

## Context

The Kubebuilder default install ships four extra ClusterRoles besides what the operator itself needs: `openflake-operator-openflake-viewer-role`, `-editor-role` and `-admin-role` (access to `openflakes.openflake.io`) and `openflake-operator-metrics-reader` (`GET /metrics`). None is bound to anyone and none aggregates into the built-in `admin`/`edit`/`view` roles, so on their own they grant nothing.

During the OpenShift validation the operator ran with only the roles it needs (6 cluster-scoped objects: Namespace, CRD, two ClusterRoles, two ClusterRoleBindings). Four additional cluster objects that nothing uses are noise for security reviews and for GitOps repositories that must enumerate every cluster-scoped object they own.

Without these roles, only cluster-admins can create an `OpenFlake`. OpenShift's built-in project `admin`/`edit` roles do not cover custom CRDs unless a role aggregates into them (OLM-installed operators get that automatically; a plain install does not).

The operator holds `routes/custom-host` so it can honour `spec.ingress.host`. Anyone allowed to create an `OpenFlake` can therefore cause a Route with an arbitrary hostname to be created, even if they could not create that Route themselves.

## Decision

- The default install (`config/default`, release asset `install.yaml`) contains only what the operator needs.
- The four roles move to a standalone kustomization, `config/user-roles`, released as a separate asset `user-roles.yaml` (`make build-user-roles`, `make deploy-user-roles`). Names are unchanged (`openflake-operator-` prefix).
- They do **not** aggregate into `admin`/`edit`/`view`. Granting access is an explicit act (a RoleBinding to one of these roles).
- Aggregation, if wanted later, will be a further opt-in component with the `routes/custom-host` caveat documented next to it. It is not built now.

## Consequences

- A restricted or GitOps install is the 6-object default; nothing else to prune or review.
- Teams that want non-cluster-admins to manage OpenFlakes apply `user-roles.yaml` and create bindings.
- The e2e suite installs `user-roles` explicitly, because its metrics test binds `metrics-reader`.
- Documentation must show both installs and state that creating an `OpenFlake` is a privileged operation.
