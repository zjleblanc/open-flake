# 0003. API group `openflake.io`, starting at v1alpha1

- Status: Accepted
- Date: 2026-12-03

## Context

The API group is hard to change after users create resources. The project is vendor-neutral and may be upstreamed.

## Decision

Group `openflake.io`, kind `OpenFlake`, version `v1alpha1`. Promote to `v1beta1`/`v1` only with conversion support once the spec stabilises.

## Consequences

- v1alpha1 permits breaking changes between operator minors; release notes must call them out.
- The group is not tied to any registry or organisation.
