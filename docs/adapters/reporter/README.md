# Report adapters

The [reporter package](../../../internal/adapters/reporter) implements text,
Markdown and JSON formatting. The public [Go API](../../pkg/ebmlib/README.md)
selects the appropriate adapter. The [bundled command](../../USER_GUIDE.md)
maps user options and severity filters into the internal reporting code.

The adapters support a string, a caller-supplied writer or a fresh file.
A report file is created privately with exclusive creation. Existing
destinations and PDF or EPUB extensions are rejected. Delivery checks include
the write, file synchronization and close. A failed delivery can leave an
empty or partial file. Choose another destination after inspecting the error.

Filtering changes displayed issues. It does not repair a book or change
the underlying validity. Use [the quick reference](QUICK_REFERENCE.md)
for entry points and verify output with the selected format.
