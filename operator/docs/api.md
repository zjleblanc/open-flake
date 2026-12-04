# OpenFlake API reference

`apiVersion: openflake.io/v1alpha1`, `kind: OpenFlake` (namespaced). The same descriptions are
embedded in the CRD, so `kubectl explain openflake.spec.backend` (or `oc explain`) shows them, and the
OpenShift console displays them in the YAML editor sidebar and form view.

> `v1alpha1`: breaking changes between operator minor versions are possible ([ADR 0003](adr/0003-api-group-and-versioning.md)).

The spec is deliberately thin ([ADR 0004](adr/0004-thin-crd-env-passthrough.md)): only settings the
operator must reason about are typed. Any other backend setting goes through `spec.backend.env`.

## Minimal and fuller examples

```yaml
apiVersion: openflake.io/v1alpha1
kind: OpenFlake
metadata:
  name: openflake
  namespace: openflake
spec:
  version: v1.0.0
```

```yaml
spec:
  version: v1.0.0
  ingress:
    host: openflake.apps.example.com
    className: nginx            # ignored on OpenShift (a Route is created)
    tlsSecretName: openflake-tls
  secretKeySecretRef: {name: openflake-secrets, key: secret-key}
  database:
    passwordSecretRef: {name: openflake-secrets, key: db-password}
    storageSize: 20Gi
  admin:
    passwordSecretRef: {name: openflake-secrets, key: admin-password}
  attachments:
    storageSize: 20Gi
  backend:
    replicas: 1
    env:
      - {name: LOG_LEVEL, value: DEBUG}
```

More in [`config/samples/`](../config/samples).

## spec

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `version` | string, **required** | | OpenFlake release tag (e.g. `v1.2.3`) used for both images unless overridden |
| `imageRegistry` | string | `quay.io/zleblanc` | Registry/namespace holding `openflake-backend` and `openflake-frontend` |
| `imagePullSecrets` | list of `{name}` | | Added to every pod the operator creates |
| `secretKeySecretRef` | `{name, key}` | generated | Secret key for the backend `SECRET_KEY` (token signing). Changing it invalidates issued tokens |
| `backend` | [BackendSpec](#specbackend) | | Backend settings |
| `frontend` | [FrontendSpec](#specfrontend) | | Frontend settings |
| `database` | [DatabaseSpec](#specdatabase) | | Managed PostgreSQL settings |
| `attachments` | [AttachmentsSpec](#specattachments) | | Attachment storage |
| `admin` | [AdminSpec](#specadmin) | | Initial admin account |
| `ingress` | [IngressSpec](#specingress) | none | Expose the frontend. When unset only a ClusterIP Service exists |

Images are resolved as `<imageRegistry>/openflake-backend:<version>` and
`<imageRegistry>/openflake-frontend:<version>` unless `image` is set on the component.

### spec.backend

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `image` | string | computed | Full image reference (digests allowed) |
| `replicas` | int | `1` | Pod count. More than 1 requires shared attachment storage (see [validation](#validation)) |
| `resources` | ResourceRequirements | | Container requests/limits |
| `env` | list of EnvVar | | Passed verbatim; a name set here overrides an operator-derived value |
| `envFrom` | list of EnvFromSource | | Passed verbatim |
| `classHierarchyConfigMaps` | list of string | | ConfigMaps whose `*.json` keys are mounted as extra CMDB hierarchy exports (`CMDB_HIERARCHY_EXTRA_DIR`) |

### spec.frontend

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `image` | string | computed | Full image reference |
| `replicas` | int | `1` | Pod count |
| `resources` | ResourceRequirements | | Container requests/limits |

### spec.database

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `flavor` | `Upstream` \| `SCLorg` | `SCLorg` on OpenShift, `Upstream` elsewhere | Image contract ([ADR 0010](adr/0010-database-flavor.md)). Set it when overriding `image` with the other kind |
| `image` | string | per flavor | `docker.io/library/postgres:16-alpine` (Upstream) or `quay.io/sclorg/postgresql-16-c9s` (SCLorg). A custom image must follow the flavor's env and data-path contract |
| `passwordSecretRef` | `{name, key}` | generated | Database password. Applied only when the database is first initialised; changing it later does not change the existing user |
| `storageSize` | quantity | `5Gi` | Data PVC size |
| `storageClassName` | string | cluster default | StorageClass for the data PVC |
| `resources` | ResourceRequirements | | Container requests/limits |

The database is a single replica with no backup or HA. The flavor is recorded on the StatefulSet when it is created and cannot change afterwards (`InvalidSpec`): the data volume belongs to the image contract that initialised it. `Upstream` is rejected on OpenShift, where the image cannot run as an assigned UID. `storageSize` and `storageClassName` apply only at creation; a later edit sets `DatabaseStorageSynced=False` instead of silently doing nothing.

### spec.attachments

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `existingClaim` | string | | Use this pre-created PVC instead of creating one |
| `storageSize` | quantity | `5Gi` | Size of the operator-created PVC |
| `storageClassName` | string | cluster default | StorageClass of the operator-created PVC |
| `accessMode` | PersistentVolumeAccessMode | `ReadWriteOnce` | Use `ReadWriteMany` with more than one backend replica |

PVC specs are immutable: they are applied at creation and not changed afterwards. A later edit sets `AttachmentsStorageSynced=False`.

### spec.admin

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `username` | string | `admin` | Initial admin username |
| `passwordSecretRef` | `{name, key}` | generated | Admin password |

### spec.ingress

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `host` | string, **required** | | Public hostname |
| `className` | string | | IngressClass (ignored for Routes) |
| `annotations` | map | | Added to the Ingress/Route (e.g. `cert-manager.io/cluster-issuer`) |
| `tlsSecretName` | string | | `kubernetes.io/tls` Secret. On an Ingress it is referenced; on a Route its `tls.crt`, `tls.key` and optional `ca.crt` are copied into the Route (edge termination). The Secret must exist |

On a cluster serving `route.openshift.io/v1` a Route is created instead of an Ingress, always with edge
TLS and an HTTP-to-HTTPS redirect ([ADR 0007](adr/0007-platform-agnostic-openshift.md)).

## status

| Field | Description |
|-------|-------------|
| `url` | Externally reachable address when `spec.ingress` is set (`https` for Routes or when `tlsSecretName` is set); empty, and cleared, when it is not |
| `observedVersion` | `spec.version` last fully rolled out |
| `conditions` | See below |

| Condition | True when |
|-----------|-----------|
| `Reconciled` | All resources were created/updated. `False` with reason `InvalidSpec` (spec rejected), `CredentialsMissing` (see below) or `ReconcileError` |
| `DatabaseReady` | The Postgres StatefulSet has a ready pod |
| `BackendReady` | The latest backend rollout is fully available |
| `FrontendReady` | The latest frontend rollout is fully available |
| `Available` | Database, backend and frontend are all ready (reason `AllReady`). Never true while a component is scaled to `replicas: 0` |
| `DatabaseStorageSynced` | `spec.database` storage matches the StatefulSet's volume claim template |
| `AttachmentsStorageSynced` | The operator-created attachments PVC matches `spec.attachments` (size, class if set, access mode). Absent with `existingClaim` |

```bash
kubectl -n <ns> wait --for=condition=Available openflake/<name> --timeout=10m
```

## Validation

- `spec.backend.replicas > 1` requires `spec.attachments.accessMode: ReadWriteMany` or `spec.attachments.existingClaim`. Otherwise the resource is rejected: `Reconciled=False`, reason `InvalidSpec`, and no workloads are created.
- `spec.database.flavor` cannot change once the database exists, and `Upstream` is rejected on OpenShift (`InvalidSpec`).
- If the data PVC `data-<n>-postgres-0` exists but `<n>-credentials` lacks a generated key, reconciliation stops with `Reconciled=False`, reason `CredentialsMissing`. A new random password would not apply to the existing data directory. Restore the Secret, or delete the PVC to start with an empty database.

## Resources created

For an `OpenFlake` named `<n>`. Everything is owned by the `OpenFlake` and garbage-collected with it,
except where noted.

| Kind | Name | Notes |
|------|------|-------|
| Secret | `<n>-credentials` | Generated once for any credential without a `*SecretRef`; never rotated. **Retained** on delete (no owner reference), like the Postgres volume it unlocks |
| PVC | `<n>-attachments` | **Retained** on delete (no owner reference). Not created with `existingClaim` |
| StatefulSet, headless Service | `<n>-postgres` | Data PVC `data-<n>-postgres-0` is **retained** on delete |
| Deployment, Service | `<n>-backend` | Port 8000; migrations run on startup. An init container waits for the database. Strategy is `Recreate` unless the attachments volume is shared (`ReadWriteMany` or `existingClaim`) |
| Deployment, Service | `<n>-frontend` | Port 8080 (nginx) |
| Ingress or Route | `<n>` | Only with `spec.ingress` |

## Environment derived for the backend

| Variable | Value |
|----------|-------|
| `OPENFLAKE_DB_HOST`, `_PORT`, `_USER`, `_NAME` | The database Service, port, user and name. The backend entrypoint ([`deploy/database-url.sh`](../../deploy/database-url.sh)) builds `DATABASE_URL` from these and a percent-encoded `POSTGRES_PASSWORD`, so any password is safe. Set `DATABASE_URL` in `spec.backend.env` to bypass it |
| `POSTGRES_PASSWORD`, `SECRET_KEY`, `ADMIN_PASSWORD` | From the referenced or generated Secret |
| `ADMIN_USERNAME` | `spec.admin.username` |
| `BASE_URL`, `CORS_ORIGINS` | `status.url`, or `http://<n>-backend:8000` with no ingress |
| `ATTACHMENTS_PATH` | `/data/attachments` |
| `CMDB_HIERARCHY_EXTRA_DIR` | `/etc/openflake/class-hierarchy` |

Any of these can be overridden in `spec.backend.env`. Other settings are documented in
[`docs/configuration.md`](../../docs/configuration.md).

The frontend gets `OPENFLAKE_BACKEND_HOST=<n>-backend.<namespace>.svc.<cluster-domain>`
([ADR 0009](adr/0009-service-naming-and-backend-host.md)); set the operator's `--cluster-domain` flag
if the cluster domain is not `cluster.local`.
