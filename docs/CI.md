# Continuous integration

Check which workflow ran before interpreting a status badge or coverage report.
The library and the separate ebook-mechanic-cli application have independent
automation and coverage policies.

| Target of push or pull request | Workflow | Checks |
| --- | --- | --- |
| `master` | `.github/workflows/master.yml` | Go 1.27.x, module verification, build, generated fixtures, race tests, lint, vet and local documentation links |
| `main` or `develop` | [ci.yml](../.github/workflows/ci.yml) | Go 1.21 build, lint, race tests, aggregate coverage, Docker image build and benchmark jobs |

On `master`, the golangci-lint action uses v2.16.0 and verifies the
configuration schema before checking Go code. Use [the local lint
target](TESTING.md) to reproduce both checks.

The master checks do not enforce the other workflow's aggregate threshold.
In `ci.yml` the test job requires at least 80% total statement coverage.
It uploads a profile. This is a configured threshold, independent of the
actual result for a given revision. The legacy test job runs Go tests directly.
Confirm fixture availability when comparing it with the local Make target.
The image build sets push to false.

## Performance checks

The legacy workflow restores benchmark data from a cache and compares on
an exact cache hit. Without a matching baseline it can collect new data
without comparing against prior performance. Its quality gate depends on
build, lint, test and benchmark jobs. Inspect the Docker job separately.

A [follow-up workflow](../.github/workflows/benchmark-comment.yml) handles
benchmark comments for successful pull request runs of the workflow named
CI. The presence of an artifact or a comment alone does not establish
that every regression check ran.

See [local tests](TESTING.md), [performance checks](BENCHMARKING.md) and
[maintenance scripts](scripts/README.md). A branch check does not publish
a release or synchronize the wiki.
