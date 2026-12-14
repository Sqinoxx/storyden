package asset_preview

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"path"
	"strings"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"golang.org/x/sync/singleflight"

	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/internal/infrastructure/object"
	"github.com/Southclaws/storyden/internal/mime"
)

const PreviewsSubdirectory = "previews"

var (
	ErrNotConvertible = fault.New("asset has no PDF preview", ftag.With(ftag.NotFound))
	ErrUnavailable    = fault.New("no PDF converter on this server", ftag.With(ftag.NotFound))
	ErrConvertFailed  = fault.New("PDF preview could not be created", ftag.With(ftag.NotFound))
)

var convertibleMIMEs = map[string]string{
	"application/msword": ".doc",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document":   ".docx",
	"application/vnd.ms-powerpoint":                                             ".ppt",
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": ".pptx",
	"application/vnd.openxmlformats-officedocument.presentationml.slideshow":    ".ppsx",
	"application/vnd.oasis.opendocument.text":                                   ".odt",
	"application/vnd.oasis.opendocument.presentation":                           ".odp",
	"application/rtf": ".rtf",
	"text/rtf":        ".rtf",
}

var convertibleExtensions = map[string]bool{
	".doc": true, ".docx": true, ".ppt": true, ".pptx": true, ".pps": true,
	".ppsx": true, ".odt": true, ".odp": true, ".rtf": true,
}

// Converter turns an office document into PDF bytes. ext is the source
// extension including the dot, which the converter needs to pick a filter.
type Converter interface {
	Available() bool
	ConvertToPDF(ctx context.Context, src io.Reader, ext string) ([]byte, error)
}

type Previewer struct {
	logger    *slog.Logger
	objects   object.Storer
	converter Converter
	inflight  singleflight.Group
}

func New(logger *slog.Logger, objects object.Storer, converter Converter) *Previewer {
	return &Previewer{
		logger:    logger,
		objects:   objects,
		converter: converter,
	}
}

// SourceExtension reports the extension LibreOffice should treat the asset as,
// and whether the asset is a document this service can preview at all.
func SourceExtension(a *asset.Asset) (string, bool) {
	if ext, ok := convertibleMIMEs[strings.ToLower(a.MIME.String())]; ok {
		return ext, true
	}

	slug := a.Name.String()
	if i := strings.LastIndex(slug, "-"); i >= 0 {
		ext := "." + strings.ToLower(slug[i+1:])
		if convertibleExtensions[ext] {
			return ext, true
		}
	}

	return "", false
}

func PreviewPath(a *asset.Asset) string {
	return path.Join(PreviewsSubdirectory, a.ID.String()+".pdf")
}

// PreviewAsset describes the converted PDF as an asset of its own so that the
// download headers name it "<name>.pdf" and let the browser render it inline.
func PreviewAsset(a *asset.Asset, size int) *asset.Asset {
	slug := a.Name.String()
	if i := strings.LastIndex(slug, "-"); i >= 0 && convertibleExtensions["."+strings.ToLower(slug[i+1:])] {
		slug = slug[:i]
	}

	p := *a
	p.Name = asset.NewFilepathFilename(slug + "-pdf")
	p.MIME = mime.New("application/pdf")
	p.Size = size
	return &p
}

// Open returns the PDF rendering of an office document, converting it on the
// first request and serving the stored copy after that. Asset bytes never
// change for an ID, so a stored preview never goes stale.
func (p *Previewer) Open(ctx context.Context, a *asset.Asset) (io.ReadSeeker, int64, error) {
	ext, ok := SourceExtension(a)
	if !ok {
		return nil, 0, fault.Wrap(ErrNotConvertible, fctx.With(ctx), fmsg.WithDesc("unsupported type", "Für diese Datei gibt es keine PDF-Vorschau."))
	}

	previewPath := PreviewPath(a)
	ctx = fctx.WithMeta(ctx, "asset_id", a.ID.String(), "preview_path", previewPath)

	if r, size, err := p.readStored(ctx, previewPath); err == nil {
		return r, size, nil
	}

	if !p.converter.Available() {
		return nil, 0, fault.Wrap(ErrUnavailable, fctx.With(ctx), fmsg.WithDesc("no converter", "Die Vorschau ist auf diesem Server nicht verfügbar."))
	}

	pdf, err, _ := p.inflight.Do(a.ID.String(), func() (any, error) {
		return p.convert(context.WithoutCancel(ctx), a, ext, previewPath)
	})
	if err != nil {
		return nil, 0, err
	}

	b := pdf.([]byte)
	return bytes.NewReader(b), int64(len(b)), nil
}

func (p *Previewer) readStored(ctx context.Context, previewPath string) (io.ReadSeeker, int64, error) {
	exists, err := p.objects.Exists(ctx, previewPath)
	if err != nil || !exists {
		return nil, 0, fault.New("no stored preview")
	}

	r, size, err := p.objects.Read(ctx, previewPath)
	if err != nil {
		return nil, 0, err
	}

	if rs, ok := r.(io.ReadSeeker); ok {
		return rs, size, nil
	}

	b, err := io.ReadAll(r)
	if c, ok := r.(io.Closer); ok {
		c.Close()
	}
	if err != nil {
		return nil, 0, err
	}

	return bytes.NewReader(b), int64(len(b)), nil
}

func (p *Previewer) convert(ctx context.Context, a *asset.Asset, ext, previewPath string) ([]byte, error) {
	src, _, err := p.objects.Read(ctx, asset.BuildAssetPath(a.Name))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if c, ok := src.(io.Closer); ok {
		defer c.Close()
	}

	pdf, err := p.converter.ConvertToPDF(ctx, src, ext)
	if err != nil {
		p.logger.Warn("office preview conversion failed", slog.String("asset_id", a.ID.String()), slog.String("error", err.Error()))
		return nil, fault.Wrap(ErrConvertFailed, fctx.With(ctx), fmsg.WithDesc(err.Error(), "Die Vorschau konnte nicht erstellt werden."))
	}

	if err := p.objects.Write(ctx, previewPath, bytes.NewReader(pdf), int64(len(pdf))); err != nil {
		p.logger.Warn("office preview could not be stored", slog.String("asset_id", a.ID.String()), slog.String("error", err.Error()))
	}

	return pdf, nil
}
