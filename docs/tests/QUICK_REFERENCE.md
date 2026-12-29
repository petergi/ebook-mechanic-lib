# Test quick reference

The commands below run from the repository root. Use a disposable checkout
and follow the [testing guide](../TESTING.md) for prerequisites.

~~~sh
make test
make test-integration
make coverage
~~~

The first target runs race tests and generates missing fixture sets. The
second selects integration tests. The third writes the coverage profile and
HTML report. Check skipped cases as well as failures. See
[benchmark checks](../BENCHMARKING.md) for timing and memory measurements.
