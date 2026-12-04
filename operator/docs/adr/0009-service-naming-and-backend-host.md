# 0009. Per-instance resource names and an explicit nginx backend host

- Status: Accepted
- Date: 2026-12-03

## Context

The frontend image proxies to a host named `backend`, resolved by nginx's `resolver` directive. That directive ignores DNS search domains, so the short name cannot resolve on Kubernetes, and a fixed Service name `backend` would also limit a namespace to one OpenFlake.

## Decision

All resources are named `<openflake-name>-<component>`. The app gained `OPENFLAKE_BACKEND_HOST` (default `backend`, so compose is unchanged). The operator sets it to the fully qualified `<name>-backend.<namespace>.svc.<clusterDomain>`, because nginx will not expand search domains. The cluster domain defaults to `cluster.local` and is set with the operator's `--cluster-domain` flag. Several OpenFlakes can share a namespace.

## Consequences

- The frontend image must include the `OPENFLAKE_BACKEND_HOST` app change; the operator requires app versions that contain it (commit "Make nginx backend upstream host configurable").
- Clusters with a non-default DNS domain must pass `--cluster-domain` to the operator.
