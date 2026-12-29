package reporter

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Reserve creates a private report without replacing existing files.
func Reserve(path string) (*os.File, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".epub", ".pdf":
		return nil, errors.New("report cannot be an ebook")
	}
	if filepath.Clean(path) != path {
		raw, _ := filepath.Split(path)
		a, e := os.Stat(raw)
		b, e2 := os.Stat(filepath.Dir(path))
		if e != nil || e2 != nil || !os.SameFile(a, b) {
			return nil, fmt.Errorf("ambiguous report path %q", path)
		}
	}
	return os.OpenFile(filepath.Clean(path), os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
}

func writeNew(path string, write func(io.Writer) error) error {
	file, err := Reserve(path)
	if err != nil {
		return err
	}
	return errors.Join(write(file), file.Sync(), file.Close())
}
