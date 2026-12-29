# Integration benchmarks

The [benchmark source](../../../tests/integration/benchmark_test.go) covers
EPUB and PDF validation, individual validation stages, reporting, repairs
and backup operations. Some cases need the [generated books](../../testdata/README.md).

Use the [benchmark guide](../../BENCHMARKING.md) for a tested smoke command,
repeated comparisons and limitations of the regression parser. Record actual
fixture sizes, Go version, architecture and run count with performance results.
