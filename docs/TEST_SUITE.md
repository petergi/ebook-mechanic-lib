# Test organization

Start with [local checks](TESTING.md). A clean checkout should generate
fixtures before running integration tests. The suite combines focused tests
with generated format samples. A test count from an earlier implementation
report does not establish current coverage.

| Location | Behavior under test |
| --- | --- |
| [Public API](../pkg/ebmlib/safe_test.go) | Validation and repair boundaries exposed to callers |
| [Book I/O](../internal/bookio) | Size checks, cancellation and output finalization |
| [Format adapters](../internal/adapters) | EPUB, PDF and reporting behavior |
| [Batch engine](../internal/batch) | Discovery, workers and progress |
| [Command helpers](../internal/cli) | Process outcomes and protection of the input during repair |
| [Integration tests](../tests/integration) | Generated books, end-to-end validation and benchmarks |

For a new repair case, keep a byte-for-byte copy of the generated source,
exercise the failing case, then check the source, candidate and diagnostics.
Include pre-existing destinations and an interrupted write. A successful
candidate write still needs independent validation.
