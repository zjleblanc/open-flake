# 0007. Kubernetes-agnostic with runtime OpenShift detection

- Status: Accepted
- Date: 2026-12-03

## Context

Primary target is vanilla Kubernetes; OpenShift must also work without a separate build.

## Decision

Use only core Kubernetes APIs by default. At startup the operator discovers whether `route.openshift.io/v1` exists and, if so, may create a Route instead of an Ingress. Workloads set no fixed UID/GID and drop all capabilities, so they run under OpenShift's `restricted-v2` SCC and Kubernetes `restricted` Pod Security. No OpenShift types are required in non-OpenShift clusters.

## Consequences

- Images must run as an arbitrary UID. The backend entrypoint currently starts as root and drops to the `openflake` user with `gosu`, which `restricted-v2` forbids. This is an **accepted, documented gap**: the operator does not work around it, and the required app-side changes are listed in `docs/operator.md` ("OpenShift") to be done separately in the app. Vanilla Kubernetes is unaffected.
- OLM packaging is optional and later; plain `install.yaml` is the primary install path.
