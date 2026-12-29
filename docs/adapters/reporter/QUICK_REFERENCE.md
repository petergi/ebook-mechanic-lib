# Report delivery quick reference

Use [pkg/ebmlib](../../pkg/ebmlib/README.md) outside the library module.

| Goal | Public API |
| --- | --- |
| Obtain a string with defaults | `FormatReport` with `FormatJSON`, `FormatText` or `FormatMarkdown` |
| Supply explicit options | `FormatReportWithOptions` with context and a non-nil options pointer |
| Stream to a caller-owned writer | `WriteReport` or `WriteReportWithContext` |
| Create a new file | `WriteReportToFile` or `WriteReportToFileWithContext` |

Use a non-nil report and options when required. Existing destinations and
EPUB or PDF filenames are refused. A created file can remain after a write
error. Handle delivery failures separately from the result of validation.

The internal adapters provide additional filtering and multi-report methods.
See the [reporter sources](../../../internal/adapters/reporter) and the
[bundled command](../../USER_GUIDE.md) for how options reach each writer.
