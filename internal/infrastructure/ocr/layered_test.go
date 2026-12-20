package ocr

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Southclaws/storyden/internal/config"
)

type recordingImageClient struct {
	calls int
}

func (c *recordingImageClient) ExtractText(ctx context.Context, data []byte, mimeType string) (Result, error) {
	c.calls++
	return Result{Text: "image ocr text", Engine: "test-image"}, nil
}

type unavailableRasterizer struct{}

func (unavailableRasterizer) Available() bool { return false }
func (unavailableRasterizer) Rasterize(ctx context.Context, pdfPath, outDir string, maxPages, dpi int) ([]string, error) {
	return nil, errors.New("not available")
}

func TestLayeredClient_PDFWithTextLayerSkipsImageOCR(t *testing.T) {
	img := &recordingImageClient{}
	c := NewLayeredClient(slog.Default(), img, unavailableRasterizer{}, nil, config.Config{OCRPDFRasterizeEnabled: true})

	data := makeTextPDF(t, "Spanisch fuer Mediziner im vierten Semester ist Pflicht")

	result, err := c.ExtractText(context.Background(), data, "application/pdf")
	require.NoError(t, err)
	assert.Contains(t, result.Text, "Spanisch")
	assert.Equal(t, "pdf-textlayer", result.Engine)
	assert.Equal(t, 0, img.calls, "image OCR must not run when the text layer is already usable")
}

func TestLayeredClient_PDFWithoutTextLayerAndNoRasterizerFails(t *testing.T) {
	c := NewLayeredClient(slog.Default(), nil, unavailableRasterizer{}, nil, config.Config{OCRPDFRasterizeEnabled: true})

	data := makeEmptyPDF(t)

	_, err := c.ExtractText(context.Background(), data, "application/pdf")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrNoTextLayer)
}

func TestLayeredClient_UnsupportedMIME(t *testing.T) {
	c := NewLayeredClient(slog.Default(), nil, nil, nil, config.Config{})

	_, err := c.ExtractText(context.Background(), []byte("data"), "application/zip")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrUnsupportedMIME)
}

func TestLayeredClient_ImageRoutesDirectlyToImageOCR(t *testing.T) {
	img := &recordingImageClient{}
	c := NewLayeredClient(slog.Default(), img, nil, nil, config.Config{})

	result, err := c.ExtractText(context.Background(), []byte("fakeimage"), "image/png")
	require.NoError(t, err)
	assert.Equal(t, "image ocr text", result.Text)
	assert.Equal(t, 1, img.calls)
}

type pageRasterizer struct{ pages []string }

func (pageRasterizer) Available() bool { return true }
func (r pageRasterizer) Rasterize(ctx context.Context, pdfPath, outDir string, maxPages, dpi int) ([]string, error) {
	paths := make([]string, len(r.pages))
	for i, content := range r.pages {
		paths[i] = filepath.Join(outDir, fmt.Sprintf("page-%d.png", i))
		if err := os.WriteFile(paths[i], []byte(content), 0o600); err != nil {
			return nil, err
		}
	}
	return paths, nil
}

type echoImageClient struct{}

func (echoImageClient) ExtractText(ctx context.Context, data []byte, mimeType string) (Result, error) {
	return Result{Text: string(data), Engine: "test-image"}, nil
}

func TestLayeredClient_RasterisedPagesKeepPageBreaks(t *testing.T) {
	raster := pageRasterizer{pages: []string{"Anamnese", "", "Speicheltest"}}
	c := NewLayeredClient(slog.Default(), echoImageClient{}, raster, nil, config.Config{OCRPDFRasterizeEnabled: true})

	result, err := c.ExtractText(context.Background(), makeEmptyPDF(t), "application/pdf")
	require.NoError(t, err)
	assert.Equal(t, "pdftoppm+ocr", result.Engine)

	pages := strings.Split(strings.TrimSuffix(result.Text, PageBreak), PageBreak)
	require.Len(t, pages, 3)
	assert.Contains(t, pages[0], "Anamnese")
	assert.Contains(t, pages[2], "Speicheltest")
}

func TestLayeredClient_LeadingBlankPageKeepsPageBreak(t *testing.T) {
	raster := pageRasterizer{pages: []string{"", "Speicheltest"}}
	c := NewLayeredClient(slog.Default(), echoImageClient{}, raster, nil, config.Config{OCRPDFRasterizeEnabled: true})

	result, err := c.ExtractText(context.Background(), makeEmptyPDF(t), "application/pdf")
	require.NoError(t, err)
	assert.Equal(t, 1, strings.Index(result.Text, "Speicheltest")-strings.Index(result.Text, PageBreak))
}
