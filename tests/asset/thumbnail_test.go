package asset_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
)

func testPhoto(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), uint8(x + y), 255})
		}
	}
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}))
	return buf.Bytes()
}

func TestAsset_WidthServesDownscaledImage(t *testing.T) {
	integration.Test(t, noOCR(), e2e.Setup(), fx.Invoke(func(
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

			photo := testPhoto(t, 1600, 1200)
			a := uploadNamedAsset(t, root, cl, session, "image/jpeg", "flohmarkt.jpg", photo)

			small, err := cl.AssetGetWithResponse(root, a.Filename, &openapi.AssetGetParams{Width: ptr("400")}, session)
			r.NoError(err)
			r.Equal(http.StatusOK, small.StatusCode())
			r.Equal("image/jpeg", small.HTTPResponse.Header.Get("Content-Type"))

			cfg, err := jpeg.DecodeConfig(bytes.NewReader(small.Body))
			r.NoError(err)
			r.Equal(640, cfg.Width, "requested widths round up to the next fixed size")
			r.Equal(480, cfg.Height)
			r.Less(len(small.Body), len(photo))

			again, err := cl.AssetGetWithResponse(root, a.Filename, &openapi.AssetGetParams{Width: ptr("640")}, session)
			r.NoError(err)
			r.Equal(small.Body, again.Body)

			original, err := cl.AssetGetWithResponse(root, a.Filename, nil, session)
			r.NoError(err)
			r.Equal(photo, original.Body)

			bogus, err := cl.AssetGetWithResponse(root, a.Filename, &openapi.AssetGetParams{Width: ptr("0")}, session)
			r.NoError(err)
			r.Equal(http.StatusOK, bogus.StatusCode())
			r.Equal(photo, bogus.Body)

			pdf := uploadNamedAsset(t, root, cl, session, "application/pdf", "skript.pdf", fakePreviewPDF)
			doc, err := cl.AssetGetWithResponse(root, pdf.Filename, &openapi.AssetGetParams{Width: ptr("320")}, session)
			r.NoError(err)
			r.Equal(http.StatusOK, doc.StatusCode())
			r.Equal(fakePreviewPDF, doc.Body, "non-images ignore width")
		}))
	}))
}
