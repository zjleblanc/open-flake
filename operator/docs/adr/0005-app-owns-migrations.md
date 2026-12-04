# 0005. The application owns database migrations

- Status: Accepted
- Date: 2026-12-03

## Context

The backend runs Alembic on startup under a Postgres advisory lock (`backend/app/startup.py`), so concurrent replicas are safe.

## Decision

The operator does not run migration Jobs or know about schema versions. Upgrades roll the backend Deployment; readiness (`/health/ready`) gates traffic.

## Consequences

- Schema changes never require operator changes.
- Rollback to an older image after a forward migration is the user's responsibility; documented as unsupported.
- If migrations ever move out of startup, this ADR must be superseded.
