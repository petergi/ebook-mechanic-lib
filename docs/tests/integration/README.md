# Integration tests

Use [the local test guide](../../TESTING.md) before interpreting the results.

- [EPUB tests](../../../tests/integration/epub_validator_integration_test.go)
  exercise valid books, malformed containers, issue codes, report structure
  and large chapter counts.
- [PDF tests](../../../tests/integration/pdf_validator_integration_test.go)
  exercise valid files, damaged structures, encrypted inputs and error details.
- [Benchmarks](../../../tests/integration/benchmark_test.go) measure validators,
  reporters, repair operations and backup helpers.

The input files come from [fixture generators](../../testdata/README.md).
Confirm the expected file exists when diagnosing a skipped test. Fixture names
describe intended scenarios. A generated book may raise more than one issue.
Historical summaries describe the suite at a particular point in time.
