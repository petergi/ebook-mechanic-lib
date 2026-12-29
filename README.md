# ebook-mechanic-lib

A Go library for checking EPUB and PDF files, planning repairs and writing
candidate books. This is an experimental project. Try it on generated books or
unmanaged copies, keep originals and inspect repaired content before relying
on it. A passing structural check cannot establish that all content survived.

## Choose the right interface

| Interface | Where a repair goes |
| --- | --- |
| [Go package](docs/pkg/ebmlib/README.md) | A fresh path or a caller-owned destination. A path repair records the candidate path in `RepairResult.BackupPath`. |
| [Bundled command](docs/USER_GUIDE.md) | `ebm-cli` writes a separate file by default. Its optional in-place mode requires a backup. |
| [Separate application](https://github.com/petergi/ebook-mechanic-cli) | `ebm` has a terminal menu, different flags and a macOS repair journal. Its recovery commands apply to its own transactions. |

## Try the library and bundled command

Use a disposable checkout. The module declares Go 1.21. These examples run
from the repository root and use locally generated fixtures.

~~~sh
make generate-fixtures
go run ./examples/basic_validation testdata/epub/valid/minimal.epub
make build
./build/ebm-cli validate testdata/pdf/valid/minimal.pdf --format json
~~~

Import `github.com/petergi/ebook-mechanic-lib/pkg/ebmlib` in a Go module.
Handle both the returned error and the validation report. For repair, inspect
the preview, check the result and applied actions, then validate the completed
output separately. The library does not publish a verified replacement for you.

Reader and repair inputs have a 256 MiB limit. Declared EPUB sizes are limited
to 64 MiB per member and 512 MiB in total. Cancellation is cooperative.
Use independent resource limits for untrusted workloads.

## Documentation

- [Command guide](docs/USER_GUIDE.md) covers options, output paths and exit codes.
- [Go API](docs/pkg/ebmlib/README.md) explains validation, previews, `RepairTo` and reporting.
- [Architecture](docs/ARCHITECTURE.md) explains how the package uses format adapters.
- [Tests](docs/TESTING.md) and [CI](docs/CI.md) describe local and hosted checks.
- [Documentation index](docs/README.md) distinguishes current instructions from design records.

## License

The project license is still to be determined.
