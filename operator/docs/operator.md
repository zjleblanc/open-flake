# OpenFlake Operator guide

The operator (in [`operator/`](..)) deploys OpenFlake on Kubernetes or OpenShift from a single `OpenFlake` resource: a managed PostgreSQL, the backend, the frontend, storage, credentials and, optionally, an Ingress or OpenShift Route.

- Field-by-field reference: [api.md](api.md)
- Design decisions: [adr/](adr/README.md)
- Quick start: the [README](../../README.md#quick-start-kubernetes--openshift-operator)

> Status: `openflake.io/v1alpha1`. Breaking changes between operator minor versions are possible.

## Requirements

- Kubernetes or OpenShift with a default StorageClass (or set `storageClassName`).
- Application images that include `OPENFLAKE_BACKEND_HOST` and the non-root image changes. Use an application release that contains them, or override `spec.backend.image` / `spec.frontend.image`.
- For more than one backend replica, ReadWriteMany storage (or an existing shared claim).

## Install

### From a release

```bash
kubectl apply -f https://github.com/zjleblanc/open-flake/releases/download/operator-vX.Y.Z/install.yaml
kubectl -n openflake-operator-system rollout status deploy/openflake-operator-controller-manager
```

`install.yaml` contains only what the operator needs. Cluster-scoped objects (these cannot live in a namespace): the Namespace, the CRD, and two ClusterRoles with their two ClusterRoleBindings (manager and metrics-auth). Pass `--cluster-domain=<domain>` to the manager if the cluster DNS domain is not `cluster.local`.

### From source

```bash
cd operator
make install                      # CRD
make deploy IMG=<operator-image>  # operator in openflake-operator-system
```

Both `make` targets use your current kubectl context. To build a manifest with the image pinned: `make build-installer IMG=<operator-image>` writes `dist/install.yaml`.

### Running the operator in another namespace

The default namespace is `openflake-operator-system`. To use a different one, build with a kustomize namespace override. The CRD and ClusterRoles are cluster-wide either way.

```bash
cd operator
cp -R config /tmp/openflake-config
(cd /tmp/openflake-config/manager && kustomize edit set image controller=<operator-image>)
(cd /tmp/openflake-config/default && kustomize edit set namespace <namespace>)
kustomize build /tmp/openflake-config/default | kubectl apply -f -
```

### Who can create an OpenFlake (optional `user-roles.yaml`)

Out of the box only cluster-admins can create an `OpenFlake`. The release also publishes `user-roles.yaml` (`make build-user-roles`), which adds four ClusterRoles you can bind to users or groups: `openflake-operator-openflake-viewer-role`, `-editor-role`, `-admin-role` and `openflake-operator-metrics-reader`. They are not bound to anyone and do **not** aggregate into the built-in `admin`/`edit`/`view` roles ([ADR 0012](adr/0012-optional-user-roles.md)).

Creating an `OpenFlake` is a privileged operation: the operator can create a Route with any hostname on its behalf, so grant these roles deliberately.

```bash
kubectl apply -f https://github.com/zjleblanc/open-flake/releases/download/operator-vX.Y.Z/user-roles.yaml
kubectl create rolebinding alice-openflake -n my-ns \
  --clusterrole=openflake-operator-openflake-editor-role --user=alice
```

## Secrets

Three credentials exist: the database password, the backend `SECRET_KEY`, and the admin password. Each can come from your own Secret (`database.passwordSecretRef`, `secretKeySecretRef`, `admin.passwordSecretRef`); any not supplied is generated once into `<name>-credentials` and never rotated. The generated Secret is retained when the `OpenFlake` is deleted, like the database volume it unlocks; if that volume exists and the Secret is gone, the operator stops with `CredentialsMissing` rather than generate a password the database would not accept. The database password is only applied when the database is first initialised, and changing `SECRET_KEY` invalidates issued tokens. See [api.md](api.md).

Read the generated admin password:

```bash
kubectl -n <ns> get secret <name>-credentials -o jsonpath='{.data.admin-password}' | base64 -d; echo
```

## Upgrades

Change `spec.version`. The backend runs database migrations on startup ([ADR 0005](adr/0005-app-owns-migrations.md)), so an upgrade replaces the backend pod. With the default `ReadWriteOnce` attachments volume the Deployment uses `Recreate` (a surged second pod could not mount the volume), so the backend is briefly unavailable; with `ReadWriteMany` or an `existingClaim` it is a rolling update. Rolling back to an older image after a forward migration is unsupported.

## Uninstall

Remove instances first, then the operator, so the operator cleans up its own children.

```bash
kubectl -n <ns> delete openflake <name>
kubectl delete -f install.yaml        # operator, RBAC, CRD (and the operator namespace)
```

Deleting an `OpenFlake` removes everything it created **except two PVCs and the credentials Secret**, which are retained to protect data: `<name>-attachments`, `data-<name>-postgres-0` and `<name>-credentials` (the Secret holds the password the database volume was initialised with). Delete them explicitly to remove the data (or delete the namespace); delete the PVC and Secret together, or neither. Whether the underlying PersistentVolumes go too depends on the StorageClass reclaim policy: `Delete` removes them, `Retain` leaves them for you to delete.

## OpenShift

The operator detects `route.openshift.io/v1` at startup and needs no OpenShift-specific build or install steps:

- it creates a Route (edge TLS, HTTP redirect) instead of an Ingress; `status.url` is the Route URL;
- pods run under `restricted-v2` with no fixed UID/GID/fsGroup and all capabilities dropped; the application images run as an arbitrary UID in group 0 ([ADR 0007](adr/0007-platform-agnostic-openshift.md));
- the database defaults to the sclorg PostgreSQL image, which supports arbitrary UIDs ([ADR 0010](adr/0010-database-flavor.md)).

On plain Kubernetes the same pods pin the image UID and an fsGroup, so they also satisfy the `restricted` Pod Security Standard.

Validated on OpenShift 4.22 (amd64) and on MicroShift 4.22 (CRC, arm64): `Available=True`, all pods under `restricted-v2` with an assigned UID, the Route serving `/health/ready` and the ServiceNow-compatible API, login with the generated admin credential.

## Managing with GitOps (Argo CD)

The split between what you declare and what the operator creates:

- **Put in Git:** the Namespace, the CRD, the operator RBAC and Deployment (`install.yaml`, pinned to a release tag), and the `OpenFlake` resource. Apply them in that order (for Argo CD: sync waves for the CRD and namespace first, the operator next, the `OpenFlake` last).
- **Do not put in Git:** anything listed under "Resources created" in [api.md](api.md). Those are owned by the `OpenFlake`, so Argo CD does not track them.
- **Credentials:** the generated Secret is created by the operator and retained on delete. To keep credentials declarative, set the three `*SecretRef` fields and manage those Secrets with your secret tooling (ExternalSecrets, sealed-secrets, Vault).
- **Health:** Argo CD has no built-in health for `OpenFlake`. Add a custom health check that reads `status.conditions` for `Available=True`.
- **CRD size:** use server-side apply for the CRD.
- **Deleting the application** leaves the two retained PVCs and the credentials Secret (see Uninstall).
- **Cluster scope:** the CRD and ClusterRoles are cluster-scoped, so the Argo CD instance needs permission to manage cluster resources. A namespace-scoped instance (the OpenShift GitOps default) cannot create them.
- **Per-cluster values** (`version`, image overrides, `ingress.host`, storage sizes and classes) belong in the environment overlay.

## Security: trust boundary

The manager's ClusterRole grants `get`, `create`, `update` and `patch` on Secrets cluster-wide, but not `list` or `watch`: the operator reads Secrets live, by name (its own `<name>-credentials`, and the `tlsSecretName` Secret for a Route), and has no Secret informer. It cannot enumerate Secrets, but anyone who can run the operator can still read a Secret whose name they know. Treat the operator's namespace and ServiceAccount as highly privileged.

Because nothing watches Secrets, deleting `<name>-credentials` is noticed on the next reconcile (any change to the `OpenFlake` or an object it owns), not immediately. The credentials are never regenerated over an existing database volume either way.

## Limitations

- PostgreSQL is a single replica with no backup or HA. External PostgreSQL support is planned.
- A `tlsSecretName` Secret for a Route is copied at reconcile time and is not watched: after rotating the certificate, touch the `OpenFlake` (for example change an annotation) to re-sync the Route.
- Operator-created PVC specs (database and attachments) are write-once. Editing their size, class or access mode is reported through `DatabaseStorageSynced` / `AttachmentsStorageSynced` and not applied.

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

### Releasing

Push a tag `operator-vX.Y.Z` (stable) or `operator-vX.Y.Z-rc.N` (pre-release). The `operator-release` workflow tests the operator, publishes a multi-arch image to `quay.io/zleblanc/openflake-operator`, and creates a GitHub Release with `install.yaml` (image pinned to the tag) and `user-roles.yaml`. `latest` moves only for stable tags ([ADR 0011](adr/0011-operator-distribution.md)).

Release checklist (OpenShift is verified manually, [ADR 0008](adr/0008-testing-strategy.md)):

1. CI green on the release PR, including kind e2e.
2. Apply the sample on CRC/MicroShift and on the OCP cluster; confirm `Available=True`, a Route is created, and login works.
3. Upgrade `spec.version` from the previous release and confirm a clean rollout.
4. Note the results in the release PR.
