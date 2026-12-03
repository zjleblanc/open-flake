# 0004. Thin CRD with env passthrough

- Status: Accepted
- Date: 2026-12-03

## Context

OpenFlake adds settings frequently (`backend/app/config.py`). A CRD field per setting would make every app change require an operator change.

## Decision

Typed CRD fields only for what the operator must reason about: version/images, replicas, resources, database, attachments storage, ingress/TLS, admin credentials. All other backend configuration goes through `spec.backend.env` and `spec.backend.envFrom`, passed verbatim to the container. The operator derives only `BASE_URL`, `CORS_ORIGINS` and `DATABASE_URL`, and users may override them via `env`.

## Consequences

- New app settings work immediately without an operator release.
- Less validation for passthrough values; the app remains the validator.
- A typed field is added only when the operator needs to act on the value.
