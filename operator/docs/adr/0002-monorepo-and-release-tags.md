# 0002. Monorepo layout and independent release tags

- Status: Accepted
- Date: 2026-12-03

## Context

The app moves quickly and the operator must track deploy-relevant app changes (env vars, ports, probes). Splitting repos makes those changes easy to miss. The existing `publish-images.yml` triggers on `v*` tags.

## Decision

The operator lives in `operator/` in this repository. Operator releases use the tag prefix `operator-v*` (e.g. `operator-v0.1.0`), which does not match `v*`, so app and operator releases are independent. Operator CI is path-filtered to `operator/**` and `deploy/**`.

## Consequences

- One PR can change the app and the operator together, and e2e CI covers both.
- Two release streams to document; `docs/release-tagging.md` gets an operator section.
- The operator's default `spec.version` is bumped by automation when a stable app tag publishes.
