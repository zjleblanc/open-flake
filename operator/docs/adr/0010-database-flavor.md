# 0010. Database flavor selected by platform

- Status: Accepted
- Date: 2026-12-03

## Context

The upstream `postgres` image needs a passwd entry for its UID, so it cannot run as the arbitrary UID OpenShift's restricted-v2 SCC assigns. The sclorg/Red Hat PostgreSQL image is built for that (any UID in group 0) but uses a different contract: `POSTGRESQL_*` env vars and data in `/var/lib/pgsql/data`. Verified locally: `quay.io/sclorg/postgresql-16-c9s` starts as UID 1000690000:0 with all capabilities dropped and `pg_isready` is available.

## Decision

`spec.database.flavor` is `Upstream` or `SCLorg`. When unset it defaults to `SCLorg` on OpenShift (detected via the Route API) and `Upstream` elsewhere. Each flavor defines its default image, environment variables, data mount and UID (70 and 26). `spec.database.image` overrides the image but must follow the flavor's contract. The StatefulSet uses `fsGroupChangePolicy: OnRootMismatch` and, for Upstream, a `PGDATA` subdirectory so Postgres never sees group-writable data files.

## Consequences

- Switching flavor on an existing database is unsupported (different data paths).
- Upstream-flavor custom images must use UID 70 (alpine); Debian-based images (UID 999) need `flavor: SCLorg`-style handling or are unsupported.
- External PostgreSQL support (planned) bypasses this entirely.
