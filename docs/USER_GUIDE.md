# Using the bundled ebm-cli command

This repository builds `ebm-cli` from `cmd/`. It is separate from
[ebook-mechanic-cli](https://github.com/petergi/ebook-mechanic-cli), whose
executable is `ebm`. The two programs have different defaults for repair,
report paths and exit status. This guide covers the bundled command.

## First run

Use a disposable checkout with Go and Make. From the project root, generate
sample books, build the command and run the checks below.

~~~sh
make generate-fixtures
make build
./build/ebm-cli --help
./build/ebm-cli validate testdata/epub/valid/minimal.epub
./build/ebm-cli validate testdata/pdf/valid/minimal.pdf --format json
./build/ebm-cli batch validate testdata/pdf/valid --progress none --summary-only
./build/ebm-cli repair --help
~~~

With no arguments the command prints help. A file argument selects validation.
The explicit validate command also accepts a dash for standard input with
`--type epub` or `--type pdf`. Standard input is buffered with a 256 MiB limit.
For large inputs, prefer a regular file. Cancellation can wait on a blocking read.

## Reports and exit codes

Select text, JSON or Markdown with `--format`. Use `--min-severity` or repeat
`--severity` to select info, warning or error. The `--max-errors` option limits
displayed errors. The unfiltered result determines the outcome.

| Command | Meaning of `--output` |
| --- | --- |
| Single validation | A new report file |
| Single repair | A new candidate book. It cannot be combined with `--in-place`. |
| Batch validation or repair | A summary destination. Detailed reports can still go to standard output. |

Report files require fresh paths and cannot have EPUB or PDF extensions.
For a machine-readable single validation, request JSON. Single repair can also
print plain-text action details. Batch progress and separate reports can share
standard output. Do not parse those streams as a single JSON object.

| Exit status | Meaning |
| --- | --- |
| 0 | Success with no reported errors or warnings, or a successful help request |
| 1 | Validation warnings without errors |
| 2 | Validation errors |
| 3 | Operational or command error, such as a rejected option or unreadable input |

## Repair a copy first

Keep the original and use a private, unmanaged test directory. Close other
readers and writers. A passing book needs no action and can return success
without creating any output. When repair is needed the default destination
adds `.repaired` before the extension, for example `title.repaired.pdf`.
Choose a fresh path with the same extension. Reusing a destination fails.

The command checks the generated candidate. A failed check can leave it on
disk for inspection. Compare the book with the original, including navigation,
metadata and pages. An automation decision should consider errors, reported
actions and the final validation.

For optional in-place repair, `--in-place` requires `--backup`. The default
backup location is the book's parent. Use `--backup-dir` with backup enabled
to select another base. A private `.ebm-backup-*.bak` stores the original
bytes. Its adjacent `.json` file records the source and backup locations.
The command checks the backup and current source against the starting digest
and verifies the source identity before renaming the candidate. A private
`.ebm-lib-repair-*` directory may remain after an attempt.

Keep mapping files and backups together. The bundled command does not provide
the separate application's macOS exchange journal, recovery command or
guarantees about extended metadata. Filesystem rename behavior varies by
platform. Avoid simultaneous writes and managed collections.

## Batch processing

The batch validate and batch repair commands accept one or more paths.
The defaults are four workers and a queue size of 64. Use `--jobs` and
`--queue` to tune them. `--ext` and `--ignore` narrow the selection.
The default directory traversal has no depth limit. A maximum depth of
zero includes files in the selected directory and omits child directories.

Use `--progress none` to silence progress and `--summary-only` to skip individual
reports. A batch can finish some repairs before another book fails. Review
the output directory and any backup mappings before retrying. A second scan
can discover earlier candidate books. Keep independent copies of the inputs.

For Go callers, see [the public API](pkg/ebmlib/README.md).
