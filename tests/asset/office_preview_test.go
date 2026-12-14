package asset_test

import (
	"context"
	"io"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/services/asset/asset_preview"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
)

var fakePreviewPDF = []byte("%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n")

type countingConverter struct {
	available bool
	calls     atomic.Int32
	lastExt   atomic.Value
}

func (c *countingConverter) Available() bool { return c.available }

func (c *countingConverter) ConvertToPDF(ctx context.Context, src io.Reader, ext string) ([]byte, error) {
	c.calls.Add(1)
	c.lastExt.Store(ext)
	if _, err := io.ReadAll(src); err != nil {
		return nil, err
	}
	return fakePreviewPDF, nil
}

func withConverter(c *countingConverter) fx.Option {
	return fx.Decorate(func(asset_preview.Converter) asset_preview.Converter { return c })
}

var formatPDF = &openapi.AssetGetParams{Format: ptr(openapi.AssetGetParamsFormatPdf)}

func TestAsset_OfficePreviewServesConvertedPDF(t *testing.T) {
	conv := &countingConverter{available: true}

	integration.Test(t, noOCR(), e2e.Setup(), withConverter(conv), fx.Invoke(func(
		root context.Context,
		lc fx.Lifecycle,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			ctx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			session := sh.WithSession(ctx)

			pptx := testPPTX(t, "Vorlesung Endodontie")
			a := uploadNamedAsset(t, root, cl, session, "application/octet-stream", "Endo Vorlesung.pptx", pptx)

			preview, err := cl.AssetGetWithResponse(root, a.Filename, formatPDF, session)
			r.NoError(err)
			r.Equal(http.StatusOK, preview.StatusCode())
			r.Equal(fakePreviewPDF, preview.Body)
			r.Equal("application/pdf", preview.HTTPResponse.Header.Get("Content-Type"))
			r.Equal(`inline; filename="endo vorlesung.pdf"`, preview.HTTPResponse.Header.Get("Content-Disposition"))
			r.Equal(".pptx", conv.lastExt.Load())

			named, err := cl.AssetGetWithResponse(root, a.Filename, &openapi.AssetGetParams{
				Format:   ptr(openapi.AssetGetParamsFormatPdf),
				Filename: ptr("Endo Vorlesung.pptx"),
			}, session)
			r.NoError(err)
			r.Equal(http.StatusOK, named.StatusCode())
			r.Equal(`inline; filename="Endo Vorlesung.pdf"`, named.HTTPResponse.Header.Get("Content-Disposition"))
			r.Equal(int32(1), conv.calls.Load(), "the stored PDF must be reused instead of converting again")

			original, err := cl.AssetGetWithResponse(root, a.Filename, nil, session)
			r.NoError(err)
			r.Equal(http.StatusOK, original.StatusCode())
			r.Equal(pptx, original.Body, "without format the original file must still be served")
			r.Contains(original.HTTPResponse.Header.Get("Content-Disposition"), "attachment")
			r.Contains(original.HTTPResponse.Header.Get("Content-Disposition"), ".pptx")

			anon, err := cl.AssetGetWithResponse(root, a.Filename, formatPDF)
			r.NoError(err)
			r.Equal(http.StatusUnauthorized, anon.StatusCode())
		}))
	}))
}

func TestAsset_OfficePreviewSupportsRangeProbe(t *testing.T) {
	conv := &countingConverter{available: true}

	integration.Test(t, noOCR(), e2e.Setup(), withConverter(conv), fx.Invoke(func(
		root context.Context,
		lc fx.Lifecycle,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			ctx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			session := sh.WithSession(ctx)

			a := uploadNamedAsset(t, root, cl, session, "application/octet-stream", "Befund.docx", testDOCX(t, "Befund"))

			probe, err := cl.AssetGetWithResponse(root, a.Filename, formatPDF, session, func(ctx context.Context, req *http.Request) error {
				req.Header.Set("Range", "bytes=0-0")
				return nil
			})
			r.NoError(err)
			r.Equal(http.StatusPartialContent, probe.StatusCode())
			r.Equal([]byte("%"), probe.Body)
			r.Equal(".docx", conv.lastExt.Load())
		}))
	}))
}

func TestAsset_OfficePreviewNotFoundWhenNotConvertible(t *testing.T) {
	conv := &countingConverter{available: true}

	integration.Test(t, noOCR(), e2e.Setup(), withConverter(conv), fx.Invoke(func(
		root context.Context,
		lc fx.Lifecycle,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			ctx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			session := sh.WithSession(ctx)

			a := uploadNamedAsset(t, root, cl, session, "image/png", "bild.png", onePixelPNG)

			get, err := cl.AssetGetWithResponse(root, a.Filename, formatPDF, session)
			r.NoError(err)
			r.Equal(http.StatusNotFound, get.StatusCode())
			r.Equal(int32(0), conv.calls.Load())
		}))
	}))
}

func TestAsset_OfficePreviewNotFoundWithoutConverter(t *testing.T) {
	conv := &countingConverter{available: false}

	integration.Test(t, noOCR(), e2e.Setup(), withConverter(conv), fx.Invoke(func(
		root context.Context,
		lc fx.Lifecycle,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			ctx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			session := sh.WithSession(ctx)

			a := uploadNamedAsset(t, root, cl, session, "application/octet-stream", "Befund.docx", testDOCX(t, "Befund"))

			get, err := cl.AssetGetWithResponse(root, a.Filename, formatPDF, session)
			r.NoError(err)
			r.Equal(http.StatusNotFound, get.StatusCode())
			r.Equal(int32(0), conv.calls.Load())

			original, err := cl.AssetGetWithResponse(root, a.Filename, nil, session)
			r.NoError(err)
			r.Equal(http.StatusOK, original.StatusCode())
		}))
	}))
}
