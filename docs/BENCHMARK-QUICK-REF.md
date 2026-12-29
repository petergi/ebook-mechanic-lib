# Benchmark quick reference

Start with the [runnable smoke test](BENCHMARKING.md) to check fixtures and
select small EPUB and PDF validation benchmarks.

| Need | Where to look |
| --- | --- |
| Workload and inputs | [Benchmark definitions](../tests/integration/benchmark_test.go) |
| Timings and memory | ns/op, B/op and allocs/op from matching runs |
| Repeated trials | [Runner](../scripts/run-benchmarks.sh) and the Makefile's baseline and comparison targets |
| Regression thresholds | [Comparison script](../scripts/benchmark-compare.sh) |
| Hosted checks | [CI guide](CI.md) |

Use the same machine and toolchain for comparisons. Inspect the raw results
and confirm the comparison used a real baseline.
