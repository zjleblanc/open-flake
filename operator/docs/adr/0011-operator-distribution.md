# 0011. Where the operator is published

- Status: Accepted
- Date: 2026-12-03

## Context

The application images are published to `quay.io/zleblanc` by `publish-images.yml` using `QUAY_USERNAME`/`QUAY_TOKEN`. The operator needs an image and an install manifest, and later OLM artifacts.

## Decision

- Operator image: `quay.io/zleblanc/openflake-operator:<tag>`, multi-arch, built on `operator-v*` tags with the existing Quay credentials.
- Install manifest: `install.yaml` (CRDs, RBAC, Deployment pinned to the tag) attached to the GitHub Release; install with `kubectl apply -f`.
- OLM (OpenShift): bundle and catalog images in the same Quay namespace, in a later phase.
- If the project moves to a shared organisation namespace, the registry is a single parameter in the workflow and `config/manager`.

## Consequences

- Released by `.github/workflows/operator-release.yml`, which reuses the `QUAY_USERNAME`/`QUAY_TOKEN` secrets and the `quay.io/zleblanc` namespace already used by `publish-images.yml`. `latest` moves only for stable `operator-vX.Y.Z` tags, matching the app convention.
- No operator image exists until the first `operator-v*` tag is pushed.
