# Contributing

Thanks for considering a contribution to OpenFlake. Bug reports, documentation fixes, tests, compatibility improvements, and questions all help. People run OpenFlake from pinned Quay image tags (see [Release tagging](docs/release-tagging.md)), and `main` stays something a consumer can build from source. Contributions are under the [Apache License 2.0](LICENSE).

## Ways to help

Small fixes — typos, clear bugs, missing tests, or doc gaps — are welcome without a design discussion. Larger work starts with a GitHub issue so maintainers can agree on scope before code lands.

## Talk with maintainers

Use [GitHub issues](https://github.com/open-flake/open-flake/issues) for bugs, feature ideas, and questions. Prefer one topic per issue.

Open an issue **before** changing the public API, supported tables, authentication, schema or upgrade behavior, or deployment. A typo or an obvious bug can go straight to a pull request.

When filing an issue:

- **Bug** — what you expected, what happened, steps to reproduce, version or image tag, and relevant logs (no secrets).
- **Feature** — the problem you are solving, who it helps, and any compatibility or upgrade impact.
- **Question** — what you already tried and which docs you checked.

Do not paste passwords, tokens, API keys, or customer data. For a suspected vulnerability, keep the report minimal so maintainers can move the discussion private.

## Set up

```bash
make setup
make dev
```

`make setup` installs Python and Node dependencies and enables pre-commit hooks. `make dev` prepares the local venv, `backend/.env`, and PostgreSQL. Full details — running the API and UI, lab seed data, and Make targets — are in [Development](docs/development.md).

## Pre-commit

Hooks install with `make setup` (file hooks and `commit-msg`; see [`.pre-commit-config.yaml`](.pre-commit-config.yaml)). Every commit runs:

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

## Tests

```bash
make test     # backend pytest
make lint     # Ruff, mypy, ESLint, tsc
```

Behavior changes need a backend test under `backend/tests/`. The frontend has lint and TypeScript checks (`npm run lint`, `npm run typecheck`); verify UI changes by running the dev servers (see [Development](docs/development.md)).

## Documentation

When behavior changes:

1. Update the topic file in `docs/` **and** the matching bundled section in [docs/README.md](docs/README.md) (demote headings one level; turn in-bundle cross-links into `#anchor` links).
2. Update `scripts/docs/` and [scripts/README.md](scripts/README.md) when a helper script changes.
3. Add a [CHANGELOG.md](CHANGELOG.md) entry for user-visible changes.
4. Update [API compatibility](docs/api-compatibility.md) when the public API or supported tables change.

Do not link gitignored paths (for example real `.env` files or generated certs). Prefer `*.env.example` and tracked guides.

## Architecture Decision Records

Write an [ADR](docs/adr/README.md) when a decision is hard to reverse or changes what a released install can rely on. Skip ADRs for bugfixes and behavior-preserving refactors.

1. Discuss the decision in a GitHub issue.
2. Copy [docs/adr/0000-template.md](docs/adr/0000-template.md), number the next file, and set status to `Proposed`.
3. Land the ADR with the related pull request; maintainers mark it `Accepted` when merged.
4. Never rewrite an accepted ADR — add a new one that supersedes it and update the old status.

## Pull requests

Keep pull requests small and focused on one purpose. Use a Conventional Commits subject and link the related issue (`#123`). Screenshots and short videos that demo UI or workflow changes are encouraged — they speed up review.

Before requesting review:

- [ ] Pre-commit / `make check` and `make lint` pass
- [ ] Backend tests cover behavior changes (`make test`)
- [ ] Docs and changelog updated when user-visible
- [ ] API or upgrade impact called out
- [ ] ADR included when the change is hard to reverse
- [ ] Screenshots or a short video attached when the change is visible in the UI or a user workflow

Maintainers review before merge. Contributors do not cut release tags or publish Quay images — that stays with maintainers (see [Release tagging](docs/release-tagging.md)).

## See also

- [Development](docs/development.md) — local setup, pre-commit, lab seed, and tests
- [Architecture Decision Records](docs/adr/README.md) — decision log and template
- [Release tagging](docs/release-tagging.md) — git and Quay image tags
