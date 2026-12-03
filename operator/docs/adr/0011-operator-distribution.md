# 0011. Where the operator is published

- Status: Proposed
- Date: 2026-12-03

## Context

The application images are published to `quay.io/zleblanc` by `publish-images.yml` using `QUAY_USERNAME`/`QUAY_TOKEN`. The operator needs an image and an install manifest, and later OLM artifacts.

## Decision (proposed, pending maintainer confirmation)

- Operator image: `quay.io/zleblanc/openflake-operator:<tag>`, multi-arch, built on `operator-v*` tags with the existing Quay credentials.
- Install manifest: `install.yaml` (CRDs, RBAC, Deployment pinned to the tag) attached to the GitHub Release; install with `kubectl apply -f`.
- OLM (OpenShift): bundle and catalog images in the same Quay namespace, in a later phase.
- If the project moves to a shared organisation namespace, the registry is a single parameter in the workflow and `config/manager`.

## Consequences

- Requires an `operator-release.yml` workflow (not written yet).
- No operator image exists until the first `operator-v*` tag is pushed.
