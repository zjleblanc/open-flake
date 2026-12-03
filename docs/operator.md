# OpenFlake Operator

The operator (in [`operator/`](../operator)) deploys OpenFlake on Kubernetes from a single `OpenFlake` resource: a managed PostgreSQL, the backend, the frontend, storage, credentials and (optionally) an Ingress or OpenShift Route. Design decisions are recorded in [`operator/docs/adr/`](../operator/docs/adr).

> Status: `openflake.io/v1alpha1`. Breaking changes between operator minor versions are possible.

## Install

```bash
cd operator
make install                      # CRDs
make deploy IMG=<operator-image>  # operator in openflake-operator-system
kubectl apply -f config/samples/v1alpha1_openflake.yaml
kubectl get openflake -w
```

Use `--cluster-domain=<domain>` on the manager if the cluster DNS domain is not `cluster.local`.

## What gets created

For an OpenFlake named `<n>`: Secret `<n>-credentials` (generated once, never rotated), PVC `<n>-attachments`, StatefulSet and headless Service `<n>-postgres`, Deployment and Service `<n>-backend` and `<n>-frontend`, and Ingress/Route `<n>` when `spec.ingress` is set. Everything except the attachments PVC is garbage-collected with the OpenFlake. The attachments PVC and the Postgres data PVC are **retained** on deletion.

## Spec

| Field | Purpose |
|-------|---------|
| `version` (required) | Release tag for both images, e.g. `v1.2.3` |
| `imageRegistry`, `imagePullSecrets` | Image source (default `quay.io/zleblanc`) |
| `backend` / `frontend` | `replicas`, `resources`, `image` override; backend also `env`, `envFrom`, `classHierarchyConfigMaps` |
| `database` | `image`, `storageSize`, `storageClassName`, `resources` |
| `attachments` | `storageSize`, `storageClassName`, `accessMode`, or `existingClaim` |
| `admin` | `username`, `passwordSecretRef` (otherwise generated) |
| `ingress` | `host`, `className`, `annotations`, `tlsSecretName` |

The operator derives `DATABASE_URL`, `SECRET_KEY`, `ADMIN_*`, `BASE_URL`, `CORS_ORIGINS`, `ATTACHMENTS_PATH` and `CMDB_HIERARCHY_EXTRA_DIR`. Any other backend setting (see [configuration.md](configuration.md)) goes in `spec.backend.env`; a name set there overrides the derived value.

`backend.replicas > 1` requires `attachments.accessMode: ReadWriteMany` or an `existingClaim`; otherwise the resource is rejected with `Reconciled=False, reason InvalidSpec`.

Status conditions: `Reconciled`, `DatabaseReady`, `BackendReady`, `FrontendReady`, `Available`; `status.url` and `status.observedVersion` are also set.

## Upgrades

Change `spec.version`. The backend runs database migrations on startup (ADR 0005), so upgrades are a rolling update. Rolling back to an older image after a forward migration is unsupported.

## Limitations

- Postgres is a single replica with no backup or HA. External PostgreSQL support is planned.
- Requires app images that include `OPENFLAKE_BACKEND_HOST` (ADR 0009).

## OpenShift

The operator detects `route.openshift.io/v1` at startup and creates a Route (edge TLS, HTTP redirect) instead of an Ingress. It needs no OpenShift-specific build.

Known gaps, to be fixed **in the application images**, not in the operator (ADR 0007):

1. Backend: the entrypoint starts as root and drops to `openflake` via `gosu`. Under `restricted-v2` the pod runs as an arbitrary UID, so the entrypoint and `/data`, `/etc/openflake`, `/run/openflake` must work without root or `gosu`, with group-0 write permissions.
2. Frontend: nginx must run as an arbitrary UID: writable `/var/cache/nginx`, `/var/run`, `/tmp`, and `/etc/nginx/conf.d` for the generated config; it already listens on 8080.
3. Postgres (upstream image): needs an arbitrary-UID-compatible image or an SCC grant until a supported variant is chosen.
4. Once the images run non-root, the operator can drop all capabilities.

Until then, on OpenShift grant the namespace's service account the `anyuid` SCC, or use a cluster where that is acceptable.

## Development

```bash
cd operator
make test                              # unit + envtest
GOTOOLCHAIN=go1.26.0 make lint         # match the version in go.mod
make manifests generate                # after changing api/ or RBAC markers
```

CI (`operator-lint`, `operator-test`, `operator-e2e`) runs on every pull request touching `operator/**` or `deploy/**`.

### Release checklist (OpenShift is verified manually, ADR 0008)

1. CI green on the release PR, including kind e2e.
2. Apply the sample on CRC/MicroShift and on the OCP cluster; confirm `Available=True`, a Route is created, and login works.
3. Upgrade `spec.version` from the previous release and confirm a clean rollout.
4. Note the results in the release PR.
