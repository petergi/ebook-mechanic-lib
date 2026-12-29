# Repository Guidelines

## Project Structure & Module Organization
- `cmd/` holds application entrypoints; add new binaries here.
- `internal/` contains core hexagonal layers: `domain/` (business logic), `ports/` (interfaces), `adapters/` (implementations).
- `pkg/` exposes reusable public packages.
- `tests/` and `testdata/` contain integration tests and fixtures; `examples/` shows library usage.
- `build/` is generated output. Avoid manual edits.
- Have a documentation specialist check every change against source, command help,
  tests and workflows. Update all affected guides, package comments and examples
  together. Preserve historical context, check local links and run documented
  commands on generated data in an isolated copy.

## Build, Test, and Development Commands
- Use Go 1.26.0 or later. The default branch tests Go 1.26.x and 1.27.x, with lint and vulnerability checks on Go 1.27.x.
- `make install` downloads and tidies Go module dependencies.
- `make build` builds binaries into `build/`.
- The bundled command is `ebm-cli`. The separate ebook-mechanic-cli project builds `ebm`.
- `make lint` runs `golangci-lint` across the codebase.
- `make test` runs all tests with race detection and auto-generates fixtures.
- `make coverage` produces `coverage.out` and `coverage.html`. The main/develop workflow has an 80% aggregate threshold.
- `make test-bench` runs performance benchmarks.
- `make bench-baseline` creates performance baseline (run before optimizations).
- `make bench-compare` compares current performance with baseline (detects regressions).

## Coding Style & Naming Conventions
- Format with `go fmt` (`make fmt`); use standard Go tabs and naming (exported `PascalCase`, unexported `camelCase`).
- Keep comments minimal and only for complex logic.
- Prefer small, focused packages that align to ports/adapters boundaries.
- Run `go vet` (`make vet`) and `golangci-lint` before submitting.

## Testing Guidelines
- Use `go test` via `make test`, which generates fixtures in `testdata/` if missing.
- Unit tests should be fast (`make test-unit`), integration tests live in `tests/integration/` and can be run with `make test-integration`.
- Name tests with Go conventions: `TestXxx`, `BenchmarkXxx`, `TestXxxIntegration` for integration focus.
- Benchmarks measure performance across validators, reporters, and repair operations with various file sizes.
- The main/develop workflow compares benchmarks on a matching baseline. Inspect raw results and verify comparisons ran. See `docs/CI.md` for the separate master workflow.
- Before optimization work, create a baseline with `make bench-baseline`, then compare with `make bench-compare`.

## Commit & Pull Request Guidelines
- Use Conventional Commits (`feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`, `perf:`, `ci:`). Example: `feat(epub): add container.xml validation`.
- Keep PRs scoped and link relevant issues. Include a short summary of behavior changes and how you tested.
- PRs should pass the checks configured for their target branch and have at least one approval.

## Architecture Overview
- The library follows a hexagonal architecture: domain logic is isolated from I/O, and adapters implement external integrations. Add new external concerns as adapters behind ports.
