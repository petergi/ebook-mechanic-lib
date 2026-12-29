# Public Go API

Starting with v0.5.0, the library requires Go 1.26.0 or later. Update the
toolchain and the Go version in your consuming module if needed.

Import `github.com/petergi/ebook-mechanic-lib/pkg/ebmlib`. Only the public
package is intended for consumers outside this Go module. The
[executable validation example](../../../examples/basic_validation/main.go)
demonstrates input selection and validation on a file.

## Validation

| Input | EPUB | PDF |
| --- | --- | --- |
| Path | `ValidateEPUB` | `ValidatePDF` |
| Reader | `ValidateEPUBReader` with reader and size | `ValidatePDFReader` with reader |
| Explicit cancellation | Corresponding `WithContext` forms | Corresponding `WithContext` forms |

Handle a returned Go error before inspecting a report. Check `IsValid` and the
`Errors`, `Warnings` and `Info` slices even when the error is nil. A validation
issue is a result about the book. An inability to open or process a file can
produce a Go error instead.

Input limits are 256 MiB per book and, for EPUB, 64 MiB per declared archive
member and 512 MiB total expanded size. Reader validation buffers input.
The EPUB reader measures the bytes actually read. Supplying a smaller size
argument does not make an oversized stream safe. A context can stop work
between reads and phases but may wait on a blocking call.

## How to handle a repair

1. Inspect `PreviewEPUBRepair` or `PreviewPDFRepair`. Review `CanAutoRepair` and
   each action, including whether it is automated. For EPUB,
   `PreviewEPUBRepairWithOptions` can enable aggressive reconstruction.
   This can alter order or remove content.
2. Keep the input stable and use a distinct destination. For path-based output,
   `RepairEPUBWithPreview` and `RepairPDFWithPreview` take the source path,
   preview and a fresh output path. The variants ending in `WithPreviewContext`
   take a context first.
3. Check the Go error, result, `result.Error`, `Success` and `ActionsApplied`.
   Compare the intended actions with those applied. The low-level adapters
   can report success after performing a subset of the work.
4. Validate the finalized candidate and inspect its content before making it
   available. Keep the original during review.

`RepairEPUB` and `RepairPDF` combine validation, preview and writing. An
already valid input returns success with no actions or output file. Otherwise
the default candidate names end in `_repaired.epub` or `_repaired.pdf`.
The public path APIs put the **candidate** path in `RepairResult.BackupPath`.
The original remains at its input path. Existing destinations are refused.
A failed attempt can leave a partial destination. Use a new path after review.

## Caller-owned handles

`RepairOptions.RepairTo` takes a context, the format `.epub` or `.pdf`, an
`io.ReaderAt`, the exact source size, a reviewed preview and an `io.Writer`.
Use a read-only snapshot and a separate private destination. The method
rejects an empty preview or a manual action. Set aggressive behavior at preview
time. The writer consumes the supplied actions.

The caller owns both handles. Check the returned result and all relevant
flush, sync and close errors before reopening the candidate for validation.
The writer does not choose a backup path, exchange names or publish a book.
The [implementation](../../../pkg/ebmlib/repair_to.go) and
[tests](../../../pkg/ebmlib/safe_test.go) show the boundaries.

## Reporting

`FormatReport` returns text, JSON or Markdown. For custom options use
`FormatReportWithOptions` with a context and a non-nil `ReportOptions`.
`WriteReport` writes to an existing writer. `WriteReportToFile` creates a
new private file and refuses book extensions and existing names. Supply a
non-nil options pointer to both. HTML and XML constants are not supported
output formats. The caller must still handle delivery errors.
