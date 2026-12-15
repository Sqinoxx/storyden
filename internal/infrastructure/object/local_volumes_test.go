package object

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Southclaws/fault/ftag"
	"github.com/stretchr/testify/require"

	"github.com/Southclaws/storyden/internal/config"
)

type fakeFree map[string]uint64

func (f fakeFree) get(root string) (uint64, error) { return f[root], nil }

func markVolume(t *testing.T, root string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(root, VolumeMarker), nil, 0o644))
}

func readAll(t *testing.T, s Storer, path string) string {
	t.Helper()
	r, _, err := s.Read(context.Background(), path)
	require.NoError(t, err)
	b, err := io.ReadAll(r)
	require.NoError(t, err)
	if c, ok := r.(io.Closer); ok {
		c.Close()
	}
	return string(b)
}

func TestLocalVolumesNewFilesPreferExtraVolume(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	primary, extra := t.TempDir(), t.TempDir()
	markVolume(t, extra)

	s := newLocalStorer(primary, []string{extra}, 10, fakeFree{primary: 100, extra: 100}.get)

	require.NoError(t, s.Write(ctx, "assets/a", strings.NewReader("a"), 1))
	require.FileExists(t, filepath.Join(extra, "assets", "a"))
	require.NoFileExists(t, filepath.Join(primary, "assets", "a"))
	require.Equal(t, "a", readAll(t, s, "assets/a"))
}

func TestLocalVolumesUnmarkedExtraIsIgnored(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	primary, extra := t.TempDir(), t.TempDir()

	s := newLocalStorer(primary, []string{extra}, 10, fakeFree{primary: 100, extra: 100}.get)

	require.NoError(t, s.Write(ctx, "assets/a", strings.NewReader("a"), 1))
	require.FileExists(t, filepath.Join(primary, "assets", "a"))
	require.NoFileExists(t, filepath.Join(extra, "assets", "a"))
}

func TestLocalVolumesFullExtraFallsBackToPrimary(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	primary, extra := t.TempDir(), t.TempDir()
	markVolume(t, extra)

	s := newLocalStorer(primary, []string{extra}, 10, fakeFree{primary: 100, extra: 5}.get)

	require.NoError(t, s.Write(ctx, "assets/a", strings.NewReader("a"), 1))
	require.FileExists(t, filepath.Join(primary, "assets", "a"))
}

func TestLocalVolumesAllBelowReserveUsesMostFree(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	primary, extra1, extra2 := t.TempDir(), t.TempDir(), t.TempDir()
	markVolume(t, extra1)
	markVolume(t, extra2)

	s := newLocalStorer(primary, []string{extra1, extra2}, 10, fakeFree{primary: 3, extra1: 2, extra2: 7}.get)

	require.NoError(t, s.Write(ctx, "assets/a", strings.NewReader("a"), 1))
	require.FileExists(t, filepath.Join(extra2, "assets", "a"))
}

func TestLocalVolumesOverwriteStaysInPlace(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	primary, extra := t.TempDir(), t.TempDir()

	s := newLocalStorer(primary, []string{extra}, 10, fakeFree{primary: 100, extra: 100}.get)
	require.NoError(t, s.Write(ctx, "assets/a", strings.NewReader("old"), 3))

	markVolume(t, extra)
	require.NoError(t, s.Write(ctx, "assets/a", strings.NewReader("new"), 3))

	require.NoFileExists(t, filepath.Join(extra, "assets", "a"))
	require.Equal(t, "new", readAll(t, s, "assets/a"))
}

func TestLocalVolumesReadsListsAndDeletesAcrossVolumes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	primary, extra := t.TempDir(), t.TempDir()

	s := newLocalStorer(primary, []string{extra}, 10, fakeFree{primary: 100, extra: 100}.get)
	require.NoError(t, s.Write(ctx, "assets/old", strings.NewReader("old"), 3))
	markVolume(t, extra)
	require.NoError(t, s.Write(ctx, "assets/new", strings.NewReader("new"), 3))

	require.Equal(t, "old", readAll(t, s, "assets/old"))
	require.Equal(t, "new", readAll(t, s, "assets/new"))

	names, err := s.List(ctx, "assets")
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"old", "new"}, names)

	root, err := s.List(ctx, ".")
	require.NoError(t, err)
	require.NotContains(t, root, VolumeMarker)

	require.NoError(t, s.Delete(ctx, "assets/new"))
	exists, err := s.Exists(ctx, "assets/new")
	require.NoError(t, err)
	require.False(t, exists)

	err = s.Delete(ctx, "assets/new")
	require.True(t, ftag.Get(err) == ftag.NotFound)
}

func TestLocalVolumesUnpluggedExtraHidesItsFiles(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	primary, extra := t.TempDir(), t.TempDir()
	markVolume(t, extra)

	s := newLocalStorer(primary, []string{extra}, 10, fakeFree{primary: 100, extra: 100}.get)
	require.NoError(t, s.Write(ctx, "assets/a", strings.NewReader("a"), 1))

	require.NoError(t, os.Remove(filepath.Join(extra, VolumeMarker)))

	exists, err := s.Exists(ctx, "assets/a")
	require.NoError(t, err)
	require.False(t, exists)

	_, _, err = s.Read(ctx, "assets/a")
	require.True(t, ftag.Get(err) == ftag.NotFound)

	require.NoError(t, s.Write(ctx, "assets/b", strings.NewReader("b"), 1))
	require.FileExists(t, filepath.Join(primary, "assets", "b"))
}

func TestLocalVolumeRootsOnlyListsMarkedVolumes(t *testing.T) {
	t.Parallel()
	primary, marked, unmarked := t.TempDir(), t.TempDir(), t.TempDir()
	markVolume(t, marked)

	roots := LocalVolumeRoots(config.Config{
		AssetStorageLocalPath:  primary,
		AssetStorageExtraPaths: []string{unmarked, marked},
	})

	require.Equal(t, []string{primary, marked}, roots)
}

func TestLocalVolumesReserveCountsTheNewFile(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	primary, extra := t.TempDir(), t.TempDir()
	markVolume(t, extra)

	s := newLocalStorer(primary, []string{extra}, 10, fakeFree{primary: 100, extra: 15}.get)

	require.NoError(t, s.Write(ctx, "assets/small", strings.NewReader("a"), 1))
	require.FileExists(t, filepath.Join(extra, "assets", "small"))

	require.NoError(t, s.Write(ctx, "assets/big", strings.NewReader("0123456789"), 10))
	require.FileExists(t, filepath.Join(primary, "assets", "big"))
}

func TestLocalVolumesBrokenExtraDoesNotBlockPrimary(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	primary, extra := t.TempDir(), t.TempDir()
	markVolume(t, extra)
	require.NoError(t, os.WriteFile(filepath.Join(extra, "assets"), nil, 0o644))

	s := newLocalStorer(primary, []string{extra}, 10, fakeFree{primary: 100, extra: 0}.get)

	require.NoError(t, s.Write(ctx, "assets/a", strings.NewReader("a"), 1))
	require.FileExists(t, filepath.Join(primary, "assets", "a"))
	require.Equal(t, "a", readAll(t, s, "assets/a"))

	exists, err := s.Exists(ctx, "assets/a")
	require.NoError(t, err)
	require.True(t, exists)
}
