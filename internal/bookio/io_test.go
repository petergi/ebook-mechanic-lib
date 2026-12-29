package bookio

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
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

func TestExclusiveCopy(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "book")
	target := filepath.Join(dir, "backup")
	if err := os.WriteFile(source, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Copy(ctx, source, target); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	ctx = context.Background()
	if err := Copy(ctx, source, target); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("edited"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Copy(ctx, source, target); !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
	if err := Copy(ctx, target, source); !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
	if err := Copy(ctx, source, source); !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
	if err := Copy(ctx, dir, target); err == nil {
		t.Fatal("accepted directory")
	}
	if runtime.GOOS != "windows" {
		link := filepath.Join(dir, "link")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		if err := Copy(ctx, source, link); !errors.Is(err, os.ErrExist) {
			t.Fatal(err)
		}
		if err := Copy(ctx, link, filepath.Join(dir, "fresh")); err == nil {
			t.Fatal("accepted source link")
		}
	}
	for name, want := range map[string]string{target: "original", source: "edited"} {
		got, err := os.ReadFile(filepath.Clean(name))
		if err != nil || string(got) != want {
			t.Fatal(name, err)
		}
	}
}
