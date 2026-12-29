# PDF fixtures

Use the [fixture instructions](../README.md) to run the
[PDF generator](../../../testdata/pdf/generate_fixtures.go).
The output sits in `testdata/pdf` at the repository root.

- `valid` includes a minimal document, an image example and documents with
  100, 500 or 1,000 pages.
- `invalid` covers headers, versions, EOF and startxref markers, catalog
  data, cross-references, objects and stream problems.
- `edge_cases` includes encryption and a large synthetic document.
  Check actual file size before using it to test a byte limit.

The [integration tests](../../../tests/integration/pdf_validator_integration_test.go)
describe the current expectations. The missing EOF sample can exercise
candidate repair. Use a copy and verify it independently afterward.
