# PDF adapter

The [structure validator](../../../internal/adapters/pdf/structure_validator.go)
checks the header and trailer first. If those checks pass, it uses UniPDF
for additional structural inspection. A report can therefore show only the
first set of problems. Validate again after each attempted repair.

The header check recognizes versions 1.0 through 1.7. A structural result
does not establish successful rendering or preservation of every page.
The [public package](../../pkg/ebmlib/README.md) uses bounded input before
calling the validator. Some internal methods accept full in-memory data.

The [repair service](REPAIR_README.md) supports a limited set of actions.
Structure repair uses a bounded read. PDF metadata repair and optimization
return errors because those operations are unavailable. Review the
[limitations](REPAIR_LIMITATIONS.md) and the [test cases](../../testdata/pdf/README.md).
