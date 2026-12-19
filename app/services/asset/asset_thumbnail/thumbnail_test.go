package asset_thumbnail

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"log/slog"
	"sync"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/infrastructure/object"
	"github.com/Southclaws/storyden/internal/mime"
)

func testImage(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.NRGBA{uint8(x), uint8(y), uint8(x ^ y), 255})
		}
	}
	return img
}

func encodeJPEG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}))
	return buf.Bytes()
}

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func decodeSize(t *testing.T, b []byte) (int, int, string) {
	t.Helper()
	cfg, format, err := image.DecodeConfig(bytes.NewReader(b))
	require.NoError(t, err)
	return cfg.Width, cfg.Height, format
}

func newTestAsset(t *testing.T, objects object.Storer, mimeType string, data []byte) *asset.Asset {
	t.Helper()
	id := xid.New()
	a := &asset.Asset{
		ID:   id,
		Name: asset.NewFilepathFilename(id.String() + "-foto"),
		MIME: mime.New(mimeType),
		Size: len(data),
	}
	require.NoError(t, objects.Write(context.Background(), asset.BuildAssetPath(a.Name), bytes.NewReader(data), int64(len(data))))
	return a
}

func newStorer(t *testing.T) object.Storer {
	return object.NewLocalStorer(config.Config{AssetStorageLocalPath: t.TempDir()})
}

func TestBucket(t *testing.T) {
	assert.Equal(t, 320, Bucket(1))
	assert.Equal(t, 320, Bucket(320))
	assert.Equal(t, 640, Bucket(321))
	assert.Equal(t, 1280, Bucket(1000))
	assert.Equal(t, 1280, Bucket(4096))
}

func TestResizeShrinksWideImageToJPEG(t *testing.T) {
	src := encodePNG(t, testImage(2000, 1000))

	out, err := Resize(src, 640)
	require.NoError(t, err)

	w, h, format := decodeSize(t, out)
	assert.Equal(t, 640, w)
	assert.Equal(t, 320, h)
	assert.Equal(t, "jpeg", format)
	assert.Less(t, len(out), len(src))
}

func TestResizeKeepsSmallImage(t *testing.T) {
	src := encodeJPEG(t, testImage(300, 200))

	out, err := Resize(src, 640)
	require.NoError(t, err)
	assert.Equal(t, src, out)
}

func TestResizeRejectsGarbage(t *testing.T) {
	_, err := Resize([]byte("not an image"), 640)
	assert.Error(t, err)
}

func TestOpenStoresAndReusesThumbnail(t *testing.T) {
	ctx := context.Background()
	objects := newStorer(t)
	th := New(slog.Default(), objects)
	a := newTestAsset(t, objects, "image/jpeg", encodeJPEG(t, testImage(1600, 1200)))

	r, size, mimeType, err := th.Open(ctx, a, 400)
	require.NoError(t, err)
	assert.Equal(t, "image/jpeg", mimeType)

	var buf bytes.Buffer
	_, err = buf.ReadFrom(r)
	require.NoError(t, err)
	assert.Equal(t, int64(buf.Len()), size)

	w, h, _ := decodeSize(t, buf.Bytes())
	assert.Equal(t, 640, w)
	assert.Equal(t, 480, h)

	exists, err := objects.Exists(ctx, ThumbnailPath(a, 640))
	require.NoError(t, err)
	assert.True(t, exists)

	require.NoError(t, objects.Delete(ctx, asset.BuildAssetPath(a.Name)))

	_, size2, _, err := th.Open(ctx, a, 600)
	require.NoError(t, err)
	assert.Equal(t, size, size2)
}

func TestOpenConcurrentRequestsShareWork(t *testing.T) {
	ctx := context.Background()
	objects := newStorer(t)
	th := New(slog.Default(), objects)
	a := newTestAsset(t, objects, "image/png", encodePNG(t, testImage(1500, 900)))

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, mimeType, err := th.Open(ctx, a, 320)
			assert.NoError(t, err)
			assert.Equal(t, "image/jpeg", mimeType)
		}()
	}
	wg.Wait()
}

func TestOpenRefusesNonImages(t *testing.T) {
	ctx := context.Background()
	objects := newStorer(t)
	th := New(slog.Default(), objects)

	gif := newTestAsset(t, objects, "image/gif", []byte("GIF89a"))
	_, _, _, err := th.Open(ctx, gif, 320)
	assert.ErrorIs(t, err, ErrNotResizable)

	pdf := newTestAsset(t, objects, "application/pdf", []byte("%PDF-1.4"))
	_, _, _, err = th.Open(ctx, pdf, 320)
	assert.ErrorIs(t, err, ErrNotResizable)
}

func TestOpenFallsBackOnBrokenImage(t *testing.T) {
	ctx := context.Background()
	objects := newStorer(t)
	th := New(slog.Default(), objects)
	a := newTestAsset(t, objects, "image/jpeg", []byte("not really a jpeg"))

	_, _, _, err := th.Open(ctx, a, 320)
	assert.ErrorIs(t, err, ErrNotResizable)
}
