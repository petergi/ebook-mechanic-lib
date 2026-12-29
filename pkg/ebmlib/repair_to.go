package ebmlib

import (
	"context"
	"fmt"
	"github.com/petergi/ebook-mechanic-lib/internal/adapters/epub"
	"github.com/petergi/ebook-mechanic-lib/internal/adapters/pdf"
	"github.com/petergi/ebook-mechanic-lib/internal/bookio"
	"io"
)

// RepairTo applies a reviewed preview to caller-owned handles. The caller checks
// destination sync and close and validates the candidate before publication.
func (RepairOptions) RepairTo(ctx context.Context, format string, src io.ReaderAt, size int64, p *RepairPreview, dst io.Writer) (*RepairResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if p == nil || len(p.Actions) == 0 || size < 0 || size > bookio.MaxBook || src == nil || dst == nil {
		return nil, fmt.Errorf("invalid input or empty preview")
	}
	for _, a := range p.Actions {
		if !a.Automated {
			return nil, fmt.Errorf("manual action required for %s", a.Type)
		}
	}
	switch format {
	case ".epub":
		return epub.RepairTo(ctx, src, size, p, dst)
	case ".pdf":
		return pdf.RepairTo(ctx, src, size, p, dst)
	default:
		return nil, fmt.Errorf("unsupported book type %q", format)
	}
}
