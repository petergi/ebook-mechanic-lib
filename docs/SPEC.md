# Implemented validation scope

The module requires Go 1.26.0 or later. Its public API checks EPUB and PDF structures,
plans automated repairs and writes candidates. The [EPUB requirements](specs/ebm-lib-EPUB-SPEC.md)
and [PDF requirements](specs/ebm-lib-PDF-SPEC.md) record design goals. They
do not establish certification or complete coverage of those standards.

| Format | Examples of implemented checks | Limits of the verdict |
| --- | --- | --- |
| EPUB | ZIP container, mimetype, container XML, package metadata, manifest and spine, navigation and content | The checks do not establish full EPUB conformance, accessibility or rendering fidelity. |
| PDF | Header, trailer, EOF marker, cross-reference data and catalog | A structural pass does not prove that a viewer can render every page or that document content is complete. |

Inputs are limited to 256 MiB. EPUB archive checks also reject declared
expanded sizes over 64 MiB per member or 512 MiB total. The limits apply
to individual operations. Concurrent workers and parser allocations add
memory overhead.

The [public API](pkg/ebmlib/README.md) separates operational errors from
validation findings. A successful repair write requires a separate check of
the finished candidate before use. Compare content with an unmanaged copy
of the original. See [the bundled command guide](USER_GUIDE.md) for its
filenames, verification behavior and exit statuses.
