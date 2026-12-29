// Package bookio bounds book input and checks publication errors.
package bookio

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/petergi/ebook-mechanic-lib/internal/ports"
)

// MaxBook, MaxEntry and MaxExpanded bound file and decoded archive sizes.
const (
	MaxBook     = 256 << 20
	MaxEntry    = 64 << 20
	MaxExpanded = 512 << 20
)

// Reader checks cancellation before reading another chunk.
type Reader struct {
	Context context.Context
	Source  io.Reader
}

func (r Reader) Read(p []byte) (int, error) {
	if err := r.Context.Err(); err != nil {
		return 0, err
	}
	return r.Source.Read(p)
}

// Read rejects inputs exceeding limit rather than returning a partial book.
func Read(ctx context.Context, source io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(Reader{ctx, source}, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("book input exceeds %d bytes", limit)
	}
	return data, ctx.Err()
}

// CheckZIP checks the declared per-entry and total expanded sizes.
func CheckZIP(z *zip.Reader) error {
	var total uint64
	for _, f := range z.File {
		if f.UncompressedSize64 > MaxEntry || f.UncompressedSize64 > MaxExpanded-total {
			return fmt.Errorf("EPUB exceeds decoded size limit")
		}
		total += f.UncompressedSize64
	}
	return nil
}

// RepairFunc writes a candidate without taking ownership of the handles.
type RepairFunc func(context.Context, io.ReaderAt, int64, *ports.RepairPreview, io.Writer) (*ports.RepairResult, error)

// Apply keeps the path API while refusing to truncate existing destinations.
func Apply(ctx context.Context, source, target string, preview *ports.RepairPreview, repair RepairFunc) (*ports.RepairResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if preview == nil || len(preview.Actions) == 0 {
		return &ports.RepairResult{Error: errors.New("no repair actions to apply")}, nil
	}
	input, err := os.Open(source) // #nosec G304 -- the public path API reads the caller-selected book.
	if err != nil {
		return nil, err
	}
	defer func() { _ = input.Close() }()
	info, err := input.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > MaxBook {
		return nil, errors.New("expected a regular book within the size limit")
	}
	output, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600) // #nosec G304 -- caller-selected output, exclusive creation only.
	if err != nil {
		return nil, err
	}
	result, err := repair(ctx, input, info.Size(), preview, output)
	if err = errors.Join(err, finish(output), ctx.Err()); err != nil {
		return nil, err
	}
	result.BackupPath = target
	return result, nil
}

type syncCloser interface {
	Sync() error
	Close() error
}

func finish(out syncCloser) error { return errors.Join(out.Sync(), out.Close()) }
