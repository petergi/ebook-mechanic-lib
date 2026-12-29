# Generated test books

Run from the repository root in a disposable checkout.

~~~sh
make generate-fixtures
~~~

The Make target checks for `valid/minimal.epub` and `valid/minimal.pdf` under
the corresponding format directory. If the minimal file is missing, it runs
that format's generator. A partial tree with its minimal file still present
will not be rebuilt. Use a fresh disposable checkout to reproduce the full set.

| Format | Source | Generated folders |
| --- | --- | --- |
| EPUB | [Go generator](../../testdata/epub/generate_fixtures.go) | [EPUB cases](epub/README.md) under `testdata/epub` |
| PDF | [Go generator](../../testdata/pdf/generate_fixtures.go) | [PDF cases](pdf/README.md) under `testdata/pdf` |

The generators create valid, invalid and edge-case samples. They can write
fixed output names. Never point them at a personal collection. Copy test
inputs to another disposable directory before trying in-place changes.
A filename such as `large_10mb_plus` describes the scenario, not a guaranteed
byte size. Measure actual inputs for [benchmark comparisons](../BENCHMARKING.md).
