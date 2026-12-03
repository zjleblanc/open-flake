# 0007. Kubernetes-agnostic with runtime OpenShift detection

- Status: Accepted
- Date: 2026-12-03

## Context

Primary target is vanilla Kubernetes; OpenShift must also work without a separate build.

## Decision

Use only core Kubernetes APIs by default. At startup the operator discovers whether `route.openshift.io/v1` exists and, if so, may create a Route instead of an Ingress. Workloads set no fixed UID/GID, use the RuntimeDefault seccomp profile and disable privilege escalation. They do **not** yet drop all capabilities (amended below). No OpenShift types are required in non-OpenShift clusters.

## Consequences

- Images must run as an arbitrary UID. The backend entrypoint currently starts as root and drops to the `openflake` user with `gosu`, which `restricted-v2` forbids. This is an **accepted, documented gap**: the operator does not work around it, and the required app-side changes are listed in `docs/operator.md` ("OpenShift") to be done separately in the app. Vanilla Kubernetes is unaffected.
- OLM packaging is optional and later; plain `install.yaml` is the primary install path.
- Amendment (implementation): capabilities cannot be dropped yet. The backend and frontend images, and the upstream Postgres image, start as root and switch user (`gosu`, nginx, `su-exec`), which needs SETUID/SETGID/CHOWN. Dropping them is part of the same app-side non-root work as above.
