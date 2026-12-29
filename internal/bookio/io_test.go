package bookio

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

type fault struct{ closed bool }

func (*fault) Sync() error    { return io.ErrShortWrite }
func (f *fault) Close() error { f.closed = true; return io.ErrClosedPipe }
func TestLimitsAndFinish(t *testing.T) {
	f := new(fault)
	if err := finish(f); !f.closed || !errors.Is(err, io.ErrClosedPipe) || !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("lost failure: %v", err)
	}
	if _, err := Read(context.Background(), strings.NewReader("abc"), 2); err == nil {
		t.Fatal("limit ignored")
	}
	z := &zip.Reader{File: []*zip.File{{FileHeader: zip.FileHeader{UncompressedSize64: MaxEntry + 1}}}}
	if CheckZIP(z) == nil {
		t.Fatal("entry limit ignored")
	}
}
