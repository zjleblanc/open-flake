# 0007. Kubernetes-agnostic with runtime OpenShift detection

- Status: Accepted
- Date: 2026-12-03

## Context

Primary target is vanilla Kubernetes; OpenShift must also work without a separate build.

## Decision

Use only core Kubernetes APIs by default. At startup the operator discovers whether `route.openshift.io/v1` exists and, if so, may create a Route instead of an Ingress. Workloads set no fixed UID/GID, use the RuntimeDefault seccomp profile and disable privilege escalation. They do **not** yet drop all capabilities (amended below). No OpenShift types are required in non-OpenShift clusters.

## Consequences

- The application images run as an arbitrary non-root UID in group 0 (backend entrypoint skips `gosu`/`install` unless started as root; runtime directories are group-0 writable). Root-start behaviour for compose/Podman is unchanged. Verified with Podman as UID 1000690000:0 with all capabilities dropped.
- All operator-created pods set `runAsNonRoot`, `RuntimeDefault` seccomp, no privilege escalation and drop ALL capabilities, so they satisfy the Kubernetes `restricted` Pod Security Standard.
- On OpenShift no UID/GID/fsGroup is set (restricted-v2 assigns them); elsewhere the image UID and an fsGroup are pinned so volumes are writable.
- The upstream Postgres image cannot run as an arbitrary UID, so OpenShift uses a different database image (ADR 0010).
- OLM packaging is optional and later; plain `install.yaml` is the primary install path.
