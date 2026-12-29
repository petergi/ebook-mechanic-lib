# PDF repair quick reference

For a Go application, use the [public API](../../pkg/ebmlib/README.md).
The adapter itself is internal to this module.

| Step | What to check |
| --- | --- |
| Validate | Check the Go error and the book's validation report. |
| Preview | Inspect proposed actions. A missing EOF marker can allow an append action. Other findings may need manual work. |
| Prepare | Use a stable source and a separate private destination. A path-based output must be new. |
| Apply | Handle operational errors, the repair result and the applied action list. |
| Verify | Check output finalization, then reopen and validate the candidate. Inspect pages and content. |

The public path APIs can report a candidate in `BackupPath`.
An unchanged valid PDF needs no output. The separate bundled command's
in-place option uses a different backup policy. See the
[command guide](../../USER_GUIDE.md).
