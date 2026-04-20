# tus-real-word

`tus-real-word` is a cgo-free Go project for real-world TUS uploads. It builds three independent binaries:

- `tus-cli`: command-line TUS upload client.
- `tus-server`: upload/share server with embedded `tusd/v2`, SQLite metadata, TTL cleanup, private shares, local file storage, and S3/MinIO storage.
- `tus-demo`: standalone local demo server with built-in web upload UI.

The old directories in this workspace are source projects used for the merge. The root module is the new build target.

## Build

```bash
make build-cli
make build-server
make build-demo
make build
```

Equivalent direct commands:

```bash
CGO_ENABLED=0 go build -o bin/tus-cli ./cmd/tus-cli
CGO_ENABLED=0 go build -o bin/tus-server ./cmd/tus-server
CGO_ENABLED=0 go build -o bin/tus-demo ./cmd/tus-demo
```

## Test

```bash
CGO_ENABLED=0 go test ./...
```

## CLI

```bash
tus-cli --endpoint http://127.0.0.1:8080/tus/ upload ./large-file.zip
tus-cli --endpoint http://127.0.0.1:8080/tus/ options
```

Useful flags:

- `--endpoint`, `-t`: TUS endpoint.
- `--chunk-size`, `-c`: chunk size in MB.
- `--header`, `-H`: extra HTTP headers.
- `--retries`, `-r`: retry attempts.
- `--verbose`: progress and debug output.

## Server

```bash
tus-server serve --config deploy/config.yaml.example
tus-server check-config --config deploy/config.yaml.example
tus-server daemon start --config deploy/config.yaml.example
tus-server daemon status --config deploy/config.yaml.example
tus-server daemon stop --config deploy/config.yaml.example
```

Server endpoints are under `base_path`:

- `POST /api/upload/init`
- `POST /api/upload/complete`
- `GET /api/share/{code}`
- `POST /api/share/{code}/unlock`
- `GET /download/{code}`
- `POST/PATCH/HEAD/OPTIONS /tus`
- `POST/PATCH/HEAD/OPTIONS /tus/{id}`

## Demo

```bash
tus-demo serve
tus-demo print-config
tus-demo serve --config deploy/config.s3.yaml.example
```

The default demo listens on `127.0.0.1:18080`, uses local storage, and stores temporary data under the OS temp directory unless `DATA_DIR` is set.

For MinIO:

```bash
docker compose -f deploy/docker-compose.demo.yml up -d
cp deploy/config.s3.yaml.example ./config.s3.yaml
# Edit token_secret if needed, then run:
tus-demo serve --config ./config.s3.yaml
```

## Storage

Default storage is local file storage:

```yaml
storage:
  type: "file"
  file:
    upload_dir: ""
```

S3/MinIO storage uses `github.com/tus/tusd/v2/pkg/s3store` directly, so TUS chunks go through the S3 multipart backend rather than uploading locally and copying later:

```yaml
storage:
  type: "s3"
  s3:
    endpoint: "http://127.0.0.1:19000"
    region: "cn-west-1"
    bucket: "oss"
    access_key_id: "minio@minio"
    secret_access_key: "minio@minio"
    use_path_style: true
    object_prefix: "uploads/"
    metadata_prefix: "uploads-meta/"
    temporary_dir: ""
    part_size_mb: 8
```

Environment overrides include `STORAGE_TYPE`, `FILE_UPLOAD_DIR`, `S3_ENDPOINT`, `S3_REGION`, `S3_BUCKET`, `S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY`, `S3_USE_PATH_STYLE`, `S3_OBJECT_PREFIX`, `S3_METADATA_PREFIX`, `S3_TEMPORARY_DIR`, and `S3_PART_SIZE_MB`.

## Difference From Official tusd

Official `tusd` is the general-purpose TUS reference server. It supports a broad storage backend matrix and external hook mechanisms such as file, HTTP, gRPC, and plugins. See the official storage overview and hook docs:

- https://tus.github.io/tusd/storage-backends/overview/
- https://tus.github.io/tusd/advanced-topics/hooks/

`tus-real-word` embeds the official `tusd/v2` Go library and adds application behavior around it:

- Upload initialization tokens.
- Share codes and download URLs.
- Public/private downloads with optional generated passwords.
- SQLite metadata with `modernc.org/sqlite` for cgo-free builds.
- TTL cleanup for expired shares and uploads.
- Built-in browser demo and a companion CLI.
- Local file and S3/MinIO storage selected by config.

It is not a full replacement for the official `tusd` binary. It intentionally does not expose the full tusd hook/backend/plugin matrix; pre-create validation and metadata handling are implemented directly in Go for this app.

## CGO-Free Requirement

All official build and test commands use `CGO_ENABLED=0`. SQLite uses `modernc.org/sqlite`, and the S3 backend uses the AWS SDK for Go v2.
