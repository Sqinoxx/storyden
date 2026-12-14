package asset_preview

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Southclaws/fault/ftag"
	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/infrastructure/object"
	"github.com/Southclaws/storyden/internal/mime"
)

type slowConverter struct {
	calls atomic.Int32
	delay time.Duration
}

func (s *slowConverter) Available() bool { return true }

func (s *slowConverter) ConvertToPDF(ctx context.Context, src io.Reader, ext string) ([]byte, error) {
	s.calls.Add(1)
	time.Sleep(s.delay)
	b, err := io.ReadAll(src)
	if err != nil {
		return nil, err
	}
	return append([]byte("%PDF-"+ext+"-"), b...), nil
}

func newTestAsset(t *testing.T, objects object.Storer, slug, mimeType string, data []byte) *asset.Asset {
	t.Helper()
	id := xid.New()
	a := &asset.Asset{
		ID:   id,
		Name: asset.NewFilepathFilename(id.String() + "-" + slug),
		MIME: mime.New(mimeType),
		Size: len(data),
	}
	require.NoError(t, objects.Write(context.Background(), asset.BuildAssetPath(a.Name), bytes.NewReader(data), int64(len(data))))
	return a
}

func newStorer(t *testing.T) object.Storer {
	return object.NewLocalStorer(config.Config{AssetStorageLocalPath: t.TempDir()})
}

func TestSourceExtension(t *testing.T) {
	cases := []struct {
		slug, mime, want string
		ok               bool
	}{
		{"vortrag-pptx", "application/vnd.openxmlformats-officedocument.presentationml.presentation", ".pptx", true},
		{"befund-docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", ".docx", true},
		{"alt-doc", "application/msword", ".doc", true},
		{"alt-ppt", "application/octet-stream", ".ppt", true},
		{"notiz-odt", "application/zip", ".odt", true},
		{"tabelle-xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "", false},
		{"skript-pdf", "application/pdf", "", false},
		{"bild-png", "image/png", "", false},
	}

	for _, c := range cases {
		a := &asset.Asset{Name: asset.NewFilepathFilename(xid.New().String() + "-" + c.slug), MIME: mime.New(c.mime)}
		ext, ok := SourceExtension(a)
		require.Equal(t, c.ok, ok, c.slug)
		require.Equal(t, c.want, ext, c.slug)
	}
}

func TestPreviewAssetIsNamedAsPDF(t *testing.T) {
	a := &asset.Asset{
		ID:   xid.New(),
		Name: asset.NewFilepathFilename("cv1abc-endo-vorlesung-pptx"),
		MIME: mime.New("application/vnd.openxmlformats-officedocument.presentationml.presentation"),
		Size: 10,
	}

	p := PreviewAsset(a, 42)

	require.Equal(t, "cv1abc-endo-vorlesung-pdf", p.Name.String())
	require.Equal(t, "application/pdf", p.MIME.String())
	require.Equal(t, 42, p.Size)
	require.Equal(t, "cv1abc-endo-vorlesung-pptx", a.Name.String(), "the original asset must not be changed")
}

func TestOpenConvertsOnceAndStoresThePDF(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()
	objects := newStorer(t)
	conv := &slowConverter{}
	p := New(slog.Default(), objects, conv)

	a := newTestAsset(t, objects, "befund-docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", []byte("word"))

	first, size, err := p.Open(ctx, a)
	r.NoError(err)
	got, err := io.ReadAll(first)
	r.NoError(err)
	r.Equal([]byte("%PDF-.docx-word"), got)
	r.Equal(int64(len(got)), size)

	exists, err := objects.Exists(ctx, PreviewPath(a))
	r.NoError(err)
	r.True(exists)

	second, _, err := p.Open(ctx, a)
	r.NoError(err)
	again, err := io.ReadAll(second)
	r.NoError(err)
	if c, ok := second.(io.Closer); ok {
		c.Close()
	}
	r.Equal(got, again)
	r.Equal(int32(1), conv.calls.Load())
}

func TestOpenSharesOneConversionBetweenConcurrentRequests(t *testing.T) {
	objects := newStorer(t)
	conv := &slowConverter{delay: 100 * time.Millisecond}
	p := New(slog.Default(), objects, conv)

	a := newTestAsset(t, objects, "vortrag-pptx", "application/vnd.openxmlformats-officedocument.presentationml.presentation", []byte("folien"))

	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, _, err := p.Open(context.Background(), a)
			require.NoError(t, err)
			b, _ := io.ReadAll(r)
			require.Equal(t, []byte("%PDF-.pptx-folien"), b)
		}()
	}
	wg.Wait()

	require.Equal(t, int32(1), conv.calls.Load())
}

func TestOpenRejectsUnconvertibleAndUnavailable(t *testing.T) {
	ctx := context.Background()
	objects := newStorer(t)

	png := newTestAsset(t, objects, "bild-png", "image/png", []byte("png"))
	_, _, err := New(slog.Default(), objects, &slowConverter{}).Open(ctx, png)
	require.ErrorIs(t, err, ErrNotConvertible)
	require.Equal(t, ftag.NotFound, ftag.Get(err))

	docx := newTestAsset(t, objects, "befund-docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", []byte("word"))
	_, _, err = New(slog.Default(), objects, &SofficeConverter{}).Open(ctx, docx)
	require.ErrorIs(t, err, ErrUnavailable)
	require.Equal(t, ftag.NotFound, ftag.Get(err))
}

func TestSofficeConvertsOfficeFiles(t *testing.T) {
	conv := NewSofficeConverter()
	if !conv.Available() {
		t.Skip("LibreOffice is not installed")
	}

	for _, name := range []string{"sample.docx", "sample.pptx", "sample.docx"} {
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile("testdata/" + name)
			require.NoError(t, err)

			pdf, err := conv.ConvertToPDF(context.Background(), bytes.NewReader(src), filepath.Ext(name))
			require.NoError(t, err)
			require.True(t, bytes.HasPrefix(pdf, []byte("%PDF-")), "output must be a PDF")
		})
	}
}
