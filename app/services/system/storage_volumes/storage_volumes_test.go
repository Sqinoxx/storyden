package storage_volumes

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/infrastructure/object"
)

func TestStatusReportsVolumesAndHost(t *testing.T) {
	primary, extern, missing := t.TempDir(), t.TempDir(), t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(extern, object.VolumeMarker), nil, 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(primary, HostStatusFile),
		[]byte("installiert=1\nzeit=2026-12-15T14:00:00+01:00\nergebnis=eingehaengt\n"), 0o644))

	s := New(config.Config{
		AssetStorageLocalPath:  primary,
		AssetStorageExtraPaths: []string{extern, missing, ""},
	})
	st := s.Get()

	require.Len(t, st.Volumes, 3)
	require.True(t, st.Volumes[0].Primary)
	require.True(t, st.Volumes[0].Online)
	require.NotZero(t, st.Volumes[0].Total)
	require.True(t, st.Volumes[1].Online)
	require.False(t, st.Volumes[2].Online)
	require.Zero(t, st.Volumes[2].Total)

	require.False(t, st.Automount)
	require.True(t, st.Host.Installed)
	require.Equal(t, "eingehaengt", st.Host.Result)
	require.NotNil(t, st.Host.LastRun)
	require.True(t, st.Host.LastRun.Equal(time.Date(2026, 12, 15, 13, 0, 0, 0, time.UTC)))
}

func TestSetAutomountWritesFlagForHost(t *testing.T) {
	primary := t.TempDir()
	s := New(config.Config{AssetStorageLocalPath: primary})

	require.False(t, s.Get().Host.Installed)

	require.NoError(t, s.SetAutomount(true))
	b, err := os.ReadFile(filepath.Join(primary, AutomountFile))
	require.NoError(t, err)
	require.Equal(t, "on\n", string(b))
	require.True(t, s.Get().Automount)

	require.NoError(t, s.SetAutomount(false))
	require.False(t, s.Get().Automount)
}
