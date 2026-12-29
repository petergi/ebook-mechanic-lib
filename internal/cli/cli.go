package cli

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/petergi/ebook-mechanic-lib/internal/bookio"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/petergi/ebook-mechanic-lib/internal/adapters/reporter"
	"github.com/petergi/ebook-mechanic-lib/internal/domain"
	"github.com/petergi/ebook-mechanic-lib/internal/ports"
	"github.com/petergi/ebook-mechanic-lib/pkg/ebmlib"
)

// ExitCode values represent CLI process results.
const (
	ExitCodeOK       = 0
	ExitCodeWarning  = 1
	ExitCodeError    = 2
	ExitCodeInternal = 3
)

// ExitError wraps a process exit code.
type ExitError struct {
	Code int
	Err  error
}

func (e ExitError) Error() string {
	if e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

// ParseFormat parses the output format flag.
func ParseFormat(raw string) (ports.OutputFormat, error) {
	switch strings.ToLower(raw) {
	case "json":
		return ports.FormatJSON, nil
	case "text":
		return ports.FormatText, nil
	case "markdown", "md":
		return ports.FormatMarkdown, nil
	default:
		return "", fmt.Errorf("unsupported format %q", raw)
	}
}

// ValidateFormat validates the output format flag.
func ValidateFormat(raw string) error {
	_, err := ParseFormat(raw)
	return err
}

// BuildReporter constructs a reporter with optional filtering.
func BuildReporter(format ports.OutputFormat, filter *reporter.Filter) ports.Reporter {
	switch format {
	case ports.FormatJSON:
		if filter != nil {
			return reporter.NewJSONReporterWithFilter(filter)
		}
		return reporter.NewJSONReporter()
	case ports.FormatText:
		if filter != nil {
			return reporter.NewTextReporterWithFilter(filter)
		}
		return reporter.NewTextReporter()
	case ports.FormatMarkdown:
		if filter != nil {
			return reporter.NewMarkdownReporterWithFilter(filter)
		}
		return reporter.NewMarkdownReporter()
	case ports.FormatHTML, ports.FormatXML:
		if filter != nil {
			return reporter.NewTextReporterWithFilter(filter)
		}
		return reporter.NewTextReporter()
	default:
		if filter != nil {
			return reporter.NewTextReporterWithFilter(filter)
		}
		return reporter.NewTextReporter()
	}
}

// BuildSeverityFilter builds a severity filter from CLI flags.
func BuildSeverityFilter(minSeverity string, severities []string) (*reporter.Filter, error) {
	if minSeverity == "" && len(severities) == 0 {
		return nil, nil
	}

	filter := reporter.NewFilter()
	if minSeverity != "" {
		sev, err := parseSeverity(minSeverity)
		if err != nil {
			return nil, err
		}
		filter.MinSeverity = sev
	}

	if len(severities) > 0 {
		for _, raw := range severities {
			sev, err := parseSeverity(raw)
			if err != nil {
				return nil, err
			}
			filter.Severities = append(filter.Severities, sev)
		}
	}

	return filter, nil
}

func parseSeverity(raw string) (domain.Severity, error) {
	switch strings.ToLower(raw) {
	case "error", "errors":
		return domain.SeverityError, nil
	case "warning", "warnings":
		return domain.SeverityWarning, nil
	case "info", "information":
		return domain.SeverityInfo, nil
	default:
		return "", fmt.Errorf("unsupported severity %q", raw)
	}
}

// ExitWithReport maps a validation report to a process exit code.
func ExitWithReport(report *domain.ValidationReport) error {
	if report == nil {
		return ExitError{Code: ExitCodeInternal, Err: errors.New("no report generated")}
	}

	if report.HasErrors() {
		return ExitError{Code: ExitCodeError}
	}
	if report.HasWarnings() {
		return ExitError{Code: ExitCodeWarning}
	}
	return ExitError{Code: ExitCodeOK}
}

// ExitWithBatchResult maps a batch result to a process exit code.
func ExitWithBatchResult(result BatchResult) error {
	if result.InternalError != nil {
		return ExitError{Code: ExitCodeInternal, Err: result.InternalError}
	}
	if result.HasErrors {
		return ExitError{Code: ExitCodeError}
	}
	if result.HasWarnings {
		return ExitError{Code: ExitCodeWarning}
	}
	return ExitError{Code: ExitCodeOK}
}

// ValidateFile validates a file based on its extension.
func ValidateFile(ctx context.Context, path string) (*domain.ValidationReport, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".epub":
		return ebmlib.ValidateEPUBWithContext(ctx, path)
	case ".pdf":
		return ebmlib.ValidatePDFWithContext(ctx, path)
	default:
		return nil, fmt.Errorf("unsupported file type: %s", ext)
	}
}

// ValidateReader validates a reader given the file type.
func ValidateReader(ctx context.Context, reader io.Reader, size int64, fileType string) (*domain.ValidationReport, error) {
	switch strings.ToLower(fileType) {
	case "epub":
		return ebmlib.ValidateEPUBReaderWithContext(ctx, reader, size)
	case "pdf":
		return ebmlib.ValidatePDFReaderWithContext(ctx, reader)
	default:
		return nil, fmt.Errorf("unsupported file type: %s", fileType)
	}
}

// RepairFile validates and repairs a file according to options.
func RepairFile(ctx context.Context, path string, opts RepairOptions) (*ports.RepairResult, *domain.ValidationReport, error) {
	var initial os.FileInfo
	var original [32]byte
	if opts.InPlace {
		var err error
		initial, original, err = inspectOriginal(path, opts.Backup)
		if err != nil {
			return nil, nil, err
		}
	}
	fileType := strings.ToLower(filepath.Ext(path))
	report, err := ValidateFile(ctx, path)
	if err != nil {
		return nil, nil, err
	}

	if report.IsValid {
		return &ports.RepairResult{Success: true, ActionsApplied: []ports.RepairAction{}}, report, nil
	}

	var preview *ports.RepairPreview
	switch fileType {
	case ".epub":
		preview, err = ebmlib.PreviewEPUBRepairWithContext(ctx, path)
	case ".pdf":
		preview, err = ebmlib.PreviewPDFRepairWithContext(ctx, path)
	default:
		return nil, nil, fmt.Errorf("unsupported file type: %s", fileType)
	}
	if err != nil {
		return nil, report, err
	}

	outputPath := opts.OutputPath
	if !opts.InPlace && outputPath == "" {
		outputPath = defaultRepairedPath(path)
	}
	if opts.InPlace {
		outputPath, err = createTempPath(path)
		if err != nil {
			return nil, report, err
		}
	}

	var result *ports.RepairResult
	switch fileType {
	case ".epub":
		result, err = ebmlib.RepairEPUBWithPreviewContext(ctx, path, preview, outputPath)
	case ".pdf":
		result, err = ebmlib.RepairPDFWithPreviewContext(ctx, path, preview, outputPath)
	}
	if err != nil {
		return result, report, err
	}

	if result == nil || result.Error != nil || !result.Success || len(result.ActionsApplied) == 0 {
		return result, report, errors.New("repair incomplete, original retained")
	}
	result.BackupPath = ""
	finalReport, err := ValidateFile(ctx, outputPath)
	if err != nil || finalReport == nil {
		result.Success = false
		return result, report, errors.Join(err, errors.New("cannot verify candidate"))
	}
	result.Report = finalReport
	if !finalReport.IsValid {
		result.Success = false
		return result, finalReport, nil
	}
	if opts.InPlace {
		result.Success = false
		result.BackupPath, err = publishCopy(ctx, path, outputPath, opts.BackupDir, initial, original)
		if err != nil {
			return result, report, err
		}
		result.Success = true
		finalReport.FilePath = path
	}
	return result, finalReport, nil
}

// DefaultRepairedPath inserts .repaired before the book extension.
func DefaultRepairedPath(path string) string {
	return defaultRepairedPath(path)
}

func defaultRepairedPath(path string) string {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	return base + ".repaired" + ext
}

func createTempPath(path string) (string, error) {
	// RepairWithPreview requires a new file. Reserve its enclosing directory.
	private, err := os.MkdirTemp(filepath.Dir(path), ".ebm-lib-repair-*")
	if err != nil {
		return "", err
	}
	return filepath.Join(private, "candidate"+filepath.Ext(path)), nil
}

func backupFile(path, backupDir string) (string, error) {
	dir := filepath.Dir(path)
	if backupDir != "" {
		dir = backupDir
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	input, err := os.DirFS(filepath.Dir(path)).Open(filepath.Base(path))
	if err != nil {
		return "", err
	}
	defer func() { _ = input.Close() }()
	info, err := input.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > bookio.MaxBook {
		return "", errors.New("invalid backup source")
	}
	out, err := os.CreateTemp(dir, ".ebm-backup-*.bak")
	if err != nil {
		return "", err
	}
	n, err := io.Copy(out, io.LimitReader(input, bookio.MaxBook+1))
	if err = errors.Join(err, out.Sync(), out.Close()); err != nil {
		return "", err
	}
	if n != info.Size() {
		return "", errors.New("source size changed during backup")
	}
	origin, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	record, err := os.OpenFile(filepath.Clean(out.Name()+".json"), os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	err = errors.Join(json.NewEncoder(record).Encode(map[string]string{"source": origin, "backup": out.Name()}), record.Sync(), record.Close())
	return out.Name(), err
}

func fileDigest(name string) ([32]byte, error) {
	f, err := os.DirFS(filepath.Dir(name)).Open(filepath.Base(name))
	if err != nil {
		return [32]byte{}, err
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, bookio.MaxBook+1))
	if err = errors.Join(err, f.Close()); err != nil {
		return [32]byte{}, err
	}
	if n > bookio.MaxBook {
		return [32]byte{}, errors.New("book exceeds size limit")
	}
	return [32]byte(h.Sum(nil)), nil
}

func inspectOriginal(path string, backup bool) (os.FileInfo, [32]byte, error) {
	if !backup {
		return nil, [32]byte{}, errors.New("in-place repair requires --backup")
	}
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() > bookio.MaxBook || st.Mode().Perm()&0600 != 0600 {
		return nil, [32]byte{}, errors.New("expected a readable and writable regular book")
	}
	// Directory-based opens normalize parent traversals. Refuse any change of identity.
	clean, err := os.Lstat(filepath.Clean(path))
	if err != nil || !os.SameFile(st, clean) {
		return nil, [32]byte{}, errors.New("ambiguous book path")
	}
	sum, err := fileDigest(path)
	return st, sum, err
}

func publishCopy(ctx context.Context, path, candidate, dir string, initial os.FileInfo, original [32]byte) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	backup, err := backupFile(path, dir)
	if err != nil {
		return "", err
	}
	if err = os.Chmod(candidate, initial.Mode().Perm()); err != nil {
		return backup, err
	}
	for _, file := range []string{backup, path} {
		digest, e := fileDigest(file)
		if e != nil || digest != original {
			return backup, errors.New("source or backup changed during repair")
		}
	}
	current, err := os.Lstat(path)
	if err != nil || !os.SameFile(initial, current) || current.Size() != initial.Size() || !current.ModTime().Equal(initial.ModTime()) || current.Mode() != initial.Mode() {
		return backup, errors.New("source changed during repair")
	}
	if err = ctx.Err(); err != nil {
		return backup, err
	}
	return backup, os.Rename(candidate, path)
}
