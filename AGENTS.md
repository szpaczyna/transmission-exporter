Go Prometheus exporter for the Transmission RPC, with a Grafana dashboard and a Docker Compose dev stack.

## Repository layout

- `cmd/exporter`: exporter entrypoint. `cmd/example`: sample use of the RPC client.
- `internal/exporter`: collector and metric definitions (`metrics.go`).
- `pkg/transmission`: Transmission RPC client.
- `grafana/dashboards`: dashboard JSON. `grafana/provisioning`: datasource and dashboard provisioning.
- `prometheus/prometheus.yml`: scrape config used by `docker-compose.yml`.
- `docker-compose.yml`: dev stack with Transmission, Prometheus, and Grafana. `Dockerfile`: exporter image.
- `makefile` (lowercase) holds the build, test, and image targets.

## Commands to prefer

- `make test` runs `go test ./... -race`. `make vet` runs `go vet ./...`. `make build-exporter` builds the exporter.
- `make fmt` runs `gofmt -w .` and rewrites files across the repo. Review the diff afterwards.
- `docker compose up -d` starts the dev stack.
- `make start-exporter` needs a running Transmission on `localhost:9091`. It uses the placeholder credentials from the makefile.
- Ask before `make docker-push-exporter` and `make docker-build-push-exporter`. They push an image to a registry.

## CI and validation rules

- `.github/workflows/continuous-integration.yml` is the source of truth. It runs on pull requests, manual dispatch, and `workflow_call`.
- Job steps in order: `go mod tidy` followed by `git diff --exit-code`, a `gofmt` check, `make vet`, `make test`, `make build-exporter`. Run the same sequence locally before opening a pull request.
- `.github/workflows/docker-build.yml` builds the image on pull requests without pushing.
- `.github/workflows/docker-publish.yml` is a manual image publish. Ask before triggering it.

## Release and commits

- Release Please (`.github/workflows/release.yml`, on push to `main`) reads Conventional Commits. `feat:` raises the minor version and `fix:` the patch version.
- When a release is created, the same workflow calls the CI workflow, then pushes the image to Docker Hub and GHCR.
- Renovate titles dependency updates `fix(deps): ...` and labels them `dependencies` and `patch`, so they release as patch versions.
- Do not edit `CHANGELOG.md` or `.release-please-manifest.json` by hand.
- Ask before committing, and show the commit message first. Do not add AI attribution (for example `Co-Authored-By`) to commits, PRs, or messages.

## Secrets rules

- The exporter reads `TRANSMISSION_HOST`, `TRANSMISSION_USER`, `TRANSMISSION_PASSWORD`, `PORT`, and `EXPORT_TORRENT_LEVEL_METRICS` from the environment. Document new variables in `README.md`.
- The repo has no `.env.example`. Do not add real credentials to any file.
- The `password` values in `docker-compose.yml`, `makefile`, and `README.md` are placeholders for local use.

## Go and dashboard rules

- Keep `go.mod` and `go.sum` tidy. CI fails on drift.
- Metric names and labels are a public contract. When you change them, update the dashboard JSON under `grafana/dashboards` in the same change.
- Do not reformat dashboard JSON.
