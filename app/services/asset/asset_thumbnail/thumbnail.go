package asset_thumbnail

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"log/slog"
	"net/http"
	"path"
	"strings"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/disintegration/imaging"
	"golang.org/x/sync/singleflight"

	_ "image/png"

	_ "golang.org/x/image/webp"

	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/internal/infrastructure/object"
	"github.com/Southclaws/storyden/internal/mime"
)

const ThumbnailsSubdirectory = "thumbnails"

var Widths = []int{320, 640, 1280}

const (
	jpegQuality = 78
	maxPixels   = 80_000_000
	maxParallel = 2
)

// ErrNotResizable means the asset should be served as uploaded.
var ErrNotResizable = fault.New("asset is not a resizable image")

var resizableMIMEs = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

type Thumbnailer struct {
	logger   *slog.Logger
	objects  object.Storer
	inflight singleflight.Group
	slots    chan struct{}
}

func New(logger *slog.Logger, objects object.Storer) *Thumbnailer {
	return &Thumbnailer{
		logger:  logger,
		objects: objects,
		slots:   make(chan struct{}, maxParallel),
	}
}

// Bucket rounds a requested width up to the nearest fixed size so a handful
// of stored variants serve every client.
func Bucket(requested int) int {
	for _, w := range Widths {
		if requested <= w {
			return w
		}
	}
	return Widths[len(Widths)-1]
}

func ThumbnailPath(a *asset.Asset, width int) string {
	return path.Join(ThumbnailsSubdirectory, fmt.Sprintf("%s-%d", a.ID.String(), width))
}

// ThumbnailAsset describes a stored variant so download headers carry its own
// type and length rather than the original's.
func ThumbnailAsset(a *asset.Asset, mimeType string, size int) *asset.Asset {
	t := *a
	t.MIME = mime.New(mimeType)
	t.Size = size
	return &t
}

// Open returns a variant of an image asset at most `width` pixels wide,
// creating and storing it on first request. An image that is already narrow
// enough is stored as-is, so the source is only ever inspected once.
func (t *Thumbnailer) Open(ctx context.Context, a *asset.Asset, requested int) (io.ReadSeeker, int64, string, error) {
	if !resizableMIMEs[strings.ToLower(a.MIME.String())] {
		return nil, 0, "", ErrNotResizable
	}

	width := Bucket(requested)
	thumbPath := ThumbnailPath(a, width)

	if b, err := t.readStored(ctx, thumbPath); err == nil {
		return bytes.NewReader(b), int64(len(b)), http.DetectContentType(b), nil
	}

	v, err, _ := t.inflight.Do(thumbPath, func() (any, error) {
		return t.generate(context.WithoutCancel(ctx), a, width, thumbPath)
	})
	if err != nil {
		return nil, 0, "", err
	}

	b := v.([]byte)
	return bytes.NewReader(b), int64(len(b)), http.DetectContentType(b), nil
}

func (t *Thumbnailer) readStored(ctx context.Context, p string) ([]byte, error) {
	exists, err := t.objects.Exists(ctx, p)
	if err != nil || !exists {
		return nil, fault.New("no stored thumbnail")
	}

	r, _, err := t.objects.Read(ctx, p)
	if err != nil {
		return nil, err
	}
	if c, ok := r.(io.Closer); ok {
		defer c.Close()
	}

	return io.ReadAll(r)
}

func (t *Thumbnailer) generate(ctx context.Context, a *asset.Asset, width int, thumbPath string) ([]byte, error) {
	t.slots <- struct{}{}
	defer func() { <-t.slots }()

	src, err := t.readSource(ctx, a)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out, err := Resize(src, width)
	if err != nil {
		t.logger.Warn("thumbnail could not be created",
			slog.String("asset_id", a.ID.String()),
			slog.String("error", err.Error()))
		return nil, ErrNotResizable
	}

	if err := t.objects.Write(ctx, thumbPath, bytes.NewReader(out), int64(len(out))); err != nil {
		t.logger.Warn("thumbnail could not be stored",
			slog.String("asset_id", a.ID.String()),
			slog.String("error", err.Error()))
	}

	return out, nil
}

func (t *Thumbnailer) readSource(ctx context.Context, a *asset.Asset) ([]byte, error) {
	r, _, err := t.objects.Read(ctx, asset.BuildAssetPath(a.Name))
	if err != nil {
		return nil, err
	}
	if c, ok := r.(io.Closer); ok {
		defer c.Close()
	}
	return io.ReadAll(r)
}

// Resize returns src as a JPEG at most width pixels wide, upright according to
// its EXIF orientation. A source that is already narrow enough comes back
// unchanged, because re-encoding it would only cost quality and often bytes.
func Resize(src []byte, width int) ([]byte, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(src))
	if err != nil {
		return nil, err
	}
	if cfg.Width*cfg.Height > maxPixels {
		return nil, fault.New("image too large to resize")
	}
	if cfg.Width <= width && cfg.Height <= width {
		return src, nil
	}

	img, err := imaging.Decode(bytes.NewReader(src), imaging.AutoOrientation(true))
	if err != nil {
		return nil, err
	}

	if img.Bounds().Dx() <= width {
		return src, nil
	}

	resized := imaging.Resize(img, width, 0, imaging.CatmullRom)
	b := resized.Bounds()
	flat := imaging.Overlay(imaging.New(b.Dx(), b.Dy(), color.White), resized, image.Pt(0, 0), 1)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, flat, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, err
	}

	if buf.Len() >= len(src) {
		return src, nil
	}

	return buf.Bytes(), nil
}
