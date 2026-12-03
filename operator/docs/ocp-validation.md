# OCP validation ledger (draft)

Running record of everything created while validating the operator on OpenShift
4.22.22 (`api.ocp.shadowman.dev`, amd64, default StorageClass `thin-csi`), to be
turned into install documentation and an ArgoCD layout. Constraint for this pass:
**nothing outside the `openflake` namespace except the minimum cluster-scoped
objects the operator architecturally requires.**

Status: VALIDATED on OCP 4.22.22 and fully torn down (2026-12-03). Nothing remains on the cluster.

## 1. Created by hand (what an installer / ArgoCD must provide)

### Cluster-scoped (unavoidable: CRDs and cluster RBAC cannot live in a namespace)

| Kind | Name | Why it is needed |
|------|------|------------------|
| Namespace | `openflake` | Holds the operator and the OpenFlake instance |
| CustomResourceDefinition | `openflakes.openflake.io` | The `OpenFlake` API |
| ClusterRole | `openflake-operator-manager-role` | Operator reconciles Deployments, StatefulSets, Services, Secrets, PVCs, Ingresses, Routes across namespaces |
| ClusterRoleBinding | `openflake-operator-manager-rolebinding` | Binds the above to the operator ServiceAccount |
| ClusterRole | `openflake-operator-metrics-auth-role` | TokenReview/SubjectAccessReview for the secured metrics endpoint |
| ClusterRoleBinding | `openflake-operator-metrics-auth-rolebinding` | Binds the above |

Left out on purpose: the optional user-facing ClusterRoles (`openflake-operator-metrics-reader`,
`-openflake-admin-role`, `-openflake-editor-role`, `-openflake-viewer-role`). They are now a
separate opt-in install (`user-roles.yaml`, ADR 0012), so the default `install.yaml` is exactly the
6 cluster-scoped objects above.

### Namespaced (in `openflake`)

| Kind | Name |
|------|------|
| ServiceAccount | `openflake-operator-controller-manager` |
| Role / RoleBinding | `openflake-operator-leader-election-role` / `-rolebinding` |
| Service | `openflake-operator-controller-manager-metrics-service` |
| Deployment | `openflake-operator-controller-manager` |
| ImageStreams (created on first push) | `operator`, `backend`, `frontend` |
| OpenFlake | `openflake` (the user-authored CR) |

Source: `kustomize build config/default` with the namespace set to `openflake` and
the image set to the internal registry reference. For this pass the four optional ClusterRoles were
filtered out by hand; after ADR 0012 the default build no longer contains them, so the release
`install.yaml` differs from what was applied only by namespace and image.

### Not objects, but required steps

- Images for the cluster architecture (amd64) must exist in a registry the cluster
  can pull from. This pass used the OCP internal registry through its exposed
  route (`default-route-openshift-image-registry.apps.ocp.shadowman.dev`),
  pushing into the `openflake` namespace. Normal installs pull from Quay.

## 2. Created by the operator (do NOT put these in ArgoCD)

Everything below was created by the operator from the single `OpenFlake` (ownerReference
`OpenFlake/openflake`, so deleting the CR garbage-collects it), except where noted.

| Kind | Name | Owner ref | Notes |
|------|------|-----------|-------|
| Secret | `openflake-credentials` | yes | Generated once: DB password, SECRET_KEY, admin password. Never rotated |
| StatefulSet | `openflake-postgres` | yes | sclorg image chosen because the platform is OpenShift |
| Service (headless) | `openflake-postgres` | yes | |
| Deployment + Service | `openflake-backend` | yes | |
| Deployment + Service | `openflake-frontend` | yes | |
| Route | `openflake` | yes | Edge TLS, HTTP redirect; created instead of an Ingress |
| PVC | `openflake-attachments` | **no (by design)** | Retained when the CR is deleted, to protect data |
| PVC | `data-openflake-postgres-0` | **no (StatefulSet claim)** | Retained on delete/scale (`persistentVolumeClaimRetentionPolicy: Retain`) |

## 3. Manual vs operator, for ArgoCD

What Git must contain (the manual set from section 1, plus the CR):

1. `Namespace`, `CustomResourceDefinition` (Argo sync wave **-2/-1**: before anything that uses it).
2. Operator RBAC and `Deployment` (wave **0**).
3. The `OpenFlake` resource (wave **1**, after the operator is Available).

What Git must NOT contain: anything in section 2. Argo does not track objects it did not render, so
the children are simply "orphaned/unmanaged" and need no `ignoreDifferences`. Points to handle:

- **Retained PVCs.** Deleting the Argo Application (or the CR) leaves both PVCs and, until the
  namespace is removed, the data. Document this as intended; decide per environment whether to
  delete them in a post-delete hook.
- **CR health.** Argo has no built-in health for `OpenFlake`. Add a custom health check
  (Lua) that reads `status.conditions[type=Available]` so the app only reports Healthy when
  the instance is ready (`Available=True`, reason `AllReady`).
- **Credentials.** The generated Secret is operator-owned and must not be in Git. To make
  credentials declarative, set `secretKeySecretRef`, `database.passwordSecretRef` and
  `admin.passwordSecretRef` and manage those Secrets with your secret tool (ExternalSecrets,
  sealed-secrets, Vault). Then nothing secret is generated or stored in the cluster by the operator.
- **Server-side apply** is recommended for the CRD (it is large).
- **Environment-specific values** that differ per cluster and belong in an overlay: `spec.version`,
  image overrides, `ingress.host`, storage sizes/classes.
- **OpenShift-created defaults** in the namespace are not ours and not in Git: ServiceAccounts
  `builder`/`default`/`deployer` and their dockercfg Secrets, RoleBindings `system:deployers`,
  `system:image-builders`, `system:image-pullers`, ConfigMaps `kube-root-ca.crt` and
  `openshift-service-ca.crt`.
- The ImageStreams (`operator`, `backend`, `frontend`) exist only because this pass used the
  internal registry. A normal install pulls from Quay and has none.

### Gaps this pass exposed

1. **Optional ClusterRoles.** RESOLVED by ADR 0012: split into the opt-in `user-roles.yaml`.
2. **Operator namespace.** The default install uses `openflake-operator-system`; this pass put the
   operator in `openflake` with a kustomize namespace override. Both work; the doc should show how
   to choose (and that the CRD/ClusterRoles are cluster-wide either way).
3. **Backend cold-start restarts** (1-2) because the headless database Service has no DNS record
   until the database pod is ready. Harmless; a wait-for-database init step would remove it.

## 4. Validation results (OCP 4.22.22, amd64, `thin-csi`)

- Operator Running; log `Platform detection {"openshiftRoute": true}`.
- `OpenFlake` reached `Available=True` (Reconciled, DatabaseReady, BackendReady, FrontendReady).
- All three pods under SCC `restricted-v2`, OpenShift-assigned UID 1000950000 (gid 0), no fixed
  UID/GID/fsGroup in the pod spec, capabilities dropped `ALL`.
- Database image resolved to `quay.io/sclorg/postgresql-16-c9s` automatically.
- Through `https://openflake.apps.ocp.shadowman.dev`: `/health/ready` returns ready;
  `/api/now/...` 401 unauthenticated, 200 with the generated admin credential, 401 with a wrong one;
  HTTP redirects to HTTPS (302).
- Same results as the earlier CRC/MicroShift 4.22.13 (arm64) pass.

## 5. Teardown (executed, verified clean)

Order matters: delete the instance, then the operator and cluster-scoped objects, then verify.

```bash
KC="--kubeconfig $HOME/.kube/ocp-test"
oc $KC delete openflake openflake -n openflake   # the operator removes its children
oc $KC delete -f install-minimal.yaml            # Namespace, CRD, RBAC, operator (11 objects)
```

Observed behaviour worth documenting:

- Deleting the `OpenFlake` removed the Deployments, StatefulSet, Services, Route and the credentials
  Secret, and **retained both PVCs** (`openflake-attachments`, `data-openflake-postgres-0`), as designed.
- Deleting the namespace removed the PVCs; the `thin-csi` StorageClass has reclaimPolicy `Delete`, so
  the PVs were removed too. On a StorageClass with `Retain`, the PVs would need deleting by hand.
- In a namespace you want to keep, delete the PVCs explicitly to remove the data.

Verification after teardown (all empty / NotFound):

```bash
oc $KC get namespace openflake                                  # NotFound
oc $KC get crd openflakes.openflake.io                          # NotFound
oc $KC get clusterrole,clusterrolebinding -o name | grep -i openflake   # no output
oc $KC get pv -o jsonpath='{..claimRef.namespace}' | grep -w openflake  # no output
oc $KC get imagestream,route -A -o name | grep -i openflake     # no output
```
