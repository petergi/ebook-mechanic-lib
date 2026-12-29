# Benchmarking

Use a disposable checkout and record the Go version, architecture, machine,
power settings, fixture sizes and concurrency. A one-iteration run is useful
for checking that the expected benchmarks actually execute.

~~~sh
make generate-fixtures
go test -run '^$' -bench 'Validation_Small_Minimal$' -benchmem -benchtime=1x ./tests/integration
~~~

This selects one small EPUB and one small PDF validation benchmark. It is a
smoke test. Use repeated measurements under comparable conditions before
making a performance judgment.

## Scope and comparison

The [benchmark source](../tests/integration/benchmark_test.go) also covers
larger files, validation stages, reader input, reporters, previews, application
of repairs and backups. Look for skipped samples. Benchmark names describe the
scenario and do not establish an exact file size.

The Makefile's baseline target requests ten runs and its comparison target
requests five. The [runner](../scripts/run-benchmarks.sh) generates missing
fixture sets and writes results to the selected filename. Keep independent
copies of baseline data before rerunning either target.

The [comparison script](../scripts/benchmark-compare.sh) invokes benchstat
and looks for increases over 20% in time, 30% in bytes per operation and
40% in allocation count. It depends on the text layout and labels it parses.
Inspect the raw comparison. An absent baseline initializes a new one, so that
case cannot demonstrate improvement. If benchstat is missing, the script
attempts to install it.

See [workflow behavior](CI.md) before interpreting hosted results.
