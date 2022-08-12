# Contributing to terradiff

Thanks for considering a contribution. Here's what you need to know.

## Development Setup

1. Install Go 1.19+ and Node.js 16+.
2. Clone the repo and run `go mod download`.
3. For the web viewer: `cd web && npm install`.

## Building

```bash
# Build the CLI
go build -o terradiff ./cmd/terradiff

# Build the web viewer (outputs to internal/server/static/)
cd web && npm run build
```

## Running Tests

```bash
go test ./...
```

## Project Structure

```
cmd/terradiff/     CLI entry point (Cobra)
internal/
  reader/          File format readers (GeoJSON, GeoPackage, Shapefile)
  diff/            Diffing engine, matchers, geometry math
  output/          Output formatters (terminal, JSON, HTML)
  cache/           SQLite feature cache
  server/          HTTP server for the web viewer
web/               React + MapLibre web viewer
testdata/          Sample geospatial files for testing
```

## Adding a New Format

1. Create a new file in `internal/reader/` (e.g., `kml.go`).
2. Implement the `Reader` interface.
3. Register the extension in `ForPath()` in `reader.go`.
4. Add test data in `testdata/`.

## Code Style

- Go: follow `gofmt` conventions. Run `golangci-lint` before submitting.
- TypeScript: strict mode, functional components, no `any`.
- Write doc comments on exported types and functions.

## Pull Requests

- Keep PRs focused. One feature or fix per PR.
- Include tests for new functionality.
- Update the README if you add user-facing features.
