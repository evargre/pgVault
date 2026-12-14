# PgVault

**PgVault** is a self-hosted PostgreSQL backup operations console. It schedules `pg_dump` jobs, streams archives directly to local or S3-compatible storage, tracks daily coverage, and gives operators a clear path from backup to restore.

---
<img width="1909" height="895" alt="Screenshot_1" src="https://github.com/user-attachments/assets/1d4a21e9-5312-4618-b64f-34efada7045f" />
<img width="1911" height="896" alt="Screenshot_2" src="https://github.com/user-attachments/assets/51fa1a5d-5c6c-4226-b655-c5ab739fc482" />
<img width="1905" height="900" alt="Screenshot_3" src="https://github.com/user-attachments/assets/9bca3203-93c5-49e7-852c-342952d15bb2" />
<img width="1912" height="904" alt="Screenshot_4" src="https://github.com/user-attachments/assets/d84701c0-e75d-4078-b3bc-ff3e80958393" />
<img width="1915" height="897" alt="Screenshot_5" src="https://github.com/user-attachments/assets/1d2b84d4-bbdc-4edd-93ad-8dc4f4034be3" />


## Why use PgVault?

PgVault is aimed at **production operators** who want comprehensive control, detailed visibility, and streamlined recovery without needing to configure or run a separate monitoring stack.

### Key capabilities and features:

*   **Core Focus:** Designed for tracking daily backup coverage, execution visibility, and controlled recovery workflows.
*   **Backup Pipeline:** **Direct-to-storage streaming** — transfers dumps straight to destinations without `/tmp` staging, computing the SHA-256 fingerprint on the fly during the stream.
*   **Execution Monitoring:** Provides **live progress** tracking (displays the current phase + approximate completion percentage) along with controls to **stop running backups** immediately.
*   **Data Integrity:** Automatically generates a **SHA-256 fingerprint** and maintains a verification status for every single execution.
*   **Operational Dashboard:** Complete view of **daily coverage**, pending database tasks, capacity metrics, and a 14-day performance history.
*   **Notifications & Alerts:** Integrates webhooks and **SMTP email** alerts (supporting STARTTLS/TLS). Delivers warnings for health checks, success/failure logs, **daily tasks completed**, and **expected backups missing**.
*   **Flexible Destinations:** Supports backups to local volumes, S3-compatible endpoints, and **local server paths** (e.g., `/local-storage`).
*   **Access Control & Security:** Features a dedicated management UI to support **multiple administrators**, safeguards secrets via PGP encryption, and includes **optional TOTP 2FA**.
*   **Bulk Operations:** Quickly activate/deactivate, run, retry, or modify schedules and retention policies across multiple tasks at once.
*   **Organization:** Assign **tags / groups** to tasks to keep large database environments structured.
*   **Recovery:** Offers standard archive downloading alongside a **guided restore wizard**.
*   **Metrics Export:** Exposes a **Prometheus** endpoint natively at `/api/v1/metrics`.
*   **Localization:** Built-in support for **8 languages** (EN, CA, ES, FR, IT, PT, RU, ZH).
*   **Compatibility:** Fully supports PostgreSQL versions **13 through 18**.

---

## Features

- Scheduled and on-demand PostgreSQL backups (`pg_dump`).
- Remote file copies over **SFTP** (Linux or Windows with OpenSSH Server), alone or combined with a PostgreSQL dump in the same backup task.
- PostgreSQL **13 through 18**.
- **Local filesystem** and **S3-compatible** destinations.
- Multi-database task creation and **bulk task administration**.
- Live execution progress and per-execution **stop** controls.
- SHA-256 fingerprints calculated while streaming to storage.
- Daily coverage, pending-database and capacity dashboards.
- Restore, download, and **guided restore** workflows.
- SMTP and webhook notifications.
- Multiple administrators and optional **TOTP two-factor authentication**.
- Dark mode and responsive UI.

---

## Quick start (Docker Compose)

The repository includes a ready-to-use stack in [`docker-compose.example.yml`](docker-compose.example.yml): **PgVault**, **PostgreSQL** (metadata) and **MinIO** (S3-compatible storage for testing).

```bash
git clone https://github.com/evargre/pgVault.git
cd pgvault

cp docker-compose.example.yml docker-compose.yml
cp .env.example .env
```

Edit `.env` and set at minimum:

```bash
PGVAULT_ENCRYPTION_KEY="your-long-random-secret-here"
```

Then start the stack:

```bash
docker compose up -d --build
```

Open **http://localhost:8085**. On first visit you will be redirected to **Create first user** — that step creates the initial administrator account.

### What happens on first boot

You do **not** need to ship or restore any database files with the repository. Each installation creates its own metadata database automatically:

1. The **PostgreSQL** container initialises an empty database (Docker volume `pgvault_metadata`).
2. When **PgVault** starts, it runs **`goose up`** (all migrations in `internal/database/migrations/`) and then launches the web app.
3. The UI prompts for the **first administrator** when no users exist yet.

After that, configure databases to back up, destinations, and backup tasks from the dashboard.

### Optional: configure MinIO as an S3 destination

The example stack exposes the MinIO console at **http://localhost:9001**. Create a bucket, then in PgVault add a destination with:

- **Endpoint:** `http://minio:9000` (from inside Docker; use your host/IP if configuring differently)
- **Access key / secret key:** values from `MINIO_ROOT_USER` / `MINIO_ROOT_PASSWORD` in `.env` (defaults are in [`docker-compose.example.yml`](docker-compose.example.yml))

### Reset administrator password

```bash
docker exec -it pgvault_app change-password
```

---

## What is stored where

| Storage | Contents | Shipped in repo? |
|---|---|---|
| PostgreSQL metadata volume (`pgvault_metadata` or e.g. `./pgvault_db_data`) | Users, backup tasks, execution history, webhooks, encrypted credentials | **No** — created on each deployment |
| `/backups` (Docker volume in the example) | Backup files when a task uses **Local** storage type | **No** |
| `/local-storage` | Files when a destination uses **Local server storage** | **No** — only [`local-storage/.gitkeep`](local-storage/.gitkeep) is tracked |
| S3 / MinIO / external paths | Actual PostgreSQL dump files | **No** |

Never commit `.env`, `docker-compose.yml` with real credentials, database data directories, or dump files. See [`.gitignore`](.gitignore).

---

## Configuration

| Variable | Required | Default | Description |
|---|---|---|---|
| `PGVAULT_ENCRYPTION_KEY` | Yes | — | Encrypts stored credentials. **Keep stable** after going live; changing it breaks existing encrypted data. |
| `PGVAULT_POSTGRES_CONN_STRING` | Yes* | — | PostgreSQL connection string for PgVault **metadata** (not the databases you back up). |
| `PGVAULT_LISTEN_HOST` | No | `0.0.0.0` | HTTP bind address. |
| `PGVAULT_LISTEN_PORT` | No | `8085` | HTTP port. |
| `PGVAULT_PATH_PREFIX` | No | *(empty)* | URL prefix, e.g. `/pgvault`. |
| `TZ` | No | `UTC` | Timezone for schedules, filenames, and daily calculations. |

\* With [`docker-compose.example.yml`](docker-compose.example.yml), the connection string is already set in the compose file; you only need `PGVAULT_ENCRYPTION_KEY` in `.env`. For a custom deployment, set both variables.

See [`.env.example`](.env.example) for a full template.

**API endpoints**

- Health: `GET /api/v1/health`
- Prometheus metrics: `GET /api/v1/metrics`

---

## Deployment layouts

### Repository root = `pgvault/` (recommended for GitHub)

Use the files at the repository root:

- [`docker-compose.example.yml`](docker-compose.example.yml)
- [`.env.example`](.env.example)
- [`.gitignore`](.gitignore)

### Repository nested inside a parent folder (e.g. `backups/pgvault-src/`)

If you keep production compose files one level above the source tree, see [`deploy/README.md`](deploy/README.md) for templates (`deploy/gitignore`, `deploy/docker-compose.example.yml`, `deploy/env.example`) to copy to the parent directory.

---

## Development

**Requirements:** Go 1.23+, Node.js 22+, PostgreSQL (for metadata), Docker optional (see [`docker/Dockerfile.dev`](docker/Dockerfile.dev) for CI/devcontainer toolchain).

```bash
cp .env.example .env
# Set PGVAULT_ENCRYPTION_KEY and PGVAULT_POSTGRES_CONN_STRING

npm install
go mod download
task build          # compile app + frontend assets
task goose -- up    # apply migrations to your local metadata DB
task serve          # run the binary

# Or migrations + serve in one step (same as production Docker CMD):
task servem
```

Other useful commands:

```bash
task test           # run tests
task gen:db         # regenerate SQLC code after SQL changes
task ci             # lint + test + build (same as GitHub Actions)
```

- Schema changes: add Goose migrations under `internal/database/migrations/`.
- SQL queries: live next to service code; regenerate with `task gen:db` into `internal/database/dbgen/` (**generated — do not edit**).

---

## Project layout

```
cmd/                  Application entrypoints (app, change-password, resetdb)
docker/               Production and dev Dockerfiles
deploy/               Optional templates when the repo lives inside a parent deploy folder
internal/
  config/             Environment and validation
  database/           Migrations + SQLC generated code
  integration/        PostgreSQL client, S3/local storage
  service/            Domain logic (backups, executions, webhooks, …)
  view/               Echo routes, HTMX UI, static assets
scripts/              Frontend build and locale maintenance helpers
```

---

## License and attribution

PgVault is distributed under the **GNU Affero General Public License v3.0** — see [LICENSE](LICENSE).

**PgVault** — Copyright (C) 2026 [evargre](https://github.com/evargre). Maintained as an independent project.

This codebase incorporates and extends [PG Back Web](https://github.com/eduardolat/pgbackweb) by Eduardo Lat and contributors (AGPL-3.0). See [NOTICE](NOTICE) for full attribution and license compliance.

---

## Contributing

Issues and pull requests are welcome. Please run `task ci` (or the GitHub Actions workflow) before submitting changes.
