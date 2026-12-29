package ebmlib

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
)

func TestCancelledValidation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ValidatePDFReaderWithContext(ctx, bytes.NewReader(nil)); !errors.Is(err, context.Canceled) {
		t.Errorf("PDF ignored cancellation: %v", err)
	}
	if _, err := ValidateEPUBReaderWithContext(ctx, bytes.NewReader(nil), 0); !errors.Is(err, context.Canceled) {
		t.Errorf("EPUB ignored cancellation: %v", err)
	}
}

type failingOutput struct{}

func (failingOutput) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestRepairToFailure(t *testing.T) {
	var data bytes.Buffer
	z := zip.NewWriter(&data)
	if _, err := z.Create("mimetype"); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	p := &RepairPreview{Actions: []RepairAction{{Type: "fix_mimetype_content", Automated: true}}}
	opt := RepairOptions{}
	for _, ext := range []string{".epub", ".pdf"} {
		r, err := opt.RepairTo(context.Background(), ext, bytes.NewReader(data.Bytes()), int64(data.Len()), p, failingOutput{})
		if !errors.Is(err, io.ErrClosedPipe) || r != nil {
			t.Errorf("%s writer failure ignored: %v %v", ext, r, err)
		}
	}
	p.Actions[0].Automated = false
	if _, err := opt.RepairTo(context.Background(), ".epub", bytes.NewReader(nil), 0, p, io.Discard); err == nil {
		t.Error("accepted manual actions")
	}
}
