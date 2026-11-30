package ocr

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/ledongthuc/pdf"
)

// PDFPageCount reads the page count with poppler's `pdfinfo` in a memory
// capped process when it is installed, and falls back to the pure Go parser.
func PDFPageCount(ctx context.Context, data []byte) (int, error) {
	if bin, err := exec.LookPath("pdfinfo"); err == nil {
		if n, err := pdfinfoPages(ctx, bin, data); err == nil {
			return n, nil
		}
	}
	return pdfPagesInProcess(data)
}

func pdfinfoPages(ctx context.Context, bin string, data []byte) (int, error) {
	dir, err := os.MkdirTemp("", "storyden_pdf_pages_*")
	if err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "input.pdf")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}

	out := cappedBuffer{limit: 64 * 1024}
	cmd := memoryLimitedCommand(ctx, popplerMemoryLimitKB, bin, path)
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}
	return parsePdfinfoPages(out.Bytes())
}

func parsePdfinfoPages(out []byte) (int, error) {
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), ":")
		if !ok || strings.TrimSpace(k) != "Pages" {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0, fault.Wrap(err)
		}
		return n, nil
	}
	return 0, fault.New("pdfinfo output has no page count")
}

func pdfPagesInProcess(data []byte) (n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			n, err = 0, fault.Newf("pdf page count panicked: %v", r)
		}
	}()

	rd, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return 0, fault.Wrap(err)
	}
	return rd.NumPage(), nil
}
