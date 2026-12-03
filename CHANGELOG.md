# Changelog

All notable changes to this project will be documented in this file.

## 2026-12-03 — Contribution guide, ADRs, and GitHub templates

### Added
- Root [CONTRIBUTING.md](CONTRIBUTING.md) (also linked and bundled in the docs index) covers how to collaborate on OpenFlake: GitHub issues, local setup via `make setup` / `make dev`, pre-commit and Conventional Commits, tests, documentation updates, Architecture Decision Records, and pull request expectations — welcoming contributions while keeping released installs stable. Screenshots and short videos that demo UI or workflow changes are encouraged on pull requests.
- [docs/adr/](docs/adr/) holds the project ADR log and template for decisions that are hard to reverse or change what a released install can rely on.
- GitHub issue templates (bug, feature, question) and a pull request template align reporters and contributors with the guide.
- `make dev` is an alias for the existing `db` target so documented local setup works.

## 2026-12-03 — Enforce Conventional Commits on commit messages

### Added
- Pre-commit now runs a `commit-msg` hook (`compilerla/conventional-pre-commit`) that requires Conventional Commits prefixes, including `bug` for bugfixes alongside the usual `feat`/`fix`/etc. types. `make setup` / `pre-commit install` installs both the file hooks and the commit-msg hook; re-run after pulling so Git picks up the new hook.

## 2026-09-30 — Fix journal field HTML rendering; document journal field formatting

### Fixed
- Rich HTML rendered inside journal fields (`comments`, `work_notes`, `close_notes`, wrapped in ServiceNow's `[code]...[/code]` convention) no longer overflows the bubble — the global `* { margin: 0; padding: 0; }` reset had stripped the browser's default list indentation, so `<ul>`/`<ol>` markers rendered outside the container's bounds. `.journal-field-html` now carries scoped typography (headings, lists, paragraphs, `pre`/`code`, links) so injected HTML renders legibly and stays contained.

### Added
- The Help page's Integrating section now documents how to structure `comments`/`work_notes`/`close_notes` content for the API: plain text (where `\n` renders as a real line break) versus `[code]...[/code]`-wrapped HTML (sanitized and rendered as real markup, where `\n` is ordinary whitespace and `<br>`/block elements are needed for breaks), with example payloads for each style and for mixing both in one field value.

## 2026-09-30 — Dashboard activity heatmap and Ansible playbook example

### Added
- The Dashboard gained a GitHub-style "Recent Activity" heatmap card (pure SVG, generated demo data, no new dependencies) shown alongside the "Welcome to OpenFlake" card, plus a new "Designed for Ansible" card below with a syntax-highlighted example playbook that creates, updates, and closes an incident via the `servicenow.itsm` collection.
- Added a lightweight, dependency-free YAML syntax highlighter (`YamlHighlight`) and wired it into `MarkdownRenderer` so every fenced `yaml` code block gets highlighting app-wide — this also applies retroactively to the existing Ansible example on the Help page's Integrating section, with no changes needed there.

### Changed
- The "Welcome to OpenFlake" card copy now leads with the platform's mission and capabilities (open-source, ServiceNow-compatible REST API across incidents, problems, changes, the service catalog, and CMDB) instead of Ansible-specific setup instructions, since those are now covered by the new "Designed for Ansible" card.
- The "Browse all pages" nav menu dropdown's filter bar and pinned Help footer now use a subtle primary-tinted gradient background to visually distinguish them from the scrollable menu list, and the filter input's focus ring was softened from the app-wide 2px outline to a subtler inset box-shadow.

## 2026-09-29 — Help page and filter/pagination dropdown polish

### Added
- New in-app Help page (`/help`, linked as a sticky entry at the bottom of the "Browse all pages" nav menu) covering configuring, integrating with, and building processes on OpenFlake, using the same detail-page layout (collapsible sections plus a right-rail section nav) as record detail pages. Its Field Reference section renders the `state` field's integer-to-label mappings live from `STATE_LABELS`/`TABLE_STATE_LABELS` so the reference table can't drift from the values used elsewhere in the app.

### Changed
- The "Filter by" column dropdown on list views now sizes itself to fit the selected column's label instead of a fixed 10rem width, so the adjacent search input gets the freed space; the "Rows per page" dropdown got the same treatment.
- `OFSelect`'s dropdown now opens upward when there isn't enough room below the trigger (e.g. the "Rows per page" control near the bottom of a list), instead of always opening below and risking being clipped by the viewport.

## 2026-09-29 — Problem Task and Change Template views, expanded column catalogs

### Added
- Problem Tasks (`/problem-tasks`) and Change Templates (`/change-templates`, backed by `std_change_producer_version`) are now real resources with their own list and detail views, closing the last two reference fields that previously pointed at a sys_id with no page (`Problem.first_reported_by_task`, `ChangeRequest.std_change_producer_version`).
- Every list view's column catalog now offers every typed (non-JSONB) field on the underlying record, not just a curated subset — e.g. Incidents gained Opened/Resolved/Closed By, Parent Incident, Hold Reason, Close Code, Contact Type, Notify, Due Date, Business Service, Escalation, Owner, Owner Group, and the `sys_*` audit fields; Change Requests, Change Tasks, Configuration Items, Requests, Requested Items, and Catalog Tasks gained their equivalent full field sets. Long-form text fields (notes, plans, descriptions) are intentionally excluded to keep the table layout usable.
- Additional reference-type columns (Duplicate Of, Parent Incident, Business Service, Change Request, Problem, Request, Catalog Item, Requested Item, Change Template, First Reported By Task) now resolve to a name + link instead of a raw sys_id when added to a list view.

## 2026-09-29 — User-configurable table columns

### Added
- List views (Incidents, Problems, Changes, Change Tasks, Configuration Items, Requests, Requested Items, Catalog Tasks) gained a column-configuration popover, opened via a new gear icon in the filter bar: a dual-list picker lets you move fields between "Available Columns" and "Selected Columns", reorder the selected list with up/down buttons, and save or "Reset to Default". The pinned link column (e.g. Number) always stays first and can't be removed.
- Per-resource column choices are now backed by a real field catalog (e.g. Incidents offers Impact, Urgency, Category, Assigned To, Assignment Group, Caller, Configuration Item, Opened/Resolved/Closed dates, Active) instead of the previous fixed four columns; reference-type columns like "Assigned To" resolve to a name + link rather than a raw sys_id.
- The selected column layout persists per user via a new `table_columns` key on the existing user-preferences JSONB blob, exposed through `GET`/`PATCH /api/v1/settings/preferences`.

## 2026-09-29 — Activity feed shows newest entries first

### Changed
- The record activity feed (comments, field-history changes, and attachments merged on record detail pages) now sorts newest-first instead of oldest-first, matching the activity API's existing descending order.

## 2026-09-28 — Tabbed References section on detail pages

### Added
- The References accordion on Request, Change, and Requested Item detail pages now groups linked records into a tab per reference type instead of a single flat list — Requests show "Requested Items" and "Catalog Tasks" tabs, and Requested Items show "Sibling Items" and "Catalog Tasks" tabs. Each tab displays a count badge only when it has records, and the active tab shows a brief empty-state message in place of the table when it has none.
- When every reference tab is empty, the References accordion now renders in a disabled state (dimmed, non-expandable) with an inline "No references" note instead of an openable-but-empty panel.

## 2026-09-28 — Server-side pagination and sorting for table API and list views

### Added
- `GET /api/v1/records/{resource}` and `GET /api/flake/table/{table}` now accept `sysparm_orderby`/`sysparm_orderbydesc` query params, and `sysparm_query` strings support `ORDERBY<field>`/`ORDERBYDESC<field>` clauses (e.g. `active=true^ORDERBYDESCpriority`), matching ServiceNow's Table API sort syntax. All list queries default to sorting by `sys_updated_on` descending when no sort is requested.
- `RecordListPage`, `UsersPage`, and `GroupsListPage` now page results from the server instead of fetching every record at once: a shared `useServerPagination` hook plus new `PaginationBar` and `SortableColumnHeader` components add a rows-per-page selector (10/25/50/100, default 25) and clickable, sortable column headers to every list view. `RecordListPage`'s `columns` prop gained `sortable`/`sortField` so a display column can map to a different underlying sort field (e.g. Configuration Items' "Name" column sorts by `name`).

### Changed
- The `/api/v1/records/{resource}` list endpoint's default `limit` changed from 50 to 25 to match the new default page size.

### Fixed
- `sysparm_query` parsing no longer mishandles `ORDERBY`/`ORDERBYDESC` clauses combined with `^OR`-joined conditions in the same query string — both tokens start with `OR`, which previously caused the parser to truncate the clause when they appeared together (e.g. `active=true^ORDERBYDESCpriority`).

## 2026-09-28 — Accept integer/boolean values for string choice-list fields

### Fixed
- Table API and CMDB CI create/update requests now coerce JSON integers and booleans to strings for `String`/`Text` columns (e.g. `state`, `active`, `install_status`), matching how ServiceNow-compatible clients like Ansible's `servicenow.itsm` modules commonly send choice-list fields. Previously, sending `"state": 2` instead of `"state": "2"` caused an opaque `500 Internal Server Error` from the database driver instead of being accepted.

## 2026-09-25 — Webhooks can authenticate via OAuth 2.0 client credentials

### Added
- Outbound webhooks (`sc_webhook`) support OAuth 2.0 client_credentials authentication: configure a token URL, client ID, and a reference to a stored secret holding the client secret (plus an optional scope), and OpenFlake automatically fetches a bearer token and injects it as `Authorization: Bearer <token>` on delivery.
- New `sys_oauth_token_cache` table caches the acquired token per webhook and only re-fetches once it's expired (with a 30-second buffer), instead of requesting a new token on every delivery.
- Webhook create and detail admin pages gained an "Authentication" selector with the OAuth 2.0 fields (Token URL, Client ID, a Client Secret picker sourced from the Secrets store, and Scope), plus an "Auth" column on the webhooks list.

## 2026-08-19 — Manage-mode catalog item clicks open the editor

### Changed
- In Service Catalog manage view, clicking an item name (card or list) now navigates to the builder/edit page, matching the edit icon, instead of the shopper order view.

## 2026-08-19 — Improved catalog UX with order success panel and resolved sys_ids in activity feed

### Added
- Backend `attach_activity_change_display_values` helper to batch-resolve reference field sys_ids to display labels across an entire activity feed.

### Changed
- After submitting a service catalog order, the detail page now replaces the order form with a dedicated success panel showing the order hierarchy and links to the created records, preventing accidental re-submission while allowing a fresh order via "Place Another Order".
- The "Active" toggle for service catalog items moved from the busy manage list view to the individual item's builder details panel.
- The record activity feed now resolves technical `sys_id` values in field-history changes (e.g. `assigned_to`, `assignment_group`) to human-readable names or record numbers.

### Fixed
- Improved visual clarity in the catalog manage view by removing the inline active toggle.

## 2026-08-18 — Webhooks and Secrets now use list/detail views like other resources

### Changed
- `/integrations/webhooks` and `/integrations/secrets` are now plain list pages (table + a "Create" action that opens an inline form), matching the Users/Groups list pattern instead of embedding a combined create-or-edit form on the same page.
- Editing an existing webhook or secret now navigates to its own detail page (`/integrations/webhooks/:sysId`, `/integrations/secrets/:sysId`) with a proper breadcrumb (`Integrations > Webhooks > <name>`) and a page-header Delete action, consistent with other detail pages (e.g. Groups, Users).

## 2026-08-18 — Simplified the reference-table picker to a flat select

### Changed
- Replaced the indented, hierarchy-grouped table picker (`TableTreeSelect`) used for "Reference Table" fields (catalog variables and admin table field definitions) with a plain, alphabetically-sorted `TableSelect`. Each option now shows its technical class name (e.g. `cmdb_ci_server`) as subtext under the label instead of relying on tree indentation to convey the CMDB hierarchy.
- `OFSelect` options gained an optional `subLabel`, rendered as a smaller secondary line under the option label in the dropdown.

## 2026-08-18 — Fixed reference-table field lookup for CMDB subclasses

### Fixed
- `GET /api/flake/catalog/admin/tables/{table}/fields` 404'd for any CMDB subclass (e.g. `cmdb_ci_server`) because it looked the name up directly in the static physical-table map instead of resolving it through the registry first. Catalog variables whose reference table is a subclass can now load their field list for the reference-filter and display-field pickers.

## 2026-08-18 — Shipped base CMDB hierarchy and HA-safe startup seeding

### Added
- Built-in base CMDB class catalog (~26 classes covering hardware, virtualization, database, and cloud service classes) shipped in every backend image as a generated Python module (`backend/app/domain/cmdb/base_hierarchy_data.py`), maintained from a compact YAML spec (`backend/tools/cmdb_base_hierarchy.yaml`) and regenerated with `make generate-cmdb-hierarchy`; a drift-check test fails CI if the two are out of sync.
- `CMDB_HIERARCHY_EXTRA_DIR` environment variable: an optional directory of extra CMDB hierarchy JSON exports scanned in addition to the base catalog on every startup, wired into `podman-compose.yaml`, `podman-compose.registry.yaml`, `deploy/.env.example`, and `deploy/k8s/backend-deployment.yaml`.
- Two-way collision guardrails: the admin Tables UI checks for table-name collisions client-side before submitting, the backend's create-table conflict error now names the conflict's origin (built-in hierarchy vs. custom table), and base/extra-hierarchy imports skip (and warn about) any class or field an admin already customized via the admin UI instead of silently overwriting it. `/admin/tables` surfaces those warnings as a dismissible banner.
- A Postgres session-level advisory lock around the whole startup seed sequence (migrations, table registry, reference data) so concurrent backend replicas booting against a shared database serialize instead of racing.

### Changed
- `cmdb_ci_ip_firewall` moved from the ad hoc `LAB_CLASS_PARENTS` bootstrap into its correct place in the shipped base hierarchy (under `cmdb_ci_netgear`).
- `upsert_field` now persists the `user_defined` flag when the admin API edits an existing field, so a later hierarchy reseed no longer reverts that customization.

### Fixed
- `cmdb_ci_server` and the rest of the CMDB class tree are now always registered on a fresh deployment. Previously `docs/class-hierarchy/` was gitignored and excluded from the production image, leaving new databases with only the bare `cmdb`/`cmdb_ci` roots.

## 2026-08-18 — CMDB class hierarchy redesign and table extension admin UI

### Added
- `sys_db_object` and `sys_dictionary` platform-wide metadata tables (ServiceNow-aligned), replacing `cmdb_class`/`cmdb_class_field` with a single registry covering physical tables and CMDB subclasses alike.
- Admin API (`/api/flake/admin/tables`) to create CMDB classes extended from an existing extendable class, add fields to any table, and delete unused user-defined classes; every write hot-reloads the in-memory registry with no backend restart.
- `/admin/tables` page: a tree view of the full table/class hierarchy, an "Extend" form for creating new CMDB subclasses, and a field editor.
- `TableTreeSelect` component: a tree-aware, searchable table picker that shows CMDB subclasses indented under their parent, so a subclass like `cmdb_ci_server` is directly selectable instead of only the top-level `cmdb_ci`.
- Fresh baseline migration (`0001_initial_schema.py`) representing the full schema from scratch, replacing the previous Alembic baseline.

### Changed
- `/api/flake/catalog/admin/tables` now returns the full table/class hierarchy (with label, parent class, and extendability) sourced from the `sys_db_object` registry instead of the static physical-table map.
- Table CRUD operations (list/get/create/update/delete) now resolve a CMDB subclass name to its physical `cmdb_ci` table plus a class filter, so subclass-scoped requests work end-to-end.
- RBAC read checks now treat CMDB subclasses the same as `cmdb_ci`, closing a gap where subclass names previously bypassed access control.

### Fixed
- Webhook payload previews and RITM variable resolution no longer silently drop the display value when a catalog variable's reference table is a CMDB subclass.

### Deleted
- Removed the `cmdb_class` and `cmdb_class_field` tables/models, superseded by the unified `sys_db_object`/`sys_dictionary` registry.

## 2026-08-18 — Catalog Task detail views and builder UI refinements

### Added
- Dedicated `CatalogTaskDetailPage` route (`/catalog-tasks/:sysId`) and record list navigation entry for catalog fulfillment tasks.
- `sc_task` reference target support, allowing fulfillment tasks to be linked and navigated across the UI.
- `TaskIcon` in `NavIcons.tsx` and `alert-success-outline` theme style in `global.css`.

### Changed
- Renamed "Filter Overrides" to "Rules" in the catalog condition builder for improved clarity.
- Updated catalog builder collapsible sections to use a cleaner header-action layout for Add/Attach buttons.
- Reference variable labels in the condition builder now lead with the table name (e.g., `sc_task → name`) to aid identification in complex forms.
- The catalog order success view now includes a direct link to the fulfillment task record.

## 2026-08-18 — Alembic database migrations

### Added
- Alembic-based database migrations (`backend/alembic/`), with a baseline migration representing the full current schema.
- `make migrate`, `make migrate-gen msg="..."`, and `make migrate-history` targets for generating and applying schema migrations.
- Documented the new migration workflow in `backend/AGENTS.md`.

### Changed
- `run_migrations()` now applies `alembic upgrade head` on startup instead of `Base.metadata.create_all()`, which only created new tables and couldn't alter existing ones. It runs the upgrade on a background thread to avoid conflicting with the app's own event loop, and respects `configure_database()` overrides so lab seeding still targets the intended database.

### Fixed
- Fixed a test-isolation bug where restoring `db.engine` after `test_configure_database_updates_module_engine` used a password-masked URL, silently corrupting the shared engine's credentials for tests run afterward in the same session.

## 2026-08-18 — Reference variable enhancements and batch optimization

### Added
- Configurable `reference_display_field` for catalog reference variables: admins can now choose which table property (e.g. `short_description` instead of `name`) is shown to shoppers.
- Batch options endpoint `POST /api/sn_sc/servicecatalog/items/{id}/variables/options`: deduplicates underlying database queries when multiple form variables reference the same table and filter.
- Webhook display-value resolution: catalog variables in webhook payloads now carry the human-readable display label (resolved via batched lookups) rather than an opaque sys_id.

### Changed
- Refactored `CatalogItemPage` to fetch all reference field options in a single batched HTTP call, reducing shopper-facing latency for complex forms.
- Converted `ReferenceSelect` to a controlled component to support external state management and batch loading.

### Fixed
- Anchored the journal field edit button to the top-right corner of the field rather than vertically centering it, keeping it pinned as note content grows.

## 2026-08-18 — Activity feed refinements and inline notes editing

### Added

- `journalChangeDelta` logic for the activity feed: incremental note updates now show only the newly added text instead of repeating the entire accumulated value.
- Color-coded diffs in the activity feed: previous values use `--of-danger` (red) with strikethrough, and new values use `--of-success` (green).
- Inline-edit pattern for the Notes section on Change Tasks: formatted read-only views swap to textareas via a discoverable floating edit button or a "+" empty-state trigger.
- Escape and blur handling for inline notes editing to revert unsaved changes automatically.

### Changed

- Activity feed `ActivityChangeRow` now omits the "→" arrow and old value for net-new field changes.
- Change Task Notes layout updated to sit Work Notes and Close Notes on a single row on wider screens.
- Save buttons on Change Task detail views are now scoped to their respective sections (General vs Notes) for more precise activation.
- Record detail views for Incidents, Problems, Changes, Tasks, and CIs now invalidate the activity feed cache on save for live timeline updates.
- Removed the standalone "Comments" field from the Change Task Notes section; comments are now handled exclusively through the Activity section composer.

## 2026-08-17 — Standardize record detail views with unified activity feed and hierarchical catalog success

### Added

- `RecordActivityFeed` consolidates comments, attachments, and field history into a single chronological message-style feed with human-friendly relative timestamps (e.g. "Just now", "5 minutes ago").
- `NestedCollapsibleSection` component for creating hr-separated collapsible sub-groups like "Additional Properties" inside a main detail section.
- Catalog item submission now visualizes the full hierarchy of created items (Request → Requested Item → Task) in a tree-style list rather than just a single link.
- Standardized detail page conventions (layout structure, section ordering, and naming) documented in `frontend/AGENTS.md`.

### Changed

- Record detail views (Incidents, Problems, Changes, etc.) now follow a strict section order: **System** (collapsed) at the top, then **General** fields, **Activity**, and **References** (linked records) last.
- The main fields section on all detail pages is renamed from "Details" to "General".
- Linked-record sections use a standardized `RelatedRecordsSection` titled "References" with "Type" and "Name" (link) columns by default.
- Activity feed timestamps respect the user's "Local Dates" preference (UTC vs. local timezone) for absolute-time fallbacks and tooltips.

### Deleted

- Removed legacy `RecordActivitySection`, `RecordAttachmentsSection`, and `RecordCommentsSection` components now superseded by the unified activity feed.

## 2026-08-17 — Detailed delete previews with cascaded record samples

### Added

- Delete confirmation dialog now lists a sample of affected records (up to 5) for each cascaded child table, providing better visibility into the impact of a deletion.
- Special human-readable labels for `cmdb_rel_ci` cascades that describe the relationship direction ("incoming" vs "outgoing") and type (e.g., "Depends on").
- `ConfirmDialog` supports a `wide` layout for dense impact reports and organizes information into "Permanently deleted" vs "Referenced by" sections.
- Lab seed data includes additional Change Tasks and links Change Requests/Tasks to their primary Configuration Items for richer relationship testing.
- `badge-accent` and `badge-primary` theme tokens for UI metadata and relationship indicators.

### Changed

- Refactored `RecordDeleteButton`, `RecordListPage` bulk deletes, and `cascadeSummary.ts` to use a structured `PermanentItem` data model instead of plain-language strings.
- Bulk delete previews aggregate cascaded counts across all selected records into a unified impact report.
- Backend `_cascade_children_preview` returns record sys_ids and labels (resolving display fields) to the frontend.

### Fixed

- Relationship records (`cmdb_rel_ci`) in delete previews now show the linked CI's name instead of a raw sys_id.

## 2026-08-17 — Enrich Change views and add field-level activity timeline

### Added

- Dedicated `ChangeDetailPage` and `ChangeTaskDetailPage` with resolved reference links, system properties, and related record tables.
- `SysAudit` backend model for field-level change tracking; `update_record()` automatically logs diffs sharing a `batch_id` per save operation.
- `GET /api/v1/records/{resource}/{sys_id}/activity` endpoint merging audit batches, comments, and creation events into a chronological timeline.
- `RecordActivitySection` frontend component showing the unified audit/comment feed, added to Incident, Problem, Change, Change Task, Request, and Requested Item views.
- `JournalFieldRenderer` with `[code]...[/code]` block parsing to render sanitized HTML inside journal fields (`work_notes`, `comments`, `close_notes`).
- Frontend routes for `/change-tasks` list and `/change-tasks/:sysId` detail.

### Changed

- `STATE_LABELS` replaced with `TABLE_STATE_LABELS` and resource-aware `stateLabel` / `stateBadge` helpers to fix conflicting state codes (e.g. code `3` as Closed in Change vs On Hold in Incident).
- `RecordDetailPage`, `RecordListPage`, `RelatedRecordsSection`, `RequestDetailPage`, and `RequestedItemDetailPage` now pass their resource context to resolve correct state labels.
- Both new Change-related pages include `RecordAttachmentsSection` and `RecordCommentsSection` by default.

### Fixed

- State label bug where Change records in state `3` (Closed) were incorrectly displayed as "On Hold".

## 2026-08-17 — Relax CMDB field validation for ITSM compatibility

### Added

- `.cursor/rules/api-field-flexibility.mdc` — rule enforcing permissive snake_case field storage across the backend domain layer to maintain ServiceNow compatibility.
- `test_split_payload_accepts_unknown_snake_case_field_for_registered_class` and `test_split_payload_mixed_known_and_unknown_fields` to `test_cmdb_classes.py`.

### Changed

- CMDB `split_payload` validation now routes unknown snake_case fields into `attributes` JSONB for all classes (registered and unregistered) instead of rejecting them with `InvalidFieldNameError`.
- Updated `docs/cmdb-class-hierarchy.md` (and bundled `docs/README.md`) to reflect "schema-aware routing" rather than strict rejection for registered classes.

## 2026-08-17 — Add sys_mod_count as a global field with automated increments

### Added

- `sys_mod_count` global field to all record types (via `LifecycleMixin`).
- Automated increment logic for `sys_mod_count` in `table_service.py` and `ci_service.py`.
- Schema migrations to add `sys_mod_count` to all timestamped tables.
- Migration helper to convert legacy VARCHAR `sys_attachment.sys_mod_count` to INTEGER.
- Support for `$sys_mod_count` in catalog webhook payload templates and admin previews.

### Changed

- Renamed `TimestampMixin` to `LifecycleMixin` to reflect its expanded scope (timestamps, audit users, and modification tracking).

## 2026-08-17 — Scope agent guidance into AGENTS.md and Cursor rules

### Added

- Root `AGENTS.md` with project overview, monorepo layout, and `make` workflow commands.
- `.cursor/rules/backend-lint.mdc` — ruff/mypy suppression constraints, scoped to `backend/**/*.py`.
- `.cursor/rules/frontend-lint.mdc` — Prettier/ESLint expectations, scoped to frontend source files.
- `.cursor/rules/frontend-ui-patterns.mdc` — UI consistency rules (icons, references, tables, buttons, `OFSelect`, tooltips, empty states), scoped to `frontend/src/**/*.tsx`.

### Changed

- `backend/AGENTS.md` and `frontend/AGENTS.md` now hold stack/run/layout context only; must/never constraints moved into the glob-scoped Cursor rules above so they load only when relevant files are edited.

## 2026-08-17 — Favorite/pin any page to the sidebar

### Added

- Menu icon next to the breadcrumbs opens a filterable dropdown listing every OpenFlake page. Clicking a row navigates there; clicking the flake on the right favorites/unfavorites it.
- Favorited pages are pinned to the sidebar; favoriting a child route (e.g. Webhooks) also surfaces its parent group as a container. Pure container groups with no route of their own (Integrations, Access) can't be pinned directly.
- `pinnedNavItems` user preference (`pinned_nav_items` on the backend), defaulting to the core resource tabs (Dashboard, Service Catalog, Requests, Requested Items, Incidents, Problems, Changes, Configuration Items) so they stay pinned until explicitly unfavorited — new favorites are additive, not a replacement.
- `FlakeIcon` and `MenuIcon` in `NavIcons.tsx`; shared `navConfig.tsx` module for the nav tree so the sidebar and the new dropdown read from one source of truth.

### Changed

- Sidebar now renders only the user's pinned items instead of the full nav tree.

## 2026-08-16 — Split Access into Users and Groups list views

### Added

- Sidebar **Access** nav group (fingerprint icon, expand/collapse only — same pattern as Integrations) with child routes `/access/users` and `/access/groups`.
- Dedicated Users and Groups list pages matching other resource lists: filter bar, table, and Create in the top navbar.
- User and group detail pages (`/access/users/:sysId`, `/access/groups/:sysId`) with section navigation.
- `ReferenceLink` plus `referenceHref` / `referenceDisplayValue` helpers so reference fields link to the target's display view by label, not raw sys_id.
- Backend `attach_reference_display_values` (and `DISPLAY_FIELD_BY_TABLE`) so list/get record responses include `<field>_display_value` siblings for populated references.
- `ExpandableDetailSection` header-actions slot and chevron expand/collapse icons (replacing `+`/`−`).
- Frontend AGENTS.md guidance for reference links, edit/delete icon buttons, and expand/collapse indicators.

### Changed

- Removed the combined Users & Groups page; legacy `/users` and `/groups` URLs redirect into `/access/...`.
- Assignment and other reference fields on CI, request, and requested-item detail views use display values and links instead of client-side user-label maps.
- Toggle-only nav parents (Access, Integrations) are not highlighted when a child route is active.

## 2026-08-16 — Flatten default webhook payload to match ITSM

### Changed

- Default catalog order/state-change webhook payload (`default_payload`) is now a flat ServiceNow-style record — every `sc_req_item` field at the top level plus a sibling `variables` key — replacing the previous `{event, request_item, variables}` envelope. Custom `payload_template` attachments are unaffected.
- `template_context()` now exposes every RITM field as a `$placeholder` instead of a fixed subset, and the admin payload preview renders the exact shape that gets delivered.

### Added

- New ServiceNow-standard fields on requested items (`sc_req_item`): `requested_for`, `upon_approval`, `upon_reject`, `approval_set`, `made_sla`, `reassignment_count`, `recurring_price`, `backordered`, `billable`, `knowledge`, `delivery_plan`, `sys_domain`, `sys_domain_path`, and `task_effective_number`, populated with ITSM defaults when a catalog item is ordered.

## 2026-08-15 — Snowfall error pages for 404 and failed fetches

### Added

- Catch-all `*` route that shows a cheeky 404 page ("Did you get lost in a blizzard?") with a CSS snowfall animation and a Go Home action, still inside the authenticated app shell.
- Shared `Snowfall` overlay (~110 animated flakes with sway and tumble) reused by error views.
- `FetchErrorView` for failed-fetch / render failures: serious tone, "Contact your OpenFlake administrator", error message in a monospace code block, and Retry.
- Top-level `ErrorBoundary` around the app that falls back to `FetchErrorView` on unhandled render errors.

## 2026-08-15 — Opt-in floating labels for form fields

### Added

- `FloatingLabelField` for inputs and textareas: the label sits inside the control when idle, then floats onto the top border when focused or filled. Supports required marker and an optional `FieldTooltip` that moves with the label.
- Optional `floatingLabel` prop on `OFSelect` with the same idle/active behavior; idle placeholder text is suppressed when the prop is set.
- Floating-label styles in `global.css` and `OFSelect.css` (multiline idle position, disabled dimming, tooltip click-through).
- STYLE.md section documenting floating labels as an opt-in variant; `.form-group` + static label remains the default.

### Changed

- Login username/password, catalog browse search/category/subcategory filters, and the webhooks Method select use floating labels where that style was chosen explicitly.

### Fixed

- Catalog search bar vertical alignment when the search field uses `FloatingLabelField` (scoped override of the form-stack bottom margin).

## 2026-08-15 — Inline catalog manage mode on browse

### Added

- Manage toggle on the service catalog browse page: when active, each item shows an Active switch plus edit and delete icon actions in the current card or list layout (no separate admin table).
- Create action in the header while managing; delete opens a confirm dialog and uses a new `adminDeleteCatalogItem` API client method.
- Theme tokens `--of-switch-success`, `--of-danger-light`, and `--of-danger-dark` for the Active switch and manage icon accents.

### Changed

- Removed the standalone catalog admin list page; `/catalog/admin` redirects to browse. Item builder breadcrumbs no longer include a Manage crumb.
- Manage controls stay compact: stacked icons-over-Active in card view, inline in list view, with theme-aware icon colors.

### Fixed

- Catalog browse infinite re-render when header actions depended on the unstable `useMutation` object.

## 2026-08-14 — Compact catalog cards with search

### Added

- Category cards on the catalog landing: category as a dark purple banner, subcategories as headings, items as compact striped lists with a one-line clipped short description.
- Search bar in place of the browse intro: free-text by name plus category and subcategory filters. Choosing a subcategory fills in its category when unique; choosing a category clears an incompatible subcategory.

### Changed

- Card view no longer uses one card per item or the tree connectors. List view still uses the collapsible category tree.

## 2026-08-14 — Dedicated request and requested-item detail views

### Added

- Dedicated request (REQ) and requested-item (RITM) detail pages with system properties, related-record lists, and the same section navigation as configuration items.
- Child requested items on the request view; parent request link and sibling items on the requested-item view.
- Variables section on requested items, loaded from submitted catalog options (`sc_item_option`).
- `GET /api/v1/records/{resource}?query=` field filter and `GET /api/v1/records/catalog-request-items/{sys_id}/variables` for the UI.

### Changed

- Request and requested-item details no longer use the generic ticket form; the empty locked Priority field is omitted because catalog ordering never sets it.

## 2026-08-14 — Collapsible catalog tree, category dropdowns, and standalone create

### Added

- Collapsible category and subcategory sections on the catalog landing; item counts appear only while a section is collapsed.
- Rounded tree connectors that drop from the category title and meet the subcategory title at its vertical center.
- Category and subcategory dropdowns on the item builder, prepopulated from existing catalog items, with a "+ New" popover to create a value. Subcategory stays disabled until a category is chosen.
- `frontend/AGENTS.md` with pre-commit Prettier and ESLint expectations so agents format and lint before committing.

### Changed

- Creating a catalog item is a standalone Create button on the admin list; name and short description are filled in on the builder instead of an inline form.

## 2026-08-14 — Nest catalog requests in the sidebar and add browse layouts

### Added

- Service Catalog sidebar group with Requests and Requested Items nested underneath; the catalog label stays a link and only the chevron expands the submenu (expanded by default).
- Card and list view toggle on the catalog landing, with the chosen layout remembered in the browser.
- Category grouping on the catalog landing (category, then subcategory) using a tree shape that can deepen later.

### Changed

- Catalog item names and short descriptions use distinct heading and body styling instead of inheriting muted `h3` color.

## 2026-07-10 — Pre-commit lint pipeline and inner-loop quality guardrails

### Added

- Pre-commit hooks for repo hygiene, Ruff (lint + format), mypy, ESLint, Prettier, TypeScript (`tsc`), shellcheck, and gitleaks.
- Root `Makefile` with `setup`, `lint`, `format`, `test`, and `check` targets for one-command local quality gates.
- Frontend ESLint flat config and Prettier; npm scripts for `lint`, `format`, and `typecheck`.
- Backend Ruff and mypy configuration plus `ruff`, `mypy`, and `pre-commit` in the `dev` extras.
- `.editorconfig`, `.gitleaks.toml`, and development docs for the new setup flow.

### Changed

- Backend and frontend code cleaned to satisfy strict mypy (`warn_return_any`) and ESLint/Prettier baselines.
- Shell scripts (`stop-backend.sh`, `publish-images.sh`) tightened for shellcheck.

## 2026-07-10 — Service catalog with webhooks, secrets, and consistent UI

### Added

- Service Catalog browse, order, and admin builder flows (items, variables, reference filters, markdown descriptions).
- Catalog webhook destinations, item webhook attachments with payload templates, and HMAC signing support.
- Integration secrets store with `{{secret:name}}` injection for webhook headers; RBAC permissions for secrets and catalog admin.
- Frontend pages for catalog browse/order/admin, webhooks, and secrets; shared builders for variables, filters, and attach-integration.
- Shared `FieldTooltip` (portal, exclusive open, scroll dismiss, optional markdown) and markdown Edit/Preview tabs.
- `backend/tests/test_catalog.py` and `backend/tests/test_secrets.py`; catalog/webhook seed coverage in lab data.

### Changed

- Global button roles: solid primary for main actions, accent-outline secondary for sub-actions, danger-outline for Delete/Remove, solid danger for confirm/bulk CTAs.
- All deletes of persisted data open `ConfirmDialog` (no immediate mutate, no `window.confirm`).
- Native selects use a global custom chevron with right padding; form grids keep inputs aligned when tooltip labels are mixed with plain labels.
- Empty tables and section empties use centered `.empty-state` copy (`No {items} yet`); loading states use `.empty-state`.
- Tooltip elevation uses theme-aware `--of-tooltip-shadow` with a subtle primary tint.
- `frontend/STYLE.md` documents buttons, tooltips, empty states, selects, confirm dialogs, and an enforcement checklist.

## 2026-06-10 — Account-backed display preferences with themes and layout density

### Added

- `sys_user.preferences` JSONB column, `user_preferences` domain module, and `backend/tests/test_user_preferences.py`.
- `GET` / `PATCH` `/api/v1/settings/preferences`; `/api/v1/auth/me` now includes normalized preferences.
- Theme selector (dark, light, system) with a full light-mode token set in `global.css`.
- Layout density selector (comfortable, compact) driven by density CSS variables across the shell and detail views.
- Reusable segmented preference controls (`ColorSchemeSelector`, `LayoutDensitySelector`) in Settings and the user menu.

### Changed

- Display preferences (theme, layout density, sidebar collapse, local dates) persist to the signed-in user profile instead of browser `localStorage`.
- `UserPreferencesProvider` loads from `/auth/me` and saves via the preferences API; legacy `localStorage` values migrate once on first authenticated session.
- Preference controls ordered Theme → Layout → Local Dates in Settings and the user dropdown.

## 2026-06-10 — Local Dates preference and full CMDB class inheritance in the UI

### Added

- Browser-local **Local Dates** display preference (`raw` vs localized) in Settings and the user menu, with a live preview on the Preferences card.
- `UserPreferencesProvider` and `userPreferences` localStorage helpers in the frontend.
- `formatDisplayValue.ts` and `resolveInheritancePath.ts` utilities for date formatting and class path merging.
- `resolve_inheritance_path()` and export-path cache in the CMDB registry; hierarchy JSON imports register full `inheritance_path` for schema responses.
- `test_resolve_inheritance_path_prefers_export_when_registry_chain_is_flat` in `backend/tests/test_cmdb_classes.py`.

### Changed

- CMDB schema API and `ClassHierarchyPanel` merge registry, export, and record paths so registered classes show the complete inheritance chain (e.g. through `cmdb_ci_hardware` and `cmdb_ci_computer`).
- CI detail System section stacks Class and Inheritance in one grid column; the implied `cmdb` root is omitted from the hierarchy display.
- Detail fields, comments, and attachments respect the Local Dates preference for timestamp fields.

## 2026-06-10 — Register CMDB hierarchy exports fully and add hard lab re-seed

### Added

- `--hard` flag for lab seed (requires `--force`) to purge existing lab users, groups, CIs, tickets, and related records before re-seeding from scratch.
- `_purge_lab_data()` in `backend/app/seed/lab.py` — deletes lab data identified by `[LAB]` ticket prefix, `lab-` CI names, and known lab user/group names.
- `backend/tests/test_lab_seed.py` — validates `--hard` requires `--force` and lab identifier constants.
- `test_hierarchy_exports_define_full_inheritance_paths` and `test_ensure_class_updates_super_class_when_requested` in `backend/tests/test_cmdb_classes.py`.

### Changed

- CMDB hierarchy import upserts parent links via `ensure_class(..., update=True)` so JSON exports correct auto-registered classes that were previously stuck under `cmdb_ci`.
- Lab seed CLI runs `ensure_cmdb_class_metadata()` when `ensure_base` is enabled, matching normal backend startup.
- Lab CMDB CIs use `cmdb_ci_router` and `cmdb_ci_switch` to align with `docs/class-hierarchy/` JSON exports.
- Removed `cmdb_ci_win_server`, `cmdb_ci_ip_router`, and `cmdb_ci_ip_switch` from `LAB_CLASS_PARENTS` (now covered by hierarchy JSON); kept `cmdb_ci_ip_firewall` only.
- `docs/development.md` and bundled `docs/README.md` document `--force --hard` re-seed behavior.

### Fixed

- CMDB class registry no longer retains flat parent chains after hierarchy JSON is added to an existing database.

## 2026-06-09 — Class hierarchy for unregistered CMDB classes without UI noise

### Changed

- CMDB class schema API returns a fallback inheritance path with `registered: false` instead of 404 for unregistered classes.
- `ClassHierarchyPanel` always renders the hierarchy from the registry, record `sys_class_path`, or a fallback path; removed loading, registry-missing, and native/inherited field count messages.

### Added

- `fallback_inheritance_path()` in the CMDB registry for best-effort ancestry when a class is not registered.
- `test_fallback_inheritance_path_for_unregistered_class` in `backend/tests/test_cmdb_classes.py`.

## 2026-06-09 — Fix fresh database startup when cmdb_ci.other is absent

### Fixed

- Skip legacy `cmdb_ci.other` → `attributes` backfill when the column does not exist, so fresh Postgres volumes no longer abort the migration transaction and block backend startup on Quadlet and compose deployments.
- `backend/tests/test_startup_migrations.py` — unit tests for the column-existence guard.

## 2026-06-09 — CI detail sections, collapsible sidebar, and Quadlet startup fix

### Added

- Expandable configuration-item detail sections: System (with class hierarchy tree), General, Governance, Additional Properties, Attachments, and Comments.
- Sticky section navigation rail on the CI detail page with icon-only collapse; preference stored in `localStorage`.
- `ClassHierarchyPanel`, `ExpandableDetailSection`, and `DetailSectionNav` components; `getCmdbClassSchema` on the frontend API client.
- Collapsible full-height sidebar with logo branding, icon-only collapsed mode, and `localStorage` preference.

### Changed

- App shell layout: sidebar spans the full viewport height; the top navbar covers the main content column only.
- Attachments and Comments sections use the same expandable panel pattern as CI property sections.

### Fixed

- Configuration item detail header badge shows `sys_class_name` instead of status field values.
- Quadlet install starts Podman network and data-volume units before Postgres and application containers, preventing Postgres restart loops when `openflake-net` is missing.

## 2026-06-09 — CMDB class hierarchy with descendant queries and schema API

### Added

- CMDB class metadata tables (`cmdb_class`, `cmdb_class_field`) seeded at startup from JSON exports in `docs/class-hierarchy/`.
- Dedicated CMDB service layer (`backend/app/domain/cmdb/`) for class-aware CRUD, payload validation, and descendant query filters on Table and CMDB Instance APIs.
- Schema introspection endpoints: `GET /api/now/schema/cmdb/classes` and `GET /api/now/schema/cmdb/{class}`.
- `attributes` JSONB and `sys_class_path` on `cmdb_ci`; promoted columns for inventory fields; legacy `other` values migrated on startup when present.
- Auto-registration of unknown CI classes with `cmdb_ci` as the default parent and permissive field validation until a hierarchy export is added.
- `docs/cmdb-class-hierarchy.md` — class inheritance model, registered vs unregistered classes, and storage layout.
- `backend/tests/test_cmdb_classes.py` — hierarchy parsing, descendant filters, payload validation, and permissive unregistered-class writes.

### Changed

- Table and CMDB Instance APIs list parent classes with all registered descendants (e.g. `cmdb_ci_server` includes `cmdb_ci_linux_server`).
- `table_service` delegates `cmdb_ci` operations to the CMDB service; generic ITSM tables unchanged.
- Ansible inventory example uses `table: cmdb_ci_server` to demonstrate parent-class descendant queries against lab seed data.
- `docs/api-compatibility.md` and bundled `docs/README.md` document subclass table URLs and the schema API.

## 2026-06-09 — Store audit fields as usernames for ServiceNow API compatibility

### Changed

- `sys_created_by` and `sys_updated_by` now store usernames (for example `admin`) instead of sys_ids on all `TimestampMixin` tables, matching ServiceNow Table API behavior and enabling filters such as `sysparm_query=sys_created_by=admin`.
- Audit columns widened to `VARCHAR(128)`; startup migration alters column types and backfills existing rows from sys_id to username.
- Owner backfill resolves `owner` via `sys_user.user_name == sys_created_by` after audit username migration.
- Attachment uploads set audit fields from `auth.user_name`.
- Configuration item detail page shows audit fields as plain text rather than user-reference lookups.

### Added

- `backend/tests/test_audit_fields.py` — audit username resolution, create/update writes, and owner backfill behavior.
- Audit fields section in `docs/api-compatibility.md` and bundled `docs/README.md`.
- Active `sysparm_query: "sys_created_by=admin"` example in `docs/ansible-examples/inventory/now.yml`.

## 2026-06-09 — ServiceNow standard fields, Ansible inventory example, and idempotent seeding

### Added

- Standard ServiceNow fields on all supported Table API record types: shared task fields (`work_notes`, `comments`, `opened_at`, etc.) on ITSM tables; CMDB columns for Ansible inventory (`host_name`, `fqdn`, `os`, `vendor`, …); user, group, catalog, attachment, and role fields aligned with the `servicenow.itsm` collection.
- `backend/app/domain/schema_migrations.py` — incremental `ADD COLUMN IF NOT EXISTS` migrations applied at startup for new fields.
- `docs/ansible-examples/inventory/now.yml` — example `servicenow.itsm.now` dynamic inventory (defaults to `cmdb_ci_linux_server` for lab seed data).
- `backend/tests/test_standard_fields.py` — verifies new fields serialize in API responses and reference link resolution.

### Changed

- Lab seed is idempotent: `ensure_record` get-or-create by natural keys; `--force` fills gaps without duplicate-key errors; completion check requires both the Service Desk group and the `jsmith` user.
- Base `seed_data()` ensures reference rows (number sequences, CMDB rel types, std change template, catalog, OAuth client) even when the admin user already exists.
- Production backend image excludes `backend/app/seed/` via `.dockerignore` and setuptools `exclude`; removed `openflake-seed-lab` console entry (dev: `python -m app.seed.lab`).
- Configuration item detail page lists and edits the expanded CMDB field set; lab seed populates ansible-relevant CMDB attributes.
- Reference API links resolve `parent` per table (`sys_user_group` vs `cmdb_rel_ci`).

### Fixed

- Ansible dynamic inventory failed when configured CMDB columns were absent from Table API responses.

## 2026-06-08 — Fix attachment duplicates, orphans, and assigned-user access

### Fixed

- Duplicate attachment rows when the same file name was uploaded more than once to a record.
- Orphaned attachment files and DB rows left after parent record deletion, including when stored paths no longer matched on disk.
- Assigned users could view attachments on incidents but not upload or delete them.

### Changed

- Upload replaces an existing attachment with the same file name on the same record (matches Ansible idempotent overwrite behavior).
- File removal resolves storage paths and matches files by attachment sys_id prefix.
- Startup purges orphan attachment rows whose parent record is gone, then removes unreferenced files from the attachments directory.
- Table API delete of `sys_attachment` removes the file on disk, not just the metadata row.
- Attachment manage checks accept write or delete permission on the parent record.

### Added

- Test for replace-on-upload when a file name already exists.
- RBAC test granting write and comment to users assigned to a record.

## 2026-06-08 — Rename compatibility API module to flake with legacy path rewrite

### Changed

- Renamed `backend/app/api/snow/` to `backend/app/api/flake/` and updated all imports.
- Table, attachment, and CMDB instance routes now use `/api/flake/*` instead of `/api/now/*`; reference and download links follow the new prefix.

### Added

- `LegacyApiPathMiddleware` rewrites incoming `/api/now/*` requests to `/api/flake/*` on direct backend access (e.g. Ansible against `:8000`).
- Nginx rewrite rules in `deploy/nginx.conf`, `deploy/nginx.http.conf`, and `deploy/nginx.ssl.conf` map `/api/now/*` to `/api/flake/*` so the `servicenow.itsm` collection keeps working without code changes.

## 2026-06-08 — Add record attachments UI with preview and cascading delete

### Added

- Attachments section on incident, problem, change, and configuration item detail pages: count badge, file list, upload, per-file delete, and inline preview for images, PDFs, text, audio, and video.
- UI API routes for listing, uploading, downloading, and deleting attachments under `/api/v1/records/{resource}/{sys_id}/attachments`.
- Cascading attachment cleanup when a parent record is deleted — removes both `sys_attachment` rows and files on disk.
- `backend/tests/test_attachments.py` for shared attachment delete helpers.

### Changed

- Default `ATTACHMENTS_PATH` for local dev is `backend/data/attachments` (container deploys still use `/data/attachments` via env).
- Relative attachment paths resolve against the backend root; the attachments directory is created at startup.

### Fixed

- Attachment upload returned 500 on local macOS when the default `/data/attachments` path was missing or read-only.

## 2026-06-08 — Fix nginx API proxy 404 with variable upstream

### Fixed

- Frontend nginx returned FastAPI 404 for `/api/*` and `/health/*` when proxying through `$backend_host` because variable `proxy_pass` ignored the configured URI prefix; requests reached the backend on the wrong path while direct `:8000` access worked.

### Changed

- Podman nginx HTTP and SSL templates pass `$request_uri` to the backend upstream so deferred DNS resolution and correct path forwarding work together.

## 2026-06-07 — Add podman-update-scripts for install helper refresh

### Added

- `scripts/podman-update-scripts.sh` — downloads updated install helpers into `~/.local/share/openflake` from a configurable git ref (default `main`) without changing `.env` secrets or container images.
- `--deploy` flag runs `openflake-quadlets.sh deploy` after update on Quadlet installs; script docs at `scripts/docs/podman-update-scripts.md`.

### Changed

- `podman-install.sh` stages `podman-update-scripts.sh` on install and prints a refresh command in post-install output.
- Install and script docs describe updating helpers separately from image upgrades.

## 2026-06-07 — Add record delete, list filtering, and table UI polish

### Added

- Record delete on detail views (RBAC-gated via `_permissions.delete`) with confirmation dialog and redirect to the list.
- Bulk delete on list views: checkbox column, header select-all for deletable rows, and confirmed multi-record delete.
- Column filter on list views: choose a table column, then search with case-insensitive contains matching (state matches labels and raw values).
- Shared UI components: `ConfirmDialog`, `Portal`, `RecordDeleteButton`, `RecordDetailHeaderActions`, and `EmptyValue` for consistent empty placeholders.

### Changed

- Share popover renders as a centered modal via `document.body` portal so it is not clipped by the sticky navbar `backdrop-filter`.
- Delete confirmation dialog uses the same portal pattern for correct viewport centering.
- Table header rows use a purple gradient theme across all tables.
- Empty state and priority fields show a muted em dash instead of a purple state badge when unset.
- Configuration Items list labels the first column "Name" and filters across `name` and `number`.
- Filter column select uses a custom chevron with proper right padding.

## 2026-06-07 — Improve attachment upload API and Ansible examples

### Added

- Attachment upload responses include a SHA-256 `hash` field; new uploads store the hash in `other`.
- Raw-body attachment upload via query parameters (`table_name`, `table_sys_id`, optional `file_name`, `content_type`) for non-multipart clients.

### Changed

- Attachment upload endpoint accepts both `multipart/form-data` and raw request bodies through a shared parser and save path.
- `docs/ansible-examples/attachment_upload.yml` uses the `attachments` list parameter and asserts on `attachment.records`.
- `docs/ansible-examples/sys_user_lookup.yml` asserts on `user_info.record` and checks `active`.

## 2026-06-07 — Fix lab seed --env-file database targeting

### Fixed

- `openflake-seed-lab --env-file` loaded the chosen env file but migrations, base seed, and lab seed still used the default localhost database because `startup.py` and `lab.py` held stale `engine` and `async_session_factory` references after `configure_database()` reassigned them in `app.db`.
- `--env-file backend/openflake.env` failed from the repo root because relative paths were always resolved under `backend/`, producing `backend/backend/openflake.env`.

### Changed

- `startup.py` and `lab.py` read `db.engine` and `db.async_session_factory` from the `app.db` module so reconfiguration applies to all seed steps.
- `resolve_env_file()` tries cwd-relative paths first, then falls back to `backend/`.

### Added

- `backend/tests/test_config.py` covers env file path resolution and database reconfiguration.

## 2026-06-07 — Fix Quadlet deploy to apply health check updates

### Fixed

- Postgres and frontend stayed `(unhealthy)` with stale `/usr/bin/pg_isready` after health check fixes because `deploy` skipped `generate` when quadlets already existed and `restart` reused existing containers without recreating them.

### Changed

- `deploy` always regenerates quadlets and recreates running containers; `stop` and `restart-apps` remove containers before start so updated health checks take effect.
- Generated quadlet health checks are validated before copy; stale running health checks are reported after start.

## 2026-06-07 — Fix Quadlet SSL frontend and Postgres health checks

### Fixed

- Frontend Quadlet stayed `(unhealthy)` with SSL enabled because `wget` on port 8080 followed a redirect to host port 8443, which is not bound inside the container (nginx listens on 443).
- Postgres Quadlet health check arguments were not reliably passed to Podman without `CMD-SHELL`.

### Changed

- SSL frontend Quadlet health check probes `127.0.0.1:443` with `nc` (matching Compose); HTTP-only installs use `CMD-SHELL wget`.
- Postgres Quadlet uses `CMD-SHELL /usr/local/bin/pg_isready -U openflake -d openflake` with a 30s start period.

## 2026-06-07 — Fix Quadlet Postgres false unhealthy status

### Fixed

- Postgres Quadlet reported `(unhealthy)` while the database was running because the health check used `/usr/bin/pg_isready`, which does not exist in `postgres:16-alpine` (`/usr/local/bin/pg_isready`).

### Changed

- Postgres Quadlet health check uses `/usr/local/bin/pg_isready -U openflake -d openflake -h 127.0.0.1`.

## 2026-06-07 — Fix Quadlet frontend crash loop and backend DNS

### Fixed

- Frontend systemd unit hit `Start request repeated too quickly` when nginx exited during config test; the backend Quadlet had no `NetworkAlias=backend`, so nginx could not resolve the Compose-style `backend` hostname on the Podman network.
- nginx failed startup when the backend was not yet resolvable because upstream hostnames were resolved at config load time.

### Changed

- Backend Quadlet sets `NetworkAlias=backend`; frontend unit disables systemd start rate limiting and adds `RestartSec`.
- nginx HTTP/SSL configs defer backend DNS resolution via `resolver` and variable `proxy_pass`; entrypoint injects Podman DNS from `resolv.conf`.
- `openflake-quadlets.sh` clears a failed frontend unit before start and prints container logs on failure.

## 2026-06-07 — Fix Quadlet systemd path corruption from rootless check

### Fixed

- Quadlet deploy failed with `true /home/.../.config/containers/systemd not a valid file path` and `No files parsed from []` because `podman_is_rootless()` used `grep -Fx true`, which printed `true` into `$(quadlet_systemd_dir)` command substitutions.

### Changed

- `podman_is_rootless()` in `openflake-quadlets.sh` and `podman-install.sh` uses quiet `grep -Fxq true`.
- `openflake-quadlets.sh` logs quadlet copy destination and file count; unit presence checks use `systemctl show` `LoadState` instead of `systemctl cat`.

## 2026-06-07 — Fix Quadlet deploy copy to systemd search path

### Fixed

- Quadlet generator saw an empty unit list (`No files parsed from []`) because `podman quadlet install` skipped copying files into `~/.config/containers/systemd/`.

### Changed

- `openflake-quadlets.sh` always copies generated quadlets into the systemd search path, verifies `.container` files are present, then reloads; generator dry-run diagnostics list source and destination directories.

## 2026-06-07 — Fix Quadlet frontend startup ordering

### Fixed

- Frontend container did not stay running when all Quadlet services were started together; nginx resolves the backend host at startup and exits if the API is not ready yet.

### Changed

- `openflake-quadlets.sh` starts postgres, then backend, waits for `/health/ready`, then starts frontend; upgrade restarts follow the same order.
- Frontend Quadlet health check simplified to wget on port 8080; hard `Requires=` dependencies replaced with ordered `After=` / `Wants=`.

## 2026-06-07 — Fix Quadlet systemd deploy and unit generation

### Fixed

- Install failed with `Unit openflake-postgres.service does not exist` because `systemctl enable` was used on transient Quadlet-generated units (boot persistence comes from `[Install]` at `daemon-reload`).

### Changed

- `openflake-quadlets.sh` uses `podman quadlet install` when available, validates generated units before start, and runs generator dry-run diagnostics on failure.
- Quadlet postgres `Exec` and frontend SSL health-check quoting corrected; volume `WantedBy` respects rootful vs rootless targets.

## 2026-06-07 — Specify Git branch for podman-install downloads

### Added

- `--branch` / `--ref` and `OPENFLAKE_BRANCH` select the GitHub ref for install file downloads (`OPENFLAKE_VERSION` remains a deprecated alias).

### Changed

- GitHub raw URL is resolved after CLI parsing so branch flags take effect; install records `OPENFLAKE_GITHUB_REF` in `.env` and logs the ref during download.

## 2026-06-07 — Prefer local install files in podman-install

### Fixed

- Install failed with curl 404 when Quadlet helper scripts were not yet on the default `main` Git ref.

### Changed

- `podman-install.sh` copies bundled files from the script directory or repo checkout before downloading from GitHub; download failures suggest `OPENFLAKE_VERSION` or running from a checkout with `scripts/` and `deploy/` present.

## 2026-06-07 — Podman Quadlets for RHEL start on boot

### Added

- `scripts/openflake-quadlets.sh` — generates network, volume, and container Quadlets; supports install, pull, deploy, and stack lifecycle commands.
- `scripts/openflake-stack.sh` — ordered Compose start/stop for macOS and `--no-systemd` installs.

### Changed

- `podman-install.sh` defaults to Podman Quadlets on Linux (`OPENFLAKE_ENABLE_SYSTEMD`, `--enable-systemd` / `--no-systemd`); Compose remains for `--no-systemd` and non-Linux hosts.
- `podman-upgrade.sh` detects Quadlet installs (`OPENFLAKE_DEPLOY_METHOD=quadlet`) and redeploys backend/frontend via `restart-apps` without restarting Postgres.
- RHEL and install docs describe Quadlet units, user lingering, and `openflake-quadlets.sh` management.

## 2026-06-06 — Lab seed env file and migration order

### Added

- `openflake-seed-lab --env-file` loads a chosen env file (default `backend/local.env`); `backend/local.env.example` documents local settings.

### Fixed

- Lab seed runs migrations before checking whether lab data exists (avoids `sys_user_group` does not exist on empty databases).

### Changed

- `configure_runtime()` wires the DB engine and startup settings from the selected env file for remote or alternate targets.

## 2026-06-06 — SELinux label for pg_hba.conf bind mount

### Fixed

- Postgres could not load bind-mounted `pg_hba.conf` on SELinux hosts despite mode `644`; mount now uses `:Z` so the container can read the file.

### Changed

- Dev and registry compose and `ensure-postgres.sh` `podman run` fallback mount `pg_hba.conf` as `:ro,Z`.

## 2026-06-06 — Bind-mount deploy/pg_hba.conf for Postgres client access

### Added

- `deploy/pg_hba.conf` — loopback, container bridge (`10.0.0.0/8`, `172.16.0.0/12`), and common LAN subnets for the `openflake` user.

### Changed

- Dev and registry compose bind-mount `pg_hba.conf` and set `hba_file` / `listen_addresses` (replaces inline shell copy at container start).
- HBA file moved from `deploy/postgres/pg_hba.conf` to `deploy/pg_hba.conf`; `podman-install.sh` downloads it beside the compose files.
- `ensure-postgres.sh` `podman run` fallback matches compose HBA settings.
- `podman-upgrade.sh` requires `pg_hba.conf` in the install directory.

## 2026-06-06 — Inline Postgres HBA startup for rootless Podman

### Fixed

- Bind-mounted `docker-entrypoint.sh` also fails with permission denied under rootless Podman; compose and `ensure-postgres.sh` copy `pg_hba.conf` via inline shell instead of a mounted script.

### Changed

- `podman-install.sh` no longer downloads `postgres/docker-entrypoint.sh`; only `pg_hba.conf` is shipped to the install directory.

## 2026-06-06 — Fix Postgres pg_hba permission denied under rootless Podman

### Fixed

- Postgres entrypoint wrapper copies mounted `pg_hba.conf` into the data volume as `postgres:postgres` before startup (fixes `could not load /etc/postgresql/pg_hba.conf: Permission denied` when the bind mount is not readable by the container user).
- `podman-install.sh` downloads `postgres/pg_hba.conf` and `postgres/docker-entrypoint.sh` into the install directory (registry compose referenced them but install did not ship them).

### Changed

- Dev and registry compose, plus `ensure-postgres.sh` fallback `podman run`, mount HBA at `/etc/postgresql/pg_hba.conf.ro` and use `deploy/postgres/docker-entrypoint.sh` instead of `hba_file` on the bind mount.

## 2026-06-06 — Fix Podman upgrade backend recreation

### Fixed

- `podman-upgrade.sh` removes frontend before backend (compose `depends_on` blocks Podman from replacing backend while dependents exist), then recreates each service with `compose up --no-deps` instead of `--force-recreate`.

## 2026-06-06 — Restrict PostgreSQL client access to local subnets

### Added

- `deploy/postgres/pg_hba.conf` allowing loopback and RFC 1918 private subnets only (no catch-all public access).

### Changed

- Podman compose postgres service mounts `pg_hba.conf` and sets `hba_file` in dev and registry stacks.
- `ensure-postgres.sh` fallback `podman run` uses the same config; docs note container recreation to apply restrictions.

## 2026-06-06 — Tighten .dockerignore for container builds

### Changed

- Exclude docs, scripts (with exceptions for dev helper scripts), `.vscode`, `.github`, markdown files, and `.ansible` from the build context to shrink image build scope.

## 2026-06-05 — Fix rootless TLS permissions and backend SSL healthchecks

### Fixed

- Shared TLS readability hints explain rootless Podman needs host-readable cert files (mode `600` root keys), not only `container_file_t`; install and upgrade scripts fail early with `chmod 644` guidance.
- Backend healthcheck probes HTTPS when SSL is enabled (`OPENFLAKE_SSL_REQUIRED` or mounted certs), uses probe timeouts, and registry/SSL compose use `/app/backend-healthcheck.sh` (fixes HTTP probes hanging against TLS-only port 8000).
- SSL compose backend healthcheck sets a 90s start period for migrations; upgrade script polls `https://localhost:8000/health/ready` when SSL compose is active.

## 2026-06-05 — Fix backend TLS startup for Podman SSL deploy

### Fixed

- Backend entrypoint runs as root, copies mounted TLS files into `/run/openflake/certs` with `openflake`-owned permissions, and starts uvicorn via `gosu` (fixes exit when host keys are root-only or unreadable by uid 1001).
- SSL compose keeps the attachments volume when overriding backend volumes.
- Install and upgrade scripts validate certificate files on the `OPENFLAKE_SSL_BACKEND_MOUNT` host path before compose up; backend entrypoint lists mount directory contents when `OPENFLAKE_SSL_REQUIRED` is set but certs are missing.

## 2026-06-05 — Fix Podman SSL nginx startup and healthchecks

### Fixed

- SSL compose sets `OPENFLAKE_SSL_REQUIRED` and validates readable certificate files before nginx/backend start (avoids HTTP-only fallback while host port 8443 maps to closed container 443).
- nginx HTTP redirect includes `OPENFLAKE_HTTPS_PORT`; frontend healthcheck uses `nc` on port 443 instead of wget with unsupported certificate flags.

## 2026-06-05 — Rootless Podman ports for registry install

### Changed

- HTTPS publishes on host port `8443` by default (`OPENFLAKE_HTTPS_PORT` maps to nginx 443 in the container); install script derives `BASE_URL` and CORS with the host port.
- Registry compose no longer publishes PostgreSQL on the host (internal network only).

## 2026-06-05 — Remove automatic SELinux relabeling from Podman mounts

### Changed

- Install and upgrade scripts use read-only TLS mounts (`:ro`) and plain attachment bind mounts without `:z` or `:Z`; removed Let's Encrypt path rejection tied to relabel failures.

## 2026-06-05 — Reject Let's Encrypt paths for Podman TLS mounts

### Fixed

- Install and upgrade scripts reject `OPENFLAKE_SSL_DIR` under `/etc/letsencrypt/` and keep `:ro,z` SELinux relabeling on supported paths; copy certificates to e.g. `/etc/ssl/openflake` instead (fixes Podman `lsetxattr ... operation not permitted`).

## 2026-06-05 — Export compose env for podman-compose SSL volume mounts

### Fixed

- Install and upgrade scripts export `.env` before compose and validate `OPENFLAKE_SSL_*_MOUNT` so `podman-compose` resolves SSL volume paths (fixes empty certificate mounts and "container directory cannot be empty").

## 2026-06-05 — Precompute SSL volume mounts for podman-compose

### Fixed

- SSL compose uses `OPENFLAKE_SSL_BACKEND_MOUNT` and `OPENFLAKE_SSL_FRONTEND_MOUNT` from `.env` instead of inline `${OPENFLAKE_SSL_DIR:-...}` substitution; install and upgrade scripts write or backfill these so certificate paths no longer get a stray `}` on `podman-compose`.

## 2026-06-05 — Fix Podman Compose SSL directory mount parsing

### Fixed

- Replace nested `${OPENFLAKE_SSL_DIR:-${OPENFLAKE_CERT_DIR:-...}}` in SSL compose with `${OPENFLAKE_SSL_DIR:-./certs}` so `podman-compose` no longer appends a stray `}` to certificate paths (fixes `statfs ...}` and backend/frontend failing to start).

## 2026-06-05 — Optional openflake.env config for Podman install and upgrade

### Added

- `podman-install.sh` and `podman-upgrade.sh` source an adjacent `openflake.env` before CLI flags and environment variables.
- `deploy/openflake.env.example` template for install and upgrade settings.

## 2026-06-05 — Fix Podman Compose attachment volume mount parsing

### Fixed

- Replace unsupported `${VAR:+:Z}` Compose expansion with `OPENFLAKE_ATTACHMENTS_MOUNT`; install script writes the full mount spec (including `:Z` on SELinux) so `podman-compose` pull/up no longer fails with `could not parse mount`.

## 2026-06-05 — SELinux volume relabeling for Podman

### Added

- Optional `OPENFLAKE_ATTACHMENTS_DIR` host bind mount for backend attachment storage; Compose appends `:Z` on SELinux systems when set.
- Install script `--attachments-dir` / `OPENFLAKE_ATTACHMENTS_DIR` passthrough to deployment `.env`.

### Changed

- SSL compose certificate mounts use `:ro,z` (shared read-only label) so nginx and the backend can mount the same TLS directory on RHEL/Fedora.

## 2026-06-05 — Backend TLS certificate support

### Added

- Backend container entrypoint enables HTTPS on port 8000 when TLS files are mounted at `/etc/openflake/certs` (same `OPENFLAKE_SSL_DIR`, `OPENFLAKE_SSL_CERT`, and `OPENFLAKE_SSL_KEY` as nginx).
- SSL-aware backend healthcheck and Podman SSL compose override mounts certificates into the backend service.

### Changed

- nginx HTTPS config proxies to the backend over TLS when the SSL stack is active (`proxy_ssl_verify off` for internal mesh traffic).

## 2026-06-05 — Fix frontend multi-arch container builds

### Fixed

- Frontend image build uses `$BUILDPLATFORM` for the Node builder stage so esbuild runs natively when cross-publishing from Apple Silicon (avoids QEMU `write EPIPE` failures).
- Added `.dockerignore` to exclude host `node_modules` and dev artifacts from the build context; frontend builder uses `npm ci`.

## 2026-06-05 — Correct default Quay registry path

### Changed

- Default image registry updated from `quay.io/zjleblanc` to `quay.io/zleblanc` across compose files, install/publish scripts, CI workflow, and docs.

## 2026-06-05 — Configurable TLS certificate paths

### Changed

- TLS mount directory renamed to `OPENFLAKE_SSL_DIR` (with `OPENFLAKE_CERT_DIR` still accepted as a deprecated alias).
- Certificate and key filenames are configurable via `OPENFLAKE_SSL_CERT` and `OPENFLAKE_SSL_KEY` (defaults: `fullchain.pem`, `privkey.pem`).
- nginx SSL entrypoint resolves cert/key paths from environment variables at container start.

## 2026-06-05 — Multi-arch image publish and release tagging

### Added

- Release and image tagging guide (`docs/release-tagging.md`) for stable, pre-release, and dev tags, including when Quay `latest` is updated.
- Scripts index (`scripts/README.md`) and per-script reference docs under `scripts/docs/`.

### Changed

- `publish-images.sh` builds multi-arch manifests (`linux/amd64`, `linux/arm64`) by default; adds `--single-arch`, `--platforms`, and `OPENFLAKE_PLATFORMS`.
- GitHub Actions publish workflow uses Buildx and QEMU for multi-arch builds; updates `latest` only for stable semver tags (`vMAJOR.MINOR.PATCH`).
- README links to scripts docs and release tagging guide; documents multi-arch publish and host-native `--single-arch` builds.

## 2026-06-05 — Quay registry install and upgrade for Podman

### Added

- Registry-based Podman compose (`deploy/podman-compose.registry.yaml`) pulling `quay.io/zleblanc/openflake-backend` and `openflake-frontend` images.
- Deployment env template (`deploy/.env.example`) for registry URL, image tag, TLS cert path, and production secrets.
- Install script (`scripts/podman-install.sh`) for one-line Quay pull-and-run with BYO certificates or HTTP-only mode.
- Upgrade script (`scripts/podman-upgrade.sh`) to pull new images, recreate backend then frontend, wait for migrations, and optionally `pg_dump` backup.
- Image publish script (`scripts/publish-images.sh`) and GitHub Actions workflow (`.github/workflows/publish-images.yml`) to push tagged releases to Quay.io.

### Changed

- Podman SSL compose override uses env-driven `OPENFLAKE_CERT_DIR`, `OPENFLAKE_BASE_URL`, and `OPENFLAKE_CORS_ORIGINS` (defaults preserve local dev behavior).
- README documents Quay install, upgrade, rollback, maintainer publish workflow, and RHEL VM sizing for single-host Podman deployments.

## 2026-06-05 — SSL / HTTPS support

### Added

- Self-signed certificate generator (`scripts/generate-dev-certs.sh`) and `deploy/certs/` mount path for production certificates.
- nginx TLS termination with conditional SSL entrypoint: HTTPS on port 443 when certs are mounted, HTTP-only fallback on port 8080.
- Podman SSL compose override (`deploy/podman-compose.ssl.yaml`) for HTTPS without changing the default HTTP quick start.
- Kubernetes Ingress, frontend Service, and TLS secret example manifests.
- Vite HTTPS dev mode (`npm run dev:https`) via `@vitejs/plugin-basic-ssl`.
- Backend `ProxyHeadersMiddleware` and `TRUSTED_PROXIES` setting for reverse-proxy `X-Forwarded-Proto` support.

### Changed

- README documents SSL setup for Podman, Kubernetes, local dev, and Ansible.

## 2026-06-05 — Sticky navbar, login redirect, and debug teardown

### Added

- Sticky glass top navbar with breadcrumbs, status badges, page actions, and a top-right user profile menu (sign out in dropdown).
- `PageHeaderContext`, `TopNavbar`, and `usePageHeader` so pages register navbar breadcrumbs, badges, and actions without per-page headers.
- `scripts/stop-backend.sh` and a VS Code Stop Backend Server post-debug task to tear down uvicorn after launch sessions end.

### Changed

- Replaced per-page `<h1>` headers and `DetailPageHeader` with the centralized sticky navbar; sidebar sign-out footer removed.
- Navbar sits inside the scrolling content area so page content blurs through the translucent backdrop while scrolling.
- Record and CI status badges render after breadcrumbs; share and create actions stay on the right.
- VS Code backend launch configs use `killBehavior: forceful` and `postDebugTask` for reliable process cleanup.
- Updated OpenFlake logo assets; removed unused `logo.svg`.

### Fixed

- Drop `WWW-Authenticate: Basic` on 401 responses so the SPA redirects to `/login` instead of opening the native browser auth dialog.
- `usePageHeader` infinite update loops from effect cleanup and unstable breadcrumb references.

## 2026-06-05 — Record-level RBAC and inline detail editing

### Added

- Record-level RBAC with ownership, owner groups, platform roles, per-record view/comment grants, and comments on business records.
- `SysRole`, `SysGroupRole`, `RecordAccessGrant`, and `SysComment` models with startup backfill and admin role seed.
- RBAC enforcement in the table service for create/list/get/update/delete across UI and Table API routes.
- `/api/v1/auth/me`, record grant CRUD, and comment list/create endpoints.
- `test_rbac.py` coverage and README RBAC documentation.
- Frontend `AuthContext`, permission-gated navigation and forms, share popover (ownership, grants, your access), and comments section.
- Shared detail field controls: grouped read-only fields with lock indicators, header toggle switch, and dirty-state save button.
- VS Code backend debug configurations, `start-backend.sh` task, and `debugpy` dev dependency.

### Changed

- Record and CI detail pages use inline editing in a single section; read-only fields grouped above editable fields with a divider.
- CI detail page keeps additional properties and RBAC fields out of the main grid; system properties controlled by a header toggle and merged into the read-only group.
- `assigned_to` and audit user references resolve to display names on the CI detail page.
- Save Changes stays disabled until the form has pending edits.
- VS Code launch/tasks reworked so backend debugging starts reliably without preLaunchTask loops.

### Fixed

- CI detail page crash from missing `EDITABLE_FIELD_KEYS` constant.
- Comments section icon not rendering on detail pages.

## 2026-06-05

### Added

- Table API support for CMDB subclass tables (e.g. `cmdb_ci_server`) so the `servicenow.itsm.configuration_item` Ansible module works against OpenFlake.
- Attachment list endpoint (`GET /api/now/attachment`) required for idempotent Ansible CI updates.
- Dedicated configuration item detail page showing all standard fields, collapsible system metadata, and editable additional properties with add-key/value support.
- Snake_case validation for additional property keys on the API (422) and in the CI editor.
- Top-right toast banner for save success and error feedback on the CI detail page.
- Sidebar navigation icons for Dashboard, Incidents, Problems, Changes, Configuration Items, Users & Groups, Settings, and Sign out.
- Accent-colored detail sections with icons on record and configuration item detail pages.
- Breadcrumb navigation and sticky translucent detail page headers on record and CI detail views.

### Changed

- App shell uses a fixed viewport layout so the sidebar and sign-out button stay visible while only the main content area scrolls.
- Detail view back links replaced with breadcrumbs; detail headers pin flush to the top with a glass backdrop as content scrolls underneath.
- CI updates merge `other` JSON payloads into existing stored properties instead of replacing the whole object.
- Ansible `configuration_item.yml` smoke test assertion now matches the CI name created by the playbook.
