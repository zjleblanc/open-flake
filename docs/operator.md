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

### Installing from a release

```bash
kubectl apply -f https://github.com/zjleblanc/open-flake/releases/download/operator-vX.Y.Z/install.yaml
# optional, see below:
kubectl apply -f https://github.com/zjleblanc/open-flake/releases/download/operator-vX.Y.Z/user-roles.yaml
```

`install.yaml` contains only what the operator needs. Cluster-scoped objects (these cannot live in a namespace): the Namespace, the CRD, and two ClusterRoles with their two ClusterRoleBindings (manager and metrics-auth).

### Who can create an OpenFlake (optional `user-roles.yaml`)

Out of the box only cluster-admins can create an `OpenFlake`. `user-roles.yaml` adds four ClusterRoles you can bind to users or groups: `openflake-operator-openflake-viewer-role`, `-editor-role`, `-admin-role` and `openflake-operator-metrics-reader`. They are not bound to anyone and do **not** aggregate into the built-in `admin`/`edit`/`view` roles (ADR 0012).

Creating an `OpenFlake` is a privileged operation: the operator can create a Route with any hostname on its behalf, so grant these roles deliberately.

```bash
kubectl create rolebinding alice-openflake -n my-ns \
  --clusterrole=openflake-operator-openflake-editor-role --user=alice
```

## What gets created

For an OpenFlake named `<n>`: Secret `<n>-credentials` (generated once, never rotated), PVC `<n>-attachments`, StatefulSet and headless Service `<n>-postgres`, Deployment and Service `<n>-backend` and `<n>-frontend`, and Ingress/Route `<n>` when `spec.ingress` is set. Everything except the attachments PVC is garbage-collected with the OpenFlake. The attachments PVC and the Postgres data PVC are **retained** on deletion.

## Spec

| Field | Purpose |
|-------|---------|
| `version` (required) | Release tag for both images, e.g. `v1.2.3` |
| `imageRegistry`, `imagePullSecrets` | Image source (default `quay.io/zleblanc`) |
| `backend` / `frontend` | `replicas`, `resources`, `image` override; backend also `env`, `envFrom`, `classHierarchyConfigMaps` |
| `secretKeySecretRef` | Secret key for the backend `SECRET_KEY` (otherwise generated) |
| `database` | `flavor`, `image`, `passwordSecretRef`, `storageSize`, `storageClassName`, `resources` |
| `attachments` | `storageSize`, `storageClassName`, `accessMode`, or `existingClaim` |
| `admin` | `username`, `passwordSecretRef` (otherwise generated) |
| `ingress` | `host`, `className`, `annotations`, `tlsSecretName` |

### Secrets

Three credentials exist: the database password, the backend `SECRET_KEY`, and the admin password. Each can be supplied from your own Secret (`database.passwordSecretRef`, `secretKeySecretRef`, `admin.passwordSecretRef`); any not supplied is generated once into `<n>-credentials` and never rotated.

```yaml
spec:
  version: v1.0.0
  secretKeySecretRef: {name: openflake-secrets, key: secret-key}
  database:
    passwordSecretRef: {name: openflake-secrets, key: db-password}
  admin:
    passwordSecretRef: {name: openflake-secrets, key: admin-password}
```

The database password is only applied when the database is first initialised; changing it later does not change the existing database user. Changing `SECRET_KEY` invalidates issued tokens.

### Field documentation

Every field is described in the CRD schema, so `kubectl explain openflake.spec.backend` (or `oc explain`) works, and the OpenShift console shows the same text in the YAML editor sidebar and form view.

The operator derives `DATABASE_URL`, `SECRET_KEY`, `ADMIN_*`, `BASE_URL`, `CORS_ORIGINS`, `ATTACHMENTS_PATH` and `CMDB_HIERARCHY_EXTRA_DIR`. Any other backend setting (see [configuration.md](configuration.md)) goes in `spec.backend.env`; a name set there overrides the derived value.

`backend.replicas > 1` requires `attachments.accessMode: ReadWriteMany` or an `existingClaim`; otherwise the resource is rejected with `Reconciled=False, reason InvalidSpec`.

Status conditions: `Reconciled`, `DatabaseReady`, `BackendReady`, `FrontendReady`, `Available`; `status.url` and `status.observedVersion` are also set.

## Upgrades

Change `spec.version`. The backend runs database migrations on startup (ADR 0005), so upgrades are a rolling update. Rolling back to an older image after a forward migration is unsupported.

## Limitations

- Postgres is a single replica with no backup or HA. External PostgreSQL support is planned.
- Requires app images that include `OPENFLAKE_BACKEND_HOST` (ADR 0009).

## OpenShift

The operator detects `route.openshift.io/v1` at startup and needs no OpenShift-specific build:

- it creates a Route (edge TLS, HTTP redirect) instead of an Ingress;
- pods run under `restricted-v2` with no fixed UID/GID/fsGroup and all capabilities dropped (the application images run as an arbitrary UID in group 0);
- the database defaults to the sclorg PostgreSQL image, which supports arbitrary UIDs (ADR 0010).

On plain Kubernetes the same pods pin the image UID and an fsGroup, so they also satisfy the `restricted` Pod Security Standard.

Not yet verified on a real OpenShift cluster; see the release checklist.

## Development

```bash
cd operator
make test                              # unit + envtest
GOTOOLCHAIN=go1.26.0 make lint         # match the version in go.mod
make manifests generate                # after changing api/ or RBAC markers
```

CI (`operator-lint`, `operator-test`, `operator-e2e`) runs on every pull request touching `operator/**` or `deploy/**`.

### End-to-end

`make test-e2e` creates a kind cluster, deploys the operator and applies an `OpenFlake` in a `restricted` Pod Security namespace. It waits until `/health/ready` returns ready through the frontend Service, checks the `/api/now/` proxy path, and asserts `Available=True`. It needs `OPENFLAKE_E2E_BACKEND_IMAGE` and `OPENFLAKE_E2E_FRONTEND_IMAGE` (images already loaded into kind); CI builds them from the commit under test.

### Release checklist (OpenShift is verified manually, ADR 0008)

1. CI green on the release PR, including kind e2e.
2. Apply the sample on CRC/MicroShift and on the OCP cluster; confirm `Available=True`, a Route is created, and login works.
3. Upgrade `spec.version` from the previous release and confirm a clean rollout.
4. Note the results in the release PR.
