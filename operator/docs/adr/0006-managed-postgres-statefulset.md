# 0006. Operator-managed Postgres as a simple StatefulSet

- Status: Accepted
- Date: 2026-12-03

## Context

Users want `apply operator, apply OpenFlake` with no other prerequisites. CloudNativePG would add a hard dependency; external Postgres is useful but not needed first.

## Decision

The operator creates a single-replica `postgres:16-alpine` StatefulSet, PVC, headless Service and a generated credentials Secret, owned by the `OpenFlake`. Support for external PostgreSQL (`spec.database.external.secretRef`) is deferred and tracked as an upstream GitHub issue once this merges.

## Consequences

- No HA or backups in v1; documented as dev/small-install grade.
- PVC is retained on CR deletion by default to protect data.
- The database mode is isolated behind one reconciler so external DB slots in without reshaping the API.
