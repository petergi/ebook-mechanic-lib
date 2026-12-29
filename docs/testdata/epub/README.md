# EPUB fixtures

Use the [fixture instructions](../README.md) to run the
[EPUB generator](../../../testdata/epub/generate_fixtures.go).
The output sits in `testdata/epub` at the repository root.

- `valid` includes a minimal book, nested content, multiple rootfiles and
  books with 100 or 500 chapters.
- `invalid` covers malformed ZIP data, mimetype placement and compression,
  container errors, package metadata, navigation and content checks.
- `edge_cases` includes a large synthetic EPUB. Check its actual size before
  using it to test a byte limit.

The [integration tests](../../../tests/integration/epub_validator_integration_test.go)
show which findings each scenario currently exercises. Preserve the fixture
tree and make copies before testing repair.
