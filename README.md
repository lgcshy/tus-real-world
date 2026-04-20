# tus-real-world

CGO-free Go tooling for real-world TUS resumable uploads: a CLI uploader, an embeddable upload/share server, and a local browser demo.

## Binaries

- `tus-cli`: command-line TUS upload client with retry and resume support.
- `tus-server`: TUS upload/share server with SQLite metadata, TTL cleanup, private downloads, local storage, and S3/MinIO storage.
- `tus-demo`: standalone demo server with a built-in web upload UI.

## Build

```bash
make build
```

Or build each binary independently:

```bash
CGO_ENABLED=0 go build -o bin/tus-cli ./cmd/tus-cli
CGO_ENABLED=0 go build -o bin/tus-server ./cmd/tus-server
CGO_ENABLED=0 go build -o bin/tus-demo ./cmd/tus-demo
```

## Test

```bash
CGO_ENABLED=0 go test ./...
```

## Quick Start

Run the demo:

```bash
tus-demo serve
```

Run the server:

```bash
tus-server serve --config deploy/config.yaml.example
```

Upload with the CLI:

```bash
tus-cli --endpoint http://127.0.0.1:8080/tus/ upload ./large-file.zip
```

## Storage

Default storage is local file storage. S3/MinIO is supported through `github.com/tus/tusd/v2/pkg/s3store`, so uploads go directly through the TUS S3 multipart backend instead of being copied to S3 after completion.

See:

- `deploy/config.yaml.example`
- `deploy/config.s3.yaml.example`
- `deploy/docker-compose.demo.yml`

## Difference From Official tusd

Official `tusd` is the general-purpose TUS reference server with a broad storage backend and hook/plugin matrix.

`tus-real-world` embeds the official `tusd/v2` Go library and adds application-level behavior for a file-sharing use case:

- Upload initialization tokens.
- Share codes and download URLs.
- Public/private downloads.
- SQLite metadata using `modernc.org/sqlite` for CGO-free builds.
- TTL cleanup for expired shares and uploads.
- Built-in browser demo and companion CLI.
- Configurable local or S3/MinIO storage.

This project is not a full replacement for the official `tusd` binary; it is a focused application server and demo stack built on top of the official library.

## License

MIT
