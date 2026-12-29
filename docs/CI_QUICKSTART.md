# Local checks before a push

Start in an isolated checkout with the [testing prerequisites](TESTING.md).

~~~sh
make build
make test
go vet ./...
golangci-lint run ./...
make docs-links
~~~

These checks exercise the local compiler, race tests with generated fixtures,
vet, lint and documentation links. The [CI guide](CI.md) lists branch-specific
jobs. Confirm the outcome for the exact push before relying on hosted results.
