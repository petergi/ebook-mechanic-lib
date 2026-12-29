# Maintenance scripts

These scripts live in the [repository's scripts directory](../../scripts).
Use the [testing guide](../TESTING.md) for the routine checks.

| Script | Effect |
| --- | --- |
| `check-docs-links.py` | Resolves local Markdown link targets. It does not fetch external pages. |
| `check-coverage.sh` | Runs race tests and evaluates total statement coverage against an optional threshold, default 80%. Generate fixtures first. |
| `run-benchmarks.sh` | Runs integration benchmarks with memory metrics and writes the selected results file. |
| `benchmark-compare.sh` | Compares files, can initialize a missing baseline and can install benchstat. See [limitations](../BENCHMARKING.md). |
| `setup-hooks.sh` | Requires pre-commit and installs hooks into the working checkout. |
| `wiki-sync.sh` | Operates on a separate wiki checkout. Synchronization can replace or remove pages. Full synchronization can also commit and push. |

Treat wiki publication as separate from repository changes. Review local
differences, preserve independent edits and obtain approval before replacing
pages or publishing. Avoid automated cleanup of a working wiki directory.
