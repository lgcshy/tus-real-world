# Agents

This workspace contains three independent projects — not a single monorepo.

## Projects

| Directory | Type | Language | Purpose |
|-----------|------|----------|---------|
| `go-tus-cli/` | CLI tool | Go | TUS resumable upload client |
| `simple-file-share/` | Service | Go | Temporary file share with TUS, SQLite metadata |
| `tus-usecase/` | Service | Python | FastAPI TUS hook service (webhook receiver) |

---

## go-tus-cli

```bash
make build          # Build ./tusc binary
make test           # Run all tests
make check          # fmt + vet + lint + test
```

- Uses official `tusgo` library and `urfave/cli`
- v1/ folder contains legacy implementation for reference

## simple-file-share

```bash
go test ./...                           # Run tests
CGO_ENABLED=0 go build -o binary ./cmd/simple-file-share  # Build (CGO-free)
```

- Config: YAML file with env var overrides (`config.yaml` or `/etc/simple-file-share/config.yaml`)
- SQLite with `modernc.org/sqlite` (CGO-free driver)
- Supports daemon mode via `go-daemon`

## tus-usecase

```bash
uv run pytest               # Run tests
uv run uvicorn app.main:app --host 0.0.0.0 --port 8000  # Dev server
docker-compose up -d       # Full stack (MinIO + tusd + nginx)
```

- Python 3.12+, uses `uv` for package management
- FastAPI hook service for TUS lifecycle events
- docker-compose includes MinIO (port 19000), tusd (9508), nginx (9908)
