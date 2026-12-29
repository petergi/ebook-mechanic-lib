package cli

import (
	"bytes"
	"context"
	"github.com/petergi/ebook-mechanic-lib/internal/adapters/reporter"
	"github.com/petergi/ebook-mechanic-lib/internal/domain"
	"github.com/petergi/ebook-mechanic-lib/internal/ports"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestBackupDoesNotReplacePriorFile(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "book.pdf")
	if err := os.WriteFile(name, []byte("source"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name+".bak", []byte("first"), 0600); err != nil {
		t.Fatal(err)
	}
	backup, err := backupFile(name, dir)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{name + ".bak": "first", backup: "source"} {
		b, e := fs.ReadFile(os.DirFS(dir), filepath.Base(path))
		if e != nil || string(b) != want {
			t.Fatalf("wrong backup %s %v", path, e)
		}
	}
	if data, e := fs.ReadFile(os.DirFS(dir), filepath.Base(backup)+".json"); e != nil || !bytes.Contains(data, []byte(name)) {
		t.Fatal("missing source record")
	}
	if backup == name+".bak" {
		t.Fatal("overwrote a previous backup")
	}
}

func TestRepairFilePreservesOriginal(t *testing.T) {
	for _, tt := range []struct {
		backup  bool
		input   string
		success bool
	}{{false, "broken", false}, {true, "broken", false}, {true, "%PDF-1.4\n1 0 obj\n<<\n/Type /Catalog\n/Pages 2 0 R\n>>\nendobj\n2 0 obj\n<<\n/Type /Pages\n/Kids []\n/Count 0\n>>\nendobj\nxref\n0 3\n0000000000 65535 f \n0000000009 00000 n \n0000000058 00000 n \ntrailer\n<<\n/Size 3\n/Root 1 0 R\n>>\nstartxref\n115\n", true}} {
		dir := t.TempDir()
		name := filepath.Join(dir, "test.pdf")
		if err := os.WriteFile(name, []byte(tt.input), 0600); err != nil {
			t.Fatal(err)
		}
		result, _, err := RepairFile(context.Background(), name, RepairOptions{InPlace: true, Backup: tt.backup})
		if !tt.success {
			if err == nil && result != nil && result.Success {
				t.Fatal("accepted invalid book")
			}
		} else {
			if err != nil || result == nil || !result.Success {
				t.Fatalf("expected repair: %v %+v", err, result)
			}
			name = result.BackupPath
		}
		data, e := fs.ReadFile(os.DirFS(dir), filepath.Base(name))
		if e != nil || !bytes.Equal(data, []byte(tt.input)) {
			t.Fatal("lost original", e)
		}
	}
}

func TestRejectAmbiguousOriginal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires Unix symlink traversal")
	}
	base, other := t.TempDir(), t.TempDir()
	for _, name := range []string{base, other} {
		if err := os.WriteFile(filepath.Join(name, "book.pdf"), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(other, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(other, "nested"), filepath.Join(base, "link")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := inspectOriginal(base+"/link/../book.pdf", true); err == nil {
		t.Fatal("ambiguous input accepted")
	}

	for _, raw := range []string{base + "/link/..", base + "/link/../*.pdf"} {
		if _, err := collectTargets([]string{raw}, BatchOptions{MaxDepth: -1}); err == nil {
			t.Error("ambiguous batch accepted", raw)
		}
	}
	for _, name := range []string{base, other} {
		data, e := fs.ReadFile(os.DirFS(name), "book.pdf")
		if e != nil || string(data) != name {
			t.Fatal("book changed", e)
		}
	}
}

func TestReportsPreserveOccupiedName(t *testing.T) {
	for _, rep := range []ports.Reporter{reporter.NewJSONReporter(), reporter.NewMarkdownReporter(), reporter.NewTextReporter()} {
		dir := t.TempDir()
		name := filepath.Join(dir, "report.json")
		if err := os.WriteFile(name, []byte("existing"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := rep.WriteToFile(context.Background(), &domain.ValidationReport{}, name, &ports.ReportOptions{}); err == nil {
			t.Error("opened existing destination")
		}
		if b, err := fs.ReadFile(os.DirFS(dir), "report.json"); err != nil || string(b) != "existing" {
			t.Error("existing report overwritten")
		}
	}
}
