# Deployment Guide

LeeAttend runs as Go `apiserver`, React/Vite `webdashboard`, one PostgreSQL database, and MinIO.

## API server

Requirements: Go 1.26+, PostgreSQL 18+ and an S3-compatible object store.

Use the approved Compose deployment for runtime. Hermetic checks and maintenance commands use `leedevkit exec apiserver -- <command>`; do not run host dependency tools.

The server listens on `APP_HOST` and `APP_PORT` (default `0.0.0.0:3000`). Production uses the standalone `docker-compose.production.yml` and `apiserver/Dockerfile`; the root `docker-compose.yml` is a separate standalone development configuration, not a production base or override.


## Production Compose deployment

```bash
podman-compose -f docker-compose.production.yml up --build -d
podman-compose -f docker-compose.production.yml ps
podman-compose -f docker-compose.production.yml down
```

- `apiserver`: Go REST API, synchronous XLSX reports, PostgreSQL-backed import/schedule workers and monitor SSE.
- `webdashboard`: React dashboard.
- `db`: single PostgreSQL database for all application tables.
- `minio`: S3-compatible file storage.
Reports return their XLSX response synchronously. Import progress uses `/api/v1/employee-import-jobs/{job_id}` and returns committed results only on completion. See the [worker runbook](background-worker-runner.md) for encrypted replay recovery and retention.

## Dashboard

```bash
bash scripts/_npm.sh install
bash scripts/_npm.sh run build
```

Set `VITE_API_URL` to the apiserver URL only when deployment does not provide a reverse proxy. Build production assets with `bun run build`.

## Windows service

Run the Go apiserver binary under the selected Windows service manager. Apply the same environment variables as Linux.

- Use the apiserver readiness and health endpoints for service checks.

## Verification

```bash
./scripts/_compose-validate.sh
leedevkit test api
leedevkit test web
```

The API target runs Go formatting, vet, static analysis, vulnerability checks, module verification, and race-enabled tests in the pinned container. The web target runs frontend unit, type, lint, i18n, and E2E checks.
