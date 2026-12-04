# <img src="frontend/src/assets/images/open_flake_sm.png" alt="OpenFlake" width="28" height="28" align="center"> OpenFlake

OpenFlake is an open-source, lightweight ITSM platform with a ServiceNow-compatible REST API. It is designed to work with Ansible playbooks using the [servicenow.itsm](https://github.com/ansible-collections/servicenow.itsm) collection.

![OpenFlake web UI](.attachments/web_preview.png)

## Architecture

OpenFlake uses a standard **3-tier architecture** deployed as three containers:

| Tier | Container | Description |
|------|-----------|-------------|
| Presentation | `openflake-frontend` | nginx + React admin UI |
| Application | `openflake-backend` | FastAPI ServiceNow-compatible APIs |
| Data | `openflake-postgres` | PostgreSQL 16 |

## Quick Start (Podman)

```bash
podman compose -f deploy/podman-compose.yaml up -d --build
```

- **UI:** http://localhost:8080
- **API (direct):** http://localhost:8000
- **Default login:** `admin` / `admin`

For production installs from pre-built Quay images with HTTPS, see [docs/installation.md](docs/installation.md).

## Quick Start (Kubernetes / OpenShift operator)

The [operator](operator/docs/operator.md) deploys all three tiers from one `OpenFlake` resource. The same steps work on Kubernetes and OpenShift (`kubectl` or `oc`); on OpenShift a Route is created automatically and no extra SCC is needed.

```bash
# 1. Install the operator (CRD, RBAC, controller). Replace X.Y.Z with an operator release.
kubectl apply -f https://github.com/zjleblanc/open-flake/releases/download/operator-vX.Y.Z/install.yaml
kubectl -n openflake-operator-system rollout status deploy/openflake-operator-controller-manager

# 2. Create an instance. `version` is an OpenFlake application release tag.
kubectl create namespace openflake
kubectl apply -f - <<'EOF'
apiVersion: openflake.io/v1alpha1
kind: OpenFlake
metadata:
  name: openflake
  namespace: openflake
spec:
  version: vX.Y.Z
  ingress:
    host: openflake.apps.example.com   # Kubernetes: also set className / tlsSecretName if needed
EOF

# 3. Wait for it, then read the URL and the generated admin password.
kubectl -n openflake wait --for=condition=Available openflake/openflake --timeout=10m
kubectl -n openflake get openflake openflake
kubectl -n openflake get secret openflake-credentials -o jsonpath='{.data.admin-password}' | base64 -d; echo
```

Log in at the URL shown with user `admin`. To remove it: `kubectl -n openflake delete openflake openflake`; the two PVCs (database and attachments) are kept until you delete them. Prerequisites, uninstall, upgrades, secrets, OpenShift notes and GitOps guidance are in the [operator guide](operator/docs/operator.md); every field is in the [API reference](operator/docs/api.md).

> No operator release is published yet. Until the first `operator-v*` tag, build and deploy from source (see the guide), and use an application release that includes the non-root image changes.

## Documentation

### Application

[Full documentation](docs/README.md)

| Guide | Description |
|-------|-------------|
| [Installation](docs/installation.md) | Install from Quay, upgrades, publishing images, RHEL sizing |
| [SSL / HTTPS](docs/ssl-https.md) | TLS for Podman, Kubernetes, local dev, and Ansible |
| [Ansible integration](docs/ansible-integration.md) | servicenow.itsm collection setup and examples |
| [API compatibility](docs/api-compatibility.md) | Supported APIs, tables, and Phase 1 limitations |
| [RBAC](docs/rbac.md) | Record ownership, grants, and platform roles |
| [Development](docs/development.md) | Local setup, pre-commit guardrails, lab seed, and tests |
| [Contributing](CONTRIBUTING.md) | Collaboration, issues, pre-commit, tests, docs, and ADRs |
| [Configuration](docs/configuration.md) | Environment variables |
| [Release tagging](docs/release-tagging.md) | Git and Quay image tag strategy |

### Operator

[Operator guide](operator/docs/operator.md)

| Guide | Description |
|-------|-------------|
| [Operator guide](operator/docs/operator.md) | Install, secrets, upgrades, uninstall, OpenShift, GitOps, releasing |
| [API reference](operator/docs/api.md) | `OpenFlake` spec and status fields, defaults, and resources created |
| [Design decisions](operator/docs/adr/README.md) | Architecture decision records |

### Utilities

[Full reference](scripts/README.md)

| Script | Description |
|--------|-------------|
| [podman-install.sh](scripts/docs/podman-install.md) | Install from Quay registry images |
| [podman-upgrade.sh](scripts/docs/podman-upgrade.md) | Pull updates, redeploy, and run DB migrations |
| [podman-update-scripts.sh](scripts/docs/podman-update-scripts.md) | Refresh install helper scripts from GitHub |
| [publish-images.sh](scripts/docs/publish-images.md) | Build and push multi-arch images to Quay |
| [generate-dev-certs.sh](scripts/docs/generate-dev-certs.md) | Generate self-signed TLS certs for local HTTPS |
| [ensure-postgres.sh](scripts/docs/ensure-postgres.md) | Start PostgreSQL in Podman for local dev |
| [start-backend.sh](scripts/docs/start-backend.md) | Run the FastAPI backend with hot reload |
| [stop-backend.sh](scripts/docs/stop-backend.md) | Stop the local uvicorn dev server |
| [start-frontend.sh](scripts/docs/start-frontend.md) | Run the Vite frontend dev server |
| [stop-frontend.sh](scripts/docs/stop-frontend.md) | Stop the local Vite dev server |

## License

Apache License 2.0
