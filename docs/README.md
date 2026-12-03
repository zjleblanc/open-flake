# Documentation

[Go to single-page view](#on-this-page)

| Guide | Description |
|-------|-------------|
| [Installation](installation.md) | Install from Quay, upgrades, publishing images, RHEL sizing |
| [SSL / HTTPS](ssl-https.md) | TLS for Podman, Kubernetes, local dev, and Ansible |
| [Ansible integration](ansible-integration.md) | servicenow.itsm collection setup and examples |
| [API compatibility](api-compatibility.md) | Supported APIs, tables, and Phase 1 limitations |
| [CMDB class hierarchy](cmdb-class-hierarchy.md) | CI class inheritance, shipped base catalog, table extension, unregistered classes |
| [RBAC](rbac.md) | Record ownership, grants, and platform roles |
| [Development](development.md) | Local setup, pre-commit guardrails, lab seed, and tests |
| [Contributing](../CONTRIBUTING.md) | Collaboration, issues, pre-commit, tests, docs, and ADRs |
| [Configuration](configuration.md) | Environment variables |
| [Release tagging](release-tagging.md) | Git and Quay image tag strategy |

**Example playbooks:** [`ansible-examples/`](ansible-examples/) · **Architecture decisions:** [`adr/`](adr/)

## On this page

- [Installation](#installation)
- [SSL / HTTPS](#ssl-https)
- [Ansible Integration](#ansible-integration)
- [API Compatibility (Phase 1)](#api-compatibility-phase-1)
- [CMDB class hierarchy](#cmdb-class-hierarchy)
- [Role-Based Access Control (RBAC)](#role-based-access-control-rbac)
- [Development](#development)
- [Contributing](#contributing)
- [Configuration](#configuration)
- [Release and image tagging strategy](#release-and-image-tagging-strategy)

## Installation

Pre-built images are published to [Quay.io](https://quay.io) (`quay.io/zleblanc/openflake-backend`, `quay.io/zleblanc/openflake-frontend`). Postgres still pulls from `docker.io/library/postgres:16-alpine`.

For a local build from source instead of Quay, see [Quick Start](../README.md#quick-start-podman) in the main README.

### Quick install (HTTPS + your certificates)

Place your TLS certificate and key on the host (defaults shown; filenames are configurable):

- Directory: e.g. `/etc/ssl/openflake`
- Certificate: `fullchain.pem` (override with `OPENFLAKE_SSL_CERT`)
- Private key: `privkey.pem` (override with `OPENFLAKE_SSL_KEY`)

Then run:

```bash
curl -fsSL https://raw.githubusercontent.com/zjleblanc/open-flake/main/scripts/podman-install.sh | \
  OPENFLAKE_DOMAIN=itsm.example.com \
  OPENFLAKE_SSL_DIR=/etc/ssl/openflake \
  bash
```

Or copy [deploy/openflake.env.example](../deploy/openflake.env.example) to `openflake.env` next to the install script and run without inline env vars.

The install script writes config to `~/.local/share/openflake/`, pulls images from Quay, and starts the stack with HTTPS on host port **8443** (rootless-safe; maps to nginx 443 in the container). Put a reverse proxy on 443 if you need the standard HTTPS port.

Pin a release tag:

```bash
OPENFLAKE_IMAGE_TAG=v0.1.0 OPENFLAKE_SSL_DIR=/etc/ssl/openflake bash -c "$(curl -fsSL .../podman-install.sh)"
```

HTTP-only (no certificates):

```bash
curl -fsSL https://raw.githubusercontent.com/zjleblanc/open-flake/main/scripts/podman-install.sh | bash -s -- --http-only
```

Full script reference: [scripts/docs/podman-install.md](../scripts/docs/podman-install.md).

### Advanced install (compose only)

```bash
mkdir openflake && cd openflake
curl -fsSLO https://raw.githubusercontent.com/zjleblanc/open-flake/main/deploy/{podman-compose.registry.yaml,podman-compose.ssl.yaml,.env.example}
cp .env.example .env
## Edit .env: OPENFLAKE_DOMAIN, OPENFLAKE_HTTPS_PORT, OPENFLAKE_SSL_DIR, OPENFLAKE_SSL_*_MOUNT, OPENFLAKE_SSL_CERT, OPENFLAKE_SSL_KEY, SECRET_KEY, POSTGRES_PASSWORD, ADMIN_PASSWORD
podman compose -f podman-compose.registry.yaml -f podman-compose.ssl.yaml --env-file .env up -d
```

### Upgrade

Pull a new release, redeploy containers, and apply database migrations (migrations run automatically when the backend starts):

```bash
curl -fsSL https://raw.githubusercontent.com/zjleblanc/open-flake/main/scripts/podman-upgrade.sh | \
  OPENFLAKE_IMAGE_TAG=v0.2.0 \
  bash
```

Or from an existing install:

```bash
OPENFLAKE_IMAGE_TAG=v0.2.0 ~/.local/share/openflake/podman-upgrade.sh
```

Optional PostgreSQL backup before upgrading:

```bash
OPENFLAKE_IMAGE_TAG=v0.2.0 OPENFLAKE_BACKUP=1 ~/.local/share/openflake/podman-upgrade.sh
```

Full script reference: [scripts/docs/podman-upgrade.md](../scripts/docs/podman-upgrade.md).

**Migrations:** Schema changes apply on backend startup (`create_all` plus incremental column additions). Data persists in the `openflake-pg-data` Podman volume across upgrades. No manual SQL step is required.

**Rollback:** Set `OPENFLAKE_IMAGE_TAG` in `~/.local/share/openflake/.env` to the previous version and re-run the upgrade script. Restore from a backup dump if needed.

### Update install scripts

Refresh helper scripts in the install directory without changing `.env` secrets or container images:

```bash
~/.local/share/openflake/podman-update-scripts.sh
```

Pin a git ref (defaults to `main`):

```bash
./scripts/podman-update-scripts.sh --branch main --deploy
```

For Quadlet installs, pass `--deploy` to regenerate systemd units after updating `openflake-quadlets.sh`. Full reference: [scripts/docs/podman-update-scripts.md](../scripts/docs/podman-update-scripts.md).

### Publishing images (maintainers)

Tagging strategy for stable, pre-release, and dev images: [release-tagging.md](#release-and-image-tagging-strategy).

Create public Quay repositories `openflake-backend` and `openflake-frontend`, then add GitHub Actions secrets `QUAY_USERNAME` and `QUAY_TOKEN` (robot account). Tag a release to publish:

```bash
git tag v0.1.0 && git push origin v0.1.0
```

Local build and push (multi-arch `linux/amd64` + `linux/arm64` by default):

```bash
QUAY_USERNAME=... QUAY_TOKEN=... ./scripts/publish-images.sh --push --tag v0.1.0
```

Host-native build only:

```bash
./scripts/publish-images.sh --single-arch
```

Full script reference: [scripts/docs/publish-images.md](../scripts/docs/publish-images.md).

Change default passwords and `SECRET_KEY` before production. Registry install does not publish PostgreSQL on the host (containers reach it on the internal network only).

### RHEL VM sizing

OpenFlake runs all three containers on a single host. These specs assume RHEL 9 with Podman.

| Profile | vCPU | RAM | Disk | Good for |
|---------|------|-----|------|----------|
| Lab / PoC | 2 | 4 GB | 40 GB | Dev, demos, &lt;10 users, light Ansible |
| Small production | 4 | 8 GB | 100 GB | Small IT team, steady UI and API use |
| Busier production | 4–8 | 16 GB | 200 GB+ | More users, larger CMDB, many attachments |

**4 vCPU / 8 GB RAM / 100 GB disk** is the recommended starting point for production.

Disk should cover PostgreSQL data, the attachments volume, OS/images, and `pg_dump` backups. Do not size disk for container images alone.

**RHEL setup:**

```bash
sudo dnf install -y podman podman-compose
sudo systemctl enable --now podman.socket
```

Install OpenFlake as the user that will run Podman (rootless is recommended). On Linux, the install script generates Podman Quadlets by default so each container starts on boot via systemd. For rootless Podman, the install user must have [lingering enabled](https://access.redhat.com/documentation/en-us/red_hat_enterprise_linux/9/html/containers_and_systemd_working-together/assembly_porting-containers-to-systemd_using-systemd-to-manage-containers) so user services run without an interactive login:

```bash
sudo loginctl enable-linger openflake
systemctl --user status openflake-backend.service
```

Use `--no-systemd` to install with Podman Compose instead, or manage a Quadlet install with `~/.local/share/openflake/openflake-quadlets.sh`.

**Firewall** (rootless Podman uses host port 8443 for HTTPS):

```bash
sudo firewall-cmd --permanent --add-port=8443/tcp
## Optional: direct API for Ansible on a trusted network
sudo firewall-cmd --permanent --add-port=8000/tcp
sudo firewall-cmd --reload
```

| Port | Exposure | Purpose |
|------|----------|---------|
| 8443 | Public or load balancer | UI and API via nginx (HTTPS) |
| 8080 | Internal | HTTP redirect to HTTPS |
| 8000 | Internal / Ansible subnet | Direct API (optional) |

**SELinux and TLS permissions** (RHEL/Fedora host bind mounts): Compose mounts do not apply `:z` or `:Z` relabeling. Label TLS paths with `sudo chcon -R -t container_file_t /etc/ssl/openflake`. Rootless Podman also requires certificate files to be readable by the user running Podman — keys copied from Let's Encrypt as `root:root` mode `600` must be opened up, for example `sudo chmod 644 /etc/ssl/openflake/fullchain.pem /etc/ssl/openflake/privkey.pem`. If HTTPS on port 8443 resets the connection, check `podman logs openflake-frontend` for missing or unreadable certificate files.

Scale beyond a single VM when CPU stays above ~70% under normal load, Postgres memory pressure grows with CMDB size, or attachment storage nears disk capacity.

### See also

- [SSL / HTTPS](#ssl-https) — TLS setup for Podman, Kubernetes, and Ansible
- [Configuration](#configuration) — environment variables
- [scripts/README.md](../scripts/README.md) — utility scripts index

---

## SSL / HTTPS

OpenFlake terminates TLS at nginx (Podman) or the Kubernetes Ingress. When the SSL compose override is used, the same certificate directory is mounted into the backend and nginx; the backend serves HTTPS on port 8000 and nginx proxies to it over TLS internally.

### Podman with self-signed certificates

Generate local development certificates:

```bash
./scripts/generate-dev-certs.sh
```

Full script reference: [scripts/docs/generate-dev-certs.md](../scripts/docs/generate-dev-certs.md).

Start with the SSL compose override (nginx listens on 443 in the container; publish **8443** on the host for rootless Podman):

```bash
OPENFLAKE_HTTPS_PORT=8443 \
OPENFLAKE_SSL_DIR=deploy/certs \
OPENFLAKE_SSL_BACKEND_MOUNT=deploy/certs:/etc/openflake/certs:ro \
OPENFLAKE_SSL_FRONTEND_MOUNT=deploy/certs:/etc/nginx/certs:ro \
podman compose -f deploy/podman-compose.yaml -f deploy/podman-compose.ssl.yaml up -d --build
```

Custom certificate filenames:

```bash
OPENFLAKE_SSL_DIR=/etc/ssl/openflake \
OPENFLAKE_SSL_CERT=cert.pem \
OPENFLAKE_SSL_KEY=key.pem \
podman compose -f deploy/podman-compose.registry.yaml -f deploy/podman-compose.ssl.yaml --env-file .env up -d
```

- **UI:** https://localhost:8443 (accept the browser warning for self-signed certs)
- **HTTP redirect:** http://localhost:8080 redirects to HTTPS when certificates are mounted
- **API (direct):** https://localhost:8000 when certificates are mounted (http://localhost:8000 without the SSL override)

Set a custom domain in the certificate SAN:

```bash
OPENFLAKE_DOMAIN=openflake.example.com ./scripts/generate-dev-certs.sh
```

### Production certificates (Podman)

Mount your own certificate and key into a host directory (defaults: `fullchain.pem` and `privkey.pem` in that directory). Set `OPENFLAKE_SSL_DIR` and the matching `OPENFLAKE_SSL_BACKEND_MOUNT` / `OPENFLAKE_SSL_FRONTEND_MOUNT` in `.env` (install script writes these automatically), and optionally `OPENFLAKE_SSL_CERT` / `OPENFLAKE_SSL_KEY`, then use the SSL compose override as above. Set `OPENFLAKE_BASE_URL` and `OPENFLAKE_CORS_ORIGINS` in `deploy/.env.example` (or pass them via `--env-file`) to match your public hostname.

For registry installs with your own certificates, see [Installation](#quick-install-https--your-certificates).

### Local development HTTPS

Run the Vite dev server with a self-signed certificate:

```bash
cd frontend
npm run dev:https
```

Add `https://localhost:5173` to `CORS_ORIGINS` in `backend/.env`:

```bash
CORS_ORIGINS=http://localhost:8080,http://localhost:5173,https://localhost:5173
```

### Kubernetes

Apply the frontend Service and Ingress manifests in `deploy/k8s/`. TLS terminates at the Ingress:

```bash
kubectl apply -f deploy/k8s/frontend-service.yaml
kubectl apply -f deploy/k8s/ingress.yaml
```

Create a TLS secret from your certificates:

```bash
kubectl create secret tls openflake-tls \
  --cert=fullchain.pem --key=privkey.pem
```

For automatic certificates, install [cert-manager](https://cert-manager.io/) and uncomment the `cert-manager.io/cluster-issuer` annotation in `deploy/k8s/ingress.yaml`. See `deploy/k8s/tls-secret.example.yaml` for a manual secret template.

Set `BASE_URL` and `CORS_ORIGINS` in the `openflake-secrets` Secret to your public HTTPS hostname.

### Ansible with HTTPS

Use the UI hostname through nginx, or the direct API on port 8000 (HTTPS when the SSL compose override mounts certificates):

```yaml
- servicenow.itsm.incident:
    instance:
      host: https://localhost:8000
      username: admin
      password: admin
    # ...
```

Or route API calls through nginx on host port 8443:

```yaml
- servicenow.itsm.incident:
    instance:
      host: https://localhost:8443
      username: admin
      password: admin
    # ...
```

For self-signed certificates in development only:

```yaml
instance:
  host: https://localhost:8443
  validate_certs: false
```

More Ansible examples: [ansible-integration.md](#ansible-integration).

### See also

- [Installation](#installation) — Quay install with HTTPS
- [Configuration](#configuration) — `BASE_URL`, `CORS_ORIGINS`, and related settings

---

## Ansible Integration

OpenFlake is designed to work with Ansible playbooks using the [servicenow.itsm](https://github.com/ansible-collections/servicenow.itsm) collection.

Point the collection at OpenFlake:

```yaml
- servicenow.itsm.incident:
    instance:
      host: http://localhost:8000
      username: admin
      password: admin
    state: new
    short_description: "Network outage"
    impact: high
    urgency: high
```

Environment variables:

```bash
export SN_HOST=http://localhost:8000
export SN_USERNAME=admin
export SN_PASSWORD=admin
```

### HTTPS

When TLS is enabled, use `https://` for the instance host. See [SSL / HTTPS — Ansible with HTTPS](#ansible-with-https) for port and certificate options.

### Ownership and RBAC

API key and OAuth requests inherit the permissions of the associated user. To set record ownership from a playbook:

```yaml
- servicenow.itsm.incident:
    instance:
      host: "{{ openflake_host }}"
      username: "{{ openflake_user }}"
      password: "{{ openflake_pass }}"
    state: new
    short_description: "Automated incident"
    other:
      owner: "{{ caller_sys_id }}"
      owner_group: "{{ team_group_sys_id }}"
```

Full permission model: [RBAC](#role-based-access-control-rbac).

### Example playbooks

Ready-to-run examples live in [`ansible-examples/`](ansible-examples/):

- `incident.yml` — create an incident
- `configuration_item.yml` — CMDB CI operations
- `attachment_upload.yml` — file attachment upload
- `sys_user_lookup.yml` — user lookup

### See also

- [API compatibility](#api-compatibility-phase-1) — supported endpoints and tables
- [RBAC](#role-based-access-control-rbac) — record ownership and platform roles

---

## API Compatibility (Phase 1)

| API | Path | Status |
|-----|------|--------|
| Table API | `/api/now/table/{table}` | Supported |
| Attachment API | `/api/now/attachment` | Supported |
| CMDB Instance API | `/api/now/cmdb/instance/{class}` | Supported |
| Service Catalog API | `/api/sn_sc/servicecatalog` | Minimal stubs |
| OAuth | `/oauth_token.do` | Supported |
| Basic Auth | `Authorization: Basic` | Supported |
| API Key | `x-sn-apikey` header | Supported |

### Supported Tables

`incident`, `problem`, `problem_task`, `change_request`, `change_task`, `cmdb_ci`, `sys_user`, `sys_user_group`, `sys_user_grmember`, `sc_request`, `sc_task`, `cmdb_rel_type`, `cmdb_rel_ci`, `std_change_producer_version`, `sys_attachment`, `record_access_grant`, `sys_comment`, `sys_role`, `sys_group_role`

Subclass table URLs such as `cmdb_ci_server` or `cmdb_ci_linux_server` resolve to the physical `cmdb_ci` table with class-aware filtering. See [CMDB class hierarchy](#cmdb-class-hierarchy).

### CMDB schema API

| Endpoint | Description |
|----------|-------------|
| `GET /api/now/schema/cmdb/classes` | Class tree |
| `GET /api/now/schema/cmdb/{class}` | Merged field definitions for a registered class |

### Query Limitations

Phase 1 supports `sysparm_query` with field equality, `LIKE`, and `^` (AND). Complex operators and dot-walking are deferred to Phase 2.

### Audit fields

`sys_created_by` and `sys_updated_by` store the creator/updater **username** (for example `admin`), matching ServiceNow. Filter with encoded queries such as `sysparm_query=sys_created_by=admin`.

### Deferred (Phase 2)

- Problem scoped state API (`/api/x_rhtpp_ansible/problem/...`)
- TinyURL API
- mTLS authentication

### See also

- [CMDB class hierarchy](#cmdb-class-hierarchy) — class inheritance, field validation, unregistered classes
- [Ansible integration](#ansible-integration) — collection setup and examples
- [RBAC](#role-based-access-control-rbac) — permissions for Table API and UI API

---

## CMDB class hierarchy

OpenFlake models configuration items (CIs) with a **class hierarchy**: each CI belongs to a leaf class (for example `cmdb_ci_linux_server`) and inherits field definitions from its ancestor classes. Every table and class in OpenFlake — plain physical tables and CMDB subclasses alike — shares one metadata layer, mirroring ServiceNow's `sys_db_object` / `sys_dictionary` design.

### Concepts

| Concept | Description |
|---------|-------------|
| **Class** | A named type in the hierarchy (stored in `sys_db_object`, alongside every physical table). |
| **Field definition** | A field declared on a specific class (stored in `sys_dictionary`). |
| **Record** | A CI row in `cmdb_ci` with `sys_class_name` set to its leaf class — every CMDB class uses single-table inheritance on `cmdb_ci`. |
| **Promoted column** | Common fields stored as typed SQL columns (`host_name`, `fqdn`, `os`, …). |
| **Attributes** | Extension fields stored in JSONB, validated when the class is registered. |
| **Class path** | `sys_class_path` — full ancestry path computed on write (e.g. `/cmdb/cmdb_ci/cmdb_ci_server/cmdb_ci_linux_server`). |
| **Extendable** | Whether a class can be the parent of a new subclass created through the admin Tables UI. |
| **User-defined** | Whether a class or field was created through the admin UI rather than the shipped base catalog. |

All field values for a record live on **one row**. Inherited fields are not stored on separate parent records — the hierarchy defines which fields are allowed, not where data is split.

### Shipped base catalog

Every backend image ships with a built-in CMDB class catalog — no configuration or extra files required. It covers common infrastructure, virtualization, database, and cloud classes:

```
cmdb_ci
├─ cmdb_ci_hardware
│  ├─ cmdb_ci_computer
│  │  └─ cmdb_ci_server
│  │     ├─ cmdb_ci_linux_server
│  │     ├─ cmdb_ci_unix_server
│  │     └─ cmdb_ci_win_server
│  ├─ cmdb_ci_storage_device
│  │  └─ cmdb_ci_storage_server
│  ├─ cmdb_ci_peripheral
│  │  └─ cmdb_ci_printer
│  └─ cmdb_ci_netgear
│     ├─ cmdb_ci_router
│     ├─ cmdb_ci_switch
│     ├─ cmdb_ci_ip_firewall
│     └─ cmdb_ci_lb
├─ cmdb_ci_vm_object
│  └─ cmdb_ci_vm_instance
├─ cmdb_ci_database
│  ├─ cmdb_ci_db_mysql_instance
│  ├─ cmdb_ci_db_ora_instance
│  └─ cmdb_ci_db_postgresql_instance
├─ cmdb_ci_appl
├─ cmdb_ci_service
└─ cmdb_ci_cloud_service
   ├─ cmdb_ci_cloud_service_account
   └─ cmdb_ci_cloud_resource
```

Each leaf class comes with a small set of illustrative fields (e.g. `cmdb_ci_linux_server.kernel_release`, `cmdb_ci_lb.algorithm`); use the admin Tables UI or `PUT /api/flake/admin/tables/{name}/fields` to add more.

Maintainers regenerate this catalog from a single spec file and commit the result — see `backend/AGENTS.md` for the workflow.

### Extending the hierarchy

There are two ways to add classes or fields beyond the shipped catalog:

1. **Admin Tables UI** (`/admin/tables`, requires `records.*.write`) — browse the full table/class tree, extend any class marked *extendable* into a new subclass, add fields to any registered class, and delete unused custom classes. Backed by `GET/POST/DELETE /api/flake/admin/tables` and `PUT /api/flake/admin/tables/{name}/fields`.
2. **Extra hierarchy directory** — set the `CMDB_HIERARCHY_EXTRA_DIR` environment variable to a directory of JSON hierarchy exports (the same `target_table` / `inheritance_path` / `fields` shape as the base catalog), scanned in addition to the base catalog on every startup. A relative path resolves against the repository root. Unset by default; local development sets it to a gitignored local directory so exported classes stay out of version control.

#### Collision guardrails

Both extension paths are safe to combine:

- Creating a class or field with a name that's already registered (whether by the base catalog or a previous custom table) is rejected immediately, and the error names the conflict's origin — "already defined by the built-in class hierarchy" vs. "already created as a custom table". The admin Tables UI checks this client-side as you type a new class name, before you submit.
- The reverse direction is also guarded: if the base catalog or an extra-dir file defines a class or field name that an admin already customized through the UI, the startup import skips that specific definition rather than overwriting it, and records a warning. `GET /api/flake/admin/tables` returns these warnings, and the admin Tables UI surfaces them as a dismissible banner so admins know exactly what was skipped and why.

### Registered vs unregistered classes

OpenFlake supports two modes:

#### Registered classes

Classes registered in `sys_db_object` and `sys_dictionary` at startup have:

- A defined position in the class tree
- Field definitions with labels and types
- **Schema-aware routing** on create/update — fields defined on the class (or an ancestor) are stored as their declared column/attribute; snake_case fields not in the schema are still accepted and stored in `attributes` (matching ServiceNow's tolerance of undeclared fields); non-snake_case field names are rejected
- **Descendant queries** — listing `/api/now/table/cmdb_ci_server` returns records whose class is `cmdb_ci_server` or any subclass
- **Reference-field selection** — a reference field's target table can be set to any registered CMDB subclass (e.g. `cmdb_ci_server`), not just `cmdb_ci`; the catalog variable/reference picker shows the full hierarchy as an indented tree

#### Unregistered classes

When a CI is created with a class that is not yet in the registry (via Table API or CMDB Instance API):

1. OpenFlake **auto-registers** the class with **`cmdb_ci` as the default parent**
2. Writes use **permissive validation** — promoted columns plus any snake_case keys in `attributes`
3. Queries against that class URL match **exact class only** until the class is added to the hierarchy with a proper parent chain
4. `sys_class_path` is computed as `/cmdb/cmdb_ci/{class_name}`

To upgrade an auto-registered class to schema-aware routing, register a proper parent chain and field definitions (via the admin Tables UI, or an extra-dir export), then restart the backend.

### Registered class metadata

Each registered class has a position in the inheritance tree and field definitions (label, type, and defining class). Example inheritance paths:

```
cmdb → cmdb_ci → cmdb_ci_hardware → cmdb_ci_computer → cmdb_ci_server → cmdb_ci_linux_server
cmdb → cmdb_ci → cmdb_ci_vm_object → cmdb_ci_vm_instance
```

Class metadata is loaded into `sys_db_object` and `sys_dictionary` at backend startup.

### API behavior

| Endpoint | Behavior |
|----------|----------|
| `GET /api/now/table/cmdb_ci` | All CIs |
| `GET /api/now/table/cmdb_ci_server` | CIs whose class is `cmdb_ci_server` or any registered descendant |
| `POST /api/now/table/cmdb_ci_linux_server` | Creates a CI; forces `sys_class_name`; validates against merged schema |
| `GET /api/now/cmdb/instance/{class}/...` | Same class filtering as Table API |
| `GET /api/now/schema/cmdb/classes` | Full class tree |
| `GET /api/now/schema/cmdb/{class}` | Merged field schema for a registered class |
| `GET /api/flake/admin/tables` | Full table/class registry, plus any startup import warnings |
| `GET /api/flake/admin/tables/{name}/schema` | Merged field schema for a registered table/class |
| `POST /api/flake/admin/tables` | Create a new CMDB class extended from an extendable parent |
| `PUT /api/flake/admin/tables/{name}/fields` | Add or edit a field on a registered table/class |
| `DELETE /api/flake/admin/tables/{name}` | Delete a user-defined class with no subclasses or records |

### Storage layout

The physical `cmdb_ci` table holds:

- Identity: `sys_id`, `name`, `sys_class_name`, `sys_class_path`
- Promoted columns for inventory and query (`host_name`, `fqdn`, `ip_address`, `os`, …)
- `attributes` JSONB for all other class fields
- Audit and ownership columns

Class metadata lives in `sys_db_object` and `sys_dictionary` — the same tables used for every other OpenFlake table, not a CMDB-only overlay. CI-to-CI relationships use `cmdb_rel_ci` (separate from class inheritance).

### Ansible inventory

Dynamic inventory against a **parent** class (e.g. `table: cmdb_ci_server`) returns child-class records such as `cmdb_ci_linux_server` when those classes are registered in the hierarchy under that parent.

### See also

- [API compatibility](#api-compatibility-phase-1)
- [Ansible integration](#ansible-integration)

---

## Role-Based Access Control (RBAC)

OpenFlake enforces permissions through a unified RBAC layer applied in the backend domain layer. Both the UI API (`/api/v1/*`) and the ServiceNow-compatible Table API (`/api/now/table/*`) share the same rules, so Ansible playbooks and API keys are evaluated as the linked user.

### Record ownership (business records)

Business records (incidents, problems, changes, tasks, CMDB CIs, catalog requests/tasks) support:

| Field | Description |
|-------|-------------|
| `owner` | User sys_id with read/write/delete |
| `owner_group` | Group sys_id; members get read/write/delete |

The creator becomes `owner` on create when not specified.

### View and comment grants

Additional access is granted per record via `record_access_grant`:

| `access_level` | Allows |
|----------------|--------|
| `view` | Read only |
| `comment` | Read + add comments (`sys_comment`) |

Grants can target a user or a group. Only record owners (or holders of write access) can manage grants.

### Platform roles

Roles (`sys_role`) are assigned to groups (`sys_group_role`). Group membership grants permissions:

| Permission | Meaning |
|------------|---------|
| `records.*.read` | Read all business records |
| `records.*.write` | Write all business records |
| `users.read` / `users.write` | List/manage users |
| `users.write.self` | Update own user record |
| `groups.read` / `groups.write` | List/create/delete groups |
| `groups.manage` | Update group and membership (group owner or role) |

The seeded `admin` group receives the `platform_admin` role with all permissions — evaluated through the same checker, not a hardcoded bypass.

Groups have an `owner` field (user sys_id). Only the group owner or users with `groups.write` may manage group membership.

### Ansible example with ownership

```yaml
- servicenow.itsm.incident:
    instance:
      host: "{{ openflake_host }}"
      username: "{{ openflake_user }}"
      password: "{{ openflake_pass }}"
    state: new
    short_description: "Automated incident"
    other:
      owner: "{{ caller_sys_id }}"
      owner_group: "{{ team_group_sys_id }}"
```

API key and OAuth requests inherit the permissions of the associated user.

### See also

- [Ansible integration](#ansible-integration) — collection setup and examples
- [API compatibility](#api-compatibility-phase-1) — supported tables including `record_access_grant`

---

## Development

### One-time setup

From the repository root, install Python and Node dependencies and enable pre-commit hooks:

```bash
make setup
```

This creates `.venv`, installs `backend/.[dev]` (including Ruff, mypy, and pre-commit), runs `npm install` in `frontend/`, and installs Git pre-commit hooks.

Copy env templates before starting services:

```bash
cp backend/.env.example backend/.env
```

### Stand up local requirements

`make dev` idempotently prepares everything needed to test the backend locally: it creates `.venv` and installs backend dev dependencies if needed, copies `backend/.env` from the example if missing, and starts local PostgreSQL via [ensure-postgres.sh](../scripts/docs/ensure-postgres.md). Safe to re-run any time — it skips steps that are already done and leaves an already-running Postgres container alone.

```bash
make dev
```

### Quality guardrails (pre-commit)

Every commit runs the local quality pipeline via [pre-commit](https://pre-commit.com/):

| Check | Scope |
|-------|--------|
| Trailing whitespace, EOF, YAML/JSON, large files, merge conflicts, private keys | Repo-wide |
| Ruff lint + format | `backend/` |
| mypy | `backend/app/` |
| ESLint, Prettier, TypeScript (`tsc`) | `frontend/` |
| shellcheck | `scripts/` |
| gitleaks | Staged changes (secret scanning) |
| Conventional Commits (`bug`, `build`, `chore`, `ci`, `docs`, `feat`, `fix`, `perf`, `refactor`, `revert`, `style`, `test`) | Commit message |

Re-run `make setup` (or `pre-commit install`) after pulling this change so Git installs the `commit-msg` hook.

Useful Make targets:

```bash
make dev      # Idempotently stand up venv, backend/.env, and local PostgreSQL
make lint     # Ruff, mypy, ESLint, tsc
make format   # Auto-fix Python and frontend formatting
make test     # Backend pytest
make check    # Run all pre-commit hooks on every file
```

### Backend

```bash
source .venv/bin/activate
## Requires local PostgreSQL or use podman compose for postgres only
cd backend && uvicorn app.main:app --reload --port 8000
```

Helper scripts: [scripts/docs/ensure-postgres.md](../scripts/docs/ensure-postgres.md), [scripts/docs/start-backend.md](../scripts/docs/start-backend.md), [scripts/docs/stop-backend.md](../scripts/docs/stop-backend.md).

### Run the API and frontend together

In VS Code or Cursor, run the **Start Full Stack (Backend + Frontend)** task (Command Palette → "Tasks: Run Task") to launch the backend and frontend dev servers side by side in one step. **Stop Full Stack (Backend + Frontend)** tears both down. Individual **Start Backend Server** / **Start Frontend Server** and **Stop Backend Server** / **Stop Frontend Server** tasks are also available for running either half on its own.

From the terminal, run the equivalent scripts in two panes: [scripts/docs/start-backend.md](../scripts/docs/start-backend.md) and [scripts/docs/start-frontend.md](../scripts/docs/start-frontend.md).

### Lab seed data (optional)

After the base seed runs (on first backend startup), populate a demo ITIL environment with users, groups, CMDB CIs, incidents, problems, changes, and catalog requests:

```bash
source .venv/bin/activate
cp backend/local.env.example backend/local.env   # first time only
openflake-seed-lab
## remote or alternate database:
openflake-seed-lab --env-file backend/.env
## or: python -m app.seed.lab --env-file backend/local.env
```

Creates an **Acme Corp** lab with Linux/Windows servers, network devices, ITIL assignment groups, and mixed ticket states. Lab users share password `lab123` (e.g. `jsmith`, `mwilson`, `lchen`). Records are prefixed with `[LAB]` for easy identification. Re-running is skipped by default; use `--force` to seed again (idempotent — fills gaps without updating existing rows). Use `--force --hard` to delete all lab seed data and re-seed from scratch.

### Frontend

```bash
cd frontend
npm run dev
```

Or from the repository root: [scripts/docs/start-frontend.md](../scripts/docs/start-frontend.md) / [scripts/docs/stop-frontend.md](../scripts/docs/stop-frontend.md).

Frontend lint and format scripts: `npm run lint`, `npm run format`, `npm run typecheck`.

For HTTPS during local frontend development, see [SSL / HTTPS — Local development HTTPS](#local-development-https).

### Tests

```bash
make test
## or:
source .venv/bin/activate
cd backend && pytest
```

### See also

- [Contributing](#contributing) — issues, pull requests, docs, and ADRs
- [Configuration](#configuration) — environment variables
- [Quick Start](../README.md#quick-start-podman) — run the full stack with Podman

---

## Contributing

Thanks for considering a contribution to OpenFlake. Bug reports, documentation fixes, tests, compatibility improvements, and questions all help. People run OpenFlake from pinned Quay image tags (see [Release tagging](#release-and-image-tagging-strategy)), and `main` stays something a consumer can build from source. Contributions are under the [Apache License 2.0](../LICENSE).

### Ways to help

Small fixes — typos, clear bugs, missing tests, or doc gaps — are welcome without a design discussion. Larger work starts with a GitHub issue so maintainers can agree on scope before code lands.

### Talk with maintainers

Use [GitHub issues](https://github.com/open-flake/open-flake/issues) for bugs, feature ideas, and questions. Prefer one topic per issue.

Open an issue **before** changing the public API, supported tables, authentication, schema or upgrade behavior, or deployment. A typo or an obvious bug can go straight to a pull request.

When filing an issue:

- **Bug** — what you expected, what happened, steps to reproduce, version or image tag, and relevant logs (no secrets).
- **Feature** — the problem you are solving, who it helps, and any compatibility or upgrade impact.
- **Question** — what you already tried and which docs you checked.

Do not paste passwords, tokens, API keys, or customer data. For a suspected vulnerability, keep the report minimal so maintainers can move the discussion private.

### Set up

```bash
make setup
make dev
```

`make setup` installs Python and Node dependencies and enables pre-commit hooks. `make dev` prepares the local venv, `backend/.env`, and PostgreSQL. Full details — running the API and UI, lab seed data, and Make targets — are in [Development](#development).

### Pre-commit

Hooks install with `make setup` (file hooks and `commit-msg`; see [`.pre-commit-config.yaml`](../.pre-commit-config.yaml)). Every commit runs:

| Check | Scope |
|-------|--------|
| Trailing whitespace, EOF, YAML/JSON, large files, merge conflicts, private keys | Repo-wide |
| Ruff lint + format | `backend/` |
| mypy | `backend/app/` |
| ESLint, Prettier, TypeScript (`tsc`) | `frontend/` |
| shellcheck | `scripts/` |
| gitleaks | Staged changes (secret scanning) |
| Conventional Commits (`bug`, `build`, `chore`, `ci`, `docs`, `feat`, `fix`, `perf`, `refactor`, `revert`, `style`, `test`) | Commit message |

Run the full suite on the tree with `make check`. Leave hooks enabled; if a hook is wrong, open an issue rather than bypassing it.

### Tests

```bash
make test     # backend pytest
make lint     # Ruff, mypy, ESLint, tsc
```

Behavior changes need a backend test under `backend/tests/`. The frontend has lint and TypeScript checks (`npm run lint`, `npm run typecheck`); verify UI changes by running the dev servers (see [Development](#development)).

### Documentation

When behavior changes:

1. Update the topic file in `docs/` **and** the matching bundled section in [docs/README.md](README.md) (demote headings one level; turn in-bundle cross-links into `#anchor` links).
2. Update `scripts/docs/` and [scripts/README.md](../scripts/README.md) when a helper script changes.
3. Add a [CHANGELOG.md](../CHANGELOG.md) entry for user-visible changes.
4. Update [API compatibility](#api-compatibility-phase-1) when the public API or supported tables change.

Do not link gitignored paths (for example real `.env` files or generated certs). Prefer `*.env.example` and tracked guides.

### Architecture Decision Records

Write an [ADR](adr/README.md) when a decision is hard to reverse or changes what a released install can rely on. Skip ADRs for bugfixes and behavior-preserving refactors.

1. Discuss the decision in a GitHub issue.
2. Copy [adr/0000-template.md](adr/0000-template.md), number the next file, and set status to `Proposed`.
3. Land the ADR with the related pull request; maintainers mark it `Accepted` when merged.
4. Never rewrite an accepted ADR — add a new one that supersedes it and update the old status.

### Pull requests

Keep pull requests small and focused on one purpose. Use a Conventional Commits subject and link the related issue (`#123`). Screenshots and short videos that demo UI or workflow changes are encouraged — they speed up review.

Before requesting review:

- [ ] Pre-commit / `make check` and `make lint` pass
- [ ] Backend tests cover behavior changes (`make test`)
- [ ] Docs and changelog updated when user-visible
- [ ] API or upgrade impact called out
- [ ] ADR included when the change is hard to reverse
- [ ] Screenshots or a short video attached when the change is visible in the UI or a user workflow

Maintainers review before merge. Contributors do not cut release tags or publish Quay images — that stays with maintainers (see [Release tagging](#release-and-image-tagging-strategy)).

### See also

- [Development](#development) — local setup, pre-commit, lab seed, and tests
- [Architecture Decision Records](adr/README.md) — decision log and template
- [Release tagging](#release-and-image-tagging-strategy) — git and Quay image tags

---

## Configuration

Environment variables for the backend. Copy [backend/.env.example](../backend/.env.example) for local development; production installs use `deploy/.env.example` or the install script's `~/.local/share/openflake/.env`.

| Variable | Default | Description |
|----------|---------|-------------|
| `DATABASE_URL` | `postgresql+asyncpg://...` | PostgreSQL connection |
| `SECRET_KEY` | `change-me-in-production` | JWT signing key |
| `ADMIN_USERNAME` | `admin` | Seed admin username |
| `ADMIN_PASSWORD` | `admin` | Seed admin password |
| `ATTACHMENTS_PATH` | `/data/attachments` | Attachment storage |
| `BASE_URL` | `http://localhost:8000` | Reference link base URL |
| `CORS_ORIGINS` | `http://localhost:8080,...` | Allowed CORS origins |
| `TRUSTED_PROXIES` | `*` | Trusted reverse-proxy IPs for `X-Forwarded-*` headers |
| `CMDB_HIERARCHY_EXTRA_DIR` | unset | Optional directory of extra CMDB hierarchy JSON exports, scanned in addition to the shipped base catalog on every startup — see [CMDB class hierarchy](#extending-the-hierarchy) |

For TLS-related settings (`OPENFLAKE_SSL_*`, `OPENFLAKE_BASE_URL`, etc.), see [SSL / HTTPS](#ssl-https) and [Installation](#installation).

### See also

- [Development](#development) — local setup
- [Installation](#installation) — production passwords and secrets

---

## Release and image tagging strategy

OpenFlake uses **git tags** to trigger container image publishes and **Quay image tags** for deployment. Keep them aligned so installs and upgrades are predictable.

### Principles

1. **Production installs pin an explicit tag** — never rely on `latest` in production.
2. **Git tags are immutable** — do not move or reuse a tag; cut a new patch release instead.
3. **Image tags match git tags** for official releases (`v1.2.3` → `quay.io/.../openflake-backend:v1.2.3`).
4. **`latest` is a convenience pointer** — updated only when a new **stable** release is published; not moved for pre-releases.

### Tag formats

| Type | Git tag example | Quay image tag | Moves `latest`? | Use for |
|------|-----------------|----------------|-----------------|---------|
| **Stable production** | `v1.0.0` | `v1.0.0` | Yes | Production deployments, change-controlled upgrades |
| **Patch fix** | `v1.0.1` | `v1.0.1` | Yes | Bugfix releases on a stable line |
| **Release candidate** | `v1.1.0-rc.1` | `v1.1.0-rc.1` | No | Staging / UAT before a minor/major |
| **Beta** | `v1.1.0-beta.2` | `v1.1.0-beta.2` | No | Early access testers |
| **Development snapshot** | `v0.2.0-dev.20260605` | same | No | Internal QA, short-lived integration tests |
| **Commit snapshot** | `dev-abc1234` | `dev-abc1234` | No | CI debugging, one-off shares (optional) |

Use [Semantic Versioning](https://semver.org/) for stable tags: `vMAJOR.MINOR.PATCH`.

- **MAJOR** — breaking API or upgrade/migration changes operators must plan for
- **MINOR** — backward-compatible features
- **PATCH** — backward-compatible fixes

Pre-release suffixes use a hyphen after the patch: `-rc.1`, `-beta.1`, `-dev.<date>`.

### Production releases (stable)

#### When to cut a stable tag

- CHANGELOG entry is ready for the release
- `backend/pyproject.toml` `version` matches the tag (without the `v` prefix)
- Images build and basic smoke tests pass
- Database migrations are idempotent (backend startup handles them today)

#### Maintainer workflow

```bash
## 1. Ensure main is ready; version bumped in pyproject.toml (e.g. 1.0.0)
## 2. Update CHANGELOG.md with the release section

git tag -a v1.0.0 -m "OpenFlake 1.0.0"
git push origin v1.0.0
```

Pushing `v*` triggers [`.github/workflows/publish-images.yml`](../.github/workflows/publish-images.yml), which publishes multi-arch images to Quay as:

- `quay.io/zleblanc/openflake-backend:v1.0.0`
- `quay.io/zleblanc/openflake-frontend:v1.0.0`
- `quay.io/zleblanc/openflake-backend:latest` (stable `vMAJOR.MINOR.PATCH` only)
- `quay.io/zleblanc/openflake-frontend:latest`

#### Production install / upgrade

Pin the stable tag explicitly:

```bash
OPENFLAKE_IMAGE_TAG=v1.0.0 ./scripts/podman-install.sh --ssl-dir /etc/ssl/openflake --domain itsm.example.com
```

```bash
OPENFLAKE_IMAGE_TAG=v1.0.1 ~/.local/share/openflake/podman-upgrade.sh --backup
```

Record the pinned tag in your runbook. Roll back by re-running the upgrade script with the previous tag.

### Development and pre-production

#### Release candidates and betas

Use when `main` is feature-complete but not yet declared stable:

```bash
git tag -a v1.1.0-rc.1 -m "Release candidate 1 for 1.1.0"
git push origin v1.1.0-rc.1
```

Install in a **non-production** environment:

```bash
OPENFLAKE_IMAGE_TAG=v1.1.0-rc.1 ./scripts/podman-install.sh --http-only
```

RC tags publish to Quay but **do not** update `latest`, so production installs that mistakenly use `latest` are not pulled onto an RC.

#### Development snapshots

For frequent integration testing without implying release quality:

**Option A — dated dev tag (recommended for shared dev environments):**

```bash
git tag -a v0.2.0-dev.20260605 -m "Dev snapshot 2026-06-05"
git push origin v0.2.0-dev.20260605
```

**Option B — manual CI publish (no git tag):**

GitHub Actions → **Publish container images** → `workflow_dispatch` with tag e.g. `dev-main-20260605` or `sha-850cb5d`.

```bash
## Local equivalent
QUAY_USERNAME=... QUAY_TOKEN=... ./scripts/publish-images.sh --push --tag dev-main-20260605
```

Use dev tags only in lab/staging. Delete or stop using old dev image tags when no longer needed (Quay retention policy).

#### Local development without registry tags

Contributors typically **do not** need Quay tags:

```bash
podman compose -f deploy/podman-compose.yaml up -d --build   # build from source
./scripts/ensure-postgres.sh && ./scripts/start-backend.sh   # native backend
```

### Version alignment checklist

Before tagging `vX.Y.Z`:

| Artifact | Location | Example |
|----------|----------|---------|
| Git tag | `vX.Y.Z` | `v1.0.0` |
| Python package version | `backend/pyproject.toml` | `version = "1.0.0"` |
| Quay image tag | install/upgrade env | `OPENFLAKE_IMAGE_TAG=v1.0.0` |
| Changelog | `CHANGELOG.md` | `## YYYY-MM-DD — Summary` for the release |
| Installed version file | `~/.local/share/openflake/installed-version` | written by install/upgrade scripts |

### Branch vs tag policy

| Branch | Purpose | Publishes images? |
|--------|---------|-------------------|
| `main` | Integration; always deployable from source | No (unless manual `workflow_dispatch`) |
| Tags `v*` | Official images on Quay | Yes (CI on push) |

Do not auto-publish every commit to `main` as `latest` — that makes production pinning meaningless.

### Operator guidance

| Environment | Recommended `OPENFLAKE_IMAGE_TAG` |
|-------------|----------------------------------|
| Production | Pin stable tag (`v1.0.0`, `v1.0.1`, …) |
| Staging / UAT | Pin RC or beta (`v1.1.0-rc.1`) |
| Lab / dev | Dev snapshot, `workflow_dispatch` tag, or build from source |
| **Avoid in production** | `latest` |

### Hotfix workflow

1. Branch from the release tag (or cherry-pick onto `main` if policy allows)
2. Fix, bump **patch** in `pyproject.toml`, update CHANGELOG
3. Tag `v1.0.1`, push tag
4. Upgrade production with `OPENFLAKE_IMAGE_TAG=v1.0.1` and optional `--backup`

### Anti-patterns

- Reusing or force-moving a git tag after it has been pushed
- Running production on `latest` without a documented rollback tag
- Publishing `-rc` or `-dev` tags and expecting `latest` to point at them
- Tagging without updating `CHANGELOG.md` or `pyproject.toml` version
- Letting `installed-version` on hosts drift from the tag in `.env` (upgrade script keeps them in sync)

### Quick reference

```bash
## Stable production release
git tag -a v1.0.0 -m "OpenFlake 1.0.0" && git push origin v1.0.0

## Release candidate (staging)
git tag -a v1.1.0-rc.1 -m "RC1" && git push origin v1.1.0-rc.1

## Dev snapshot
git tag -a v0.2.0-dev.20260605 -m "Dev snapshot" && git push origin v0.2.0-dev.20260605

## Manual dev publish (no git tag)
## GitHub Actions workflow_dispatch, tag: dev-main-20260605
```

See also: [scripts/docs/publish-images.md](../scripts/docs/publish-images.md), [Installation — Publishing images](#publishing-images-maintainers).
