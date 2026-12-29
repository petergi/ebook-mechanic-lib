# PDF repair adapter

The [service](../../../internal/adapters/pdf/repair_service.go) turns structural
issues into a preview. Some trailer issues allow small automated changes such
as appending a missing EOF marker or recomputing a cross-reference offset.
Header repair, rebuilding cross-reference tables and major catalog changes
can require manual work. Inspect every action's `Automated` field. The same
file can have more than one kind of finding.

## Outputs

- `Apply` derives a candidate path ending in `_repaired.pdf`.
- `ApplyWithBackup` uses its last argument as the new candidate path.
  The input stays in place. This method does not make a second copy of
  the original. The candidate's path is reported as `BackupPath`.
- The caller-owned writer takes a snapshot and an independent destination.
  The caller handles finalization, action reconciliation and validation.
- Explicit backup and restore helpers copy to fresh destinations. They
  do not implement the separate application's macOS transaction journal.

An interrupted or failed write can leave output on disk. Keep original
bytes and inspect any partial files. A structurally valid candidate may
still have damaged content. Follow the [public workflow](../../pkg/ebmlib/README.md)
when building an external application.
