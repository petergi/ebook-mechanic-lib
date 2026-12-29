# Testing the library

Use a disposable checkout, Go 1.26.0 or later, Make, Python 3, golangci-lint v2
and a toolchain that supports the Go race detector. Run from the module root.

~~~sh
make test
go vet ./...
make lint
make docs-links
~~~

The test target generates fixtures when the minimal book for a format is
missing. It then runs all Go packages with the race detector and a five-minute
timeout. The documentation check resolves relative Markdown links.

The [master workflow](CI.md) builds and tests with Go 1.26.x and 1.27.x.
Only its Go 1.27.x job runs govulncheck v1.9.0 and golangci-lint v2.16.0.
The vulnerability scan is separate from the local lint target. The lint target
runs `golangci-lint config verify` to check `.golangci.yml` against its
schema before running `golangci-lint run ./...`. Either step can fail the
target. Running the linter alone skips the separate schema check.

For focused integration tests or a local coverage profile, run the following.

~~~sh
make test-integration
make coverage
~~~

The coverage target creates `coverage.out` and `coverage.html`. It reports the
overall Go statement percentage. A profile describes the packages exercised by
that run. Consult the [workflow](CI.md) for any hosted threshold. The separate
ebook-mechanic-cli project's per-package rule does not apply to this module.

## What to check

| Change | Evidence to inspect |
| --- | --- |
| Validation | Report validity, issue codes and handling of unreadable or oversized books |
| Repair | Intended and applied actions, manual requests, candidate validation and preservation of the input |
| File handling | Collision refusal, cancellation, failed writes, sync and close errors |
| Reporting | Format, filtering, refusal to overwrite, and delivery errors |
| Batch work | Target selection, worker results, interruption and progress output |

[Fixtures](testdata/README.md) are generated under the repository's `testdata`
tree. Some integration tests skip absent inputs. A partial fixture tree can
pass the Makefile's minimal-file check. Use a fresh test checkout if a named
book is missing. Never use personal or managed books in repair tests.

See [test organization](TEST_SUITE.md) and [performance checks](BENCHMARKING.md).
