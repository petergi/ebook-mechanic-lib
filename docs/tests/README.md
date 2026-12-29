# Tests and fixtures

The [testing guide](../TESTING.md) is the runnable checklist. The
[test inventory](../TEST_SUITE.md) maps the checks to their packages.

The Go tests live alongside source packages and under
[tests/integration](../../tests/integration). The directories under
`docs/tests` contain documentation. Use [fixture generation](../testdata/README.md)
before depending on results from a clean checkout. Missing input can cause
tests to skip.

See the [integration guide](integration/README.md) and
[benchmark guide](../BENCHMARKING.md) for focused work.
