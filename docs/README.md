# Ebook Mechanic library documentation

The [project README](../README.md) starts with a generated book. The tracked
documentation here is the source for wiki synchronization. A separately
published wiki can lag the checkout.

## Current guides

| Task | Read |
| --- | --- |
| Run the bundled `ebm-cli` | [Command guide](USER_GUIDE.md) |
| Integrate `pkg/ebmlib` and manage repair output | [Public Go API](pkg/ebmlib/README.md) |
| Understand limits and interpret findings | [Scope](SPEC.md) and [issue catalog](ERROR_CODES.md) |
| Navigate the source | [Architecture](ARCHITECTURE.md) and [decisions](ADR-Index.md) |
| Exercise generated books | [Tests](TESTING.md), [fixture generation](testdata/README.md) and [integration checks](tests/integration/README.md) |
| Check a change | [CI](CI.md), [benchmarks](BENCHMARKING.md) and [scripts](scripts/README.md) |

## Implementation notes and historical records

- [EPUB adapter](adapters/epub/README.md), [PDF adapter](adapters/pdf/README.md)
  and [reporters](adapters/reporter/README.md) document internal packages.
  Applications outside this module use the public Go API.
- [EPUB design](specs/ebm-lib-EPUB-SPEC.md) and [PDF design](specs/ebm-lib-PDF-SPEC.md)
  describe requirements and proposals. The [current scope](SPEC.md) explains
  what a passing report establishes.
- Implementation summaries, benchmark results and earlier test completion
  reports describe particular revisions. Use current test output and workflow
  results to assess a new checkout.
