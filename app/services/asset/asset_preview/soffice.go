package asset_preview

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Southclaws/fault"
)

const (
	convertTimeout = 2 * time.Minute
	maxPDFSize     = 200 << 20
)

// SofficeConverter shells out to a headless LibreOffice. Only one conversion
// runs at a time: each one briefly needs a couple of hundred megabytes and the
// API container shares its memory limit with everything else.
type SofficeConverter struct {
	binary  string
	slots   chan struct{}
	profile string
}

func NewSofficeConverter() Converter {
	for _, name := range []string{"soffice", "libreoffice"} {
		if p, err := exec.LookPath(name); err == nil {
			return &SofficeConverter{
				binary:  p,
				slots:   make(chan struct{}, 1),
				profile: filepath.Join(os.TempDir(), "storyden-soffice-profile"),
			}
		}
	}
	return &SofficeConverter{}
}

func (s *SofficeConverter) Available() bool { return s.binary != "" }

func (s *SofficeConverter) ConvertToPDF(ctx context.Context, src io.Reader, ext string) ([]byte, error) {
	if !s.Available() {
		return nil, ErrUnavailable
	}

	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	dir, err := os.MkdirTemp("", "storyden-preview-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)

	input := filepath.Join(dir, "document"+ext)
	f, err := os.Create(input)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(f, src); err != nil {
		f.Close()
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}

	outDir := filepath.Join(dir, "out")
	// Conversions never overlap, so they can share one profile and skip the
	// several seconds LibreOffice spends creating a fresh one.
	profile := (&url.URL{Scheme: "file", Path: s.profile}).String()

	ctx, cancel := context.WithTimeout(ctx, convertTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, s.binary,
		"--headless", "--norestore", "--nologo", "--nolockcheck", "--nodefault",
		"-env:UserInstallation="+profile,
		"--convert-to", "pdf",
		"--outdir", outDir,
		input,
	)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HOME="+s.profile)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	setProcessGroup(cmd)
	cmd.WaitDelay = 5 * time.Second

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("soffice: %w: %s", err, strings.TrimSpace(output.String()))
	}

	pdfPath := filepath.Join(outDir, "document.pdf")
	info, err := os.Stat(pdfPath)
	if err != nil {
		return nil, fault.New("soffice produced no PDF: " + strings.TrimSpace(output.String()))
	}
	if info.Size() == 0 || info.Size() > maxPDFSize {
		return nil, fault.New("soffice produced an unusable PDF")
	}

	return os.ReadFile(pdfPath)
}
