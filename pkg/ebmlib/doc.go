// Package ebmlib checks EPUB and PDF books, plans repairs and formats reports.
//
// # Validation
//
// Start with [ValidateEPUB] or [ValidatePDF] for a file. The reader variants
// accept streams and can buffer up to the input limit. Treat a Go error as an
// operational failure. Otherwise inspect [ValidationReport] for the book's
// validity, errors, warnings and informational issues. A successful validation
// does not guarantee complete standards compliance or faithful rendering.
//
// Books are limited to 256 MiB. Declared expanded sizes in EPUB archives are
// limited to 64 MiB per member and 512 MiB in total. Context cancellation is
// cooperative and may wait for a blocking operation.
//
// # Repair
//
// Review the preview and the automated flag of every planned action. Preserve
// the input, keep other writers away and choose an independent output.
//
// [RepairEPUB] and [RepairPDF] return success with no output for an already
// valid book. When writing, they create a separate candidate with a name ending
// in _repaired.epub or _repaired.pdf. The path APIs return the candidate path
// in [RepairResult].BackupPath. They leave the original at the source path.
// The WithPreview variants accept a caller-selected path. Use a fresh name.
// A failed attempt can leave an incomplete output.
//
// [RepairOptions.RepairTo] writes to a caller-owned destination from a stable
// snapshot and a reviewed preview. The caller must check all flush, sync and
// close errors. With either API, check the Go error and the result's Error,
// Success and ActionsApplied fields, then validate the finalized candidate
// and inspect its content before publishing it.
//
// # Reports
//
// [FormatReport] supports JSON, text and Markdown. [WriteReport] uses a
// supplied writer. [WriteReportToFile] creates a new report and refuses
// existing paths and EPUB or PDF extensions. Pass non-nil options to functions
// that accept a [ReportOptions] pointer.
package ebmlib
