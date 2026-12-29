# EPUB adapter

The [source package](../../../internal/adapters/epub) lives under `internal`.
Use the [public Go package](../../pkg/ebmlib/README.md) outside the module.

## Validation

The adapter checks the ZIP container, mimetype and container XML, then
examines the package document, manifest, spine, navigation and content.
Archive validation checks declared expanded sizes. The
[accessibility validator](../../../internal/adapters/epub/accessibility_validator.go)
contains additional checks. Do not infer complete accessibility compliance
from a structural validation.

## Repair

Review the preview before applying any action. Some fixes require manual
review. Aggressive package reconstruction can reorder sections, insert
placeholders or omit unavailable content. Preserve the source.

The [repair service](../../../internal/adapters/epub/repair_service.go) can
create a separate candidate whose name ends in `_repaired.epub` or use a
caller-supplied fresh destination. The candidate path is returned in
`BackupPath`. Explicit backup and restore helpers also require fresh
destinations. Caller-owned output needs independent finalization and
validation. A completed ZIP write is only one step in verifying a repair.

See [generated EPUB cases](../../testdata/epub/README.md) and the
[issue catalog](ERROR_CODES.md).
