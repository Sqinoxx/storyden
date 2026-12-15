package server_metrics

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	idStoryden = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	idPostgres = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	idOllama   = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
)

type fakeCgroup struct {
	dir string
}

func (f fakeCgroup) set(t *testing.T, usageUsec, current, inactive uint64, limit string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(f.dir, 0o755))
	write := func(name, body string) {
		require.NoError(t, os.WriteFile(filepath.Join(f.dir, name), []byte(body), 0o644))
	}
	write("cpu.stat", fmt.Sprintf("usage_usec %d\nuser_usec 1\nsystem_usec 1\n", usageUsec))
	write("memory.current", fmt.Sprintf("%d\n", current))
	write("memory.stat", fmt.Sprintf("anon 5\nfile 9\ninactive_file %d\nactive_file 3\n", inactive))
	write("memory.max", limit+"\n")
}

func TestServicesBreakdown(t *testing.T) {
	r := require.New(t)
	a := assert.New(t)

	root := t.TempDir()
	namesFile := filepath.Join(t.TempDir(), "container-namen.txt")
	r.NoError(os.WriteFile(namesFile, []byte(strings.Join([]string{
		idStoryden + " storyden",
		idPostgres + " postgres",
		idOllama + " ollama",
		"kurz kaputt",
		"",
	}, "\n")), 0o644))

	storyden := fakeCgroup{filepath.Join(root, "system.slice", "docker-"+idStoryden+".scope")}
	postgres := fakeCgroup{filepath.Join(root, "docker", idPostgres)}
	ollama := fakeCgroup{filepath.Join(root, "custom.slice", "nested", "docker-"+idOllama+".scope")}

	const gb = 1 << 30
	storyden.set(t, 1_000_000, 600<<20, 100<<20, "2147483648")
	postgres.set(t, 5_000_000, 200<<20, 50<<20, "max")
	ollama.set(t, 0, 3*gb, 0, "max")

	clock := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	host := hostReading{
		cpu:      cpu.TimesStat{User: 100, Idle: 900},
		memUsed:  6 * gb,
		memTotal: 8 * gb,
		selfCPU:  10,
		selfRSS:  150 << 20,
	}

	b := &breakdown{
		root:      root,
		namesFile: namesFile,
		cores:     func() int { return 4 },
		readHost:  func() (hostReading, bool) { return host, true },
		now:       func() time.Time { return clock },
		paths:     map[string]string{},
	}

	slept := 0
	b.sleep = func(_ context.Context, d time.Duration) bool {
		slept++
		clock = clock.Add(2 * time.Second)
		storyden.set(t, 1_000_000+2_000_000, 600<<20, 100<<20, "2147483648")
		postgres.set(t, 5_000_000+400_000, 220<<20, 50<<20, "max")
		ollama.set(t, 0, 3*gb, 0, "max")
		host.cpu = cpu.TimesStat{User: 100 + 4, Idle: 900 + 4}
		host.selfCPU = 10 + 0.8
		return true
	}

	snap := b.get(context.Background())
	r.True(snap.Available)
	a.Equal(1, slept)
	a.InDelta(50, snap.CPUPercent, 0.01)
	r.Len(snap.Services, 3)

	byName := map[string]ServiceUsage{}
	for _, s := range snap.Services {
		byName[s.Name] = s
	}

	a.Equal("ollama", snap.Services[0].Name)
	a.Equal(uint64(3*gb), byName["ollama"].MemBytes)
	a.Zero(byName["ollama"].CPUPercent)
	a.Nil(byName["ollama"].MemLimit)

	a.InDelta(25, byName["storyden"].CPUPercent, 0.01)
	a.Equal(uint64(500<<20), byName["storyden"].MemBytes)
	r.NotNil(byName["storyden"].MemLimit)
	a.Equal(uint64(2*gb), *byName["storyden"].MemLimit)

	parts := byName["storyden"].Parts
	r.Len(parts, 2)
	a.Equal("api", parts[0].Name)
	a.InDelta(10, parts[0].CPUPercent, 0.01)
	a.Equal(uint64(150<<20), parts[0].MemBytes)
	a.Equal("web", parts[1].Name)
	a.InDelta(15, parts[1].CPUPercent, 0.01)
	a.Equal(uint64(350<<20), parts[1].MemBytes)

	a.InDelta(5, byName["postgres"].CPUPercent, 0.01)
	a.Equal(uint64(170<<20), byName["postgres"].MemBytes)
	a.Nil(byName["postgres"].Parts)

	a.InDelta(20, snap.Other.CPUPercent, 0.01)
	a.Equal(uint64(6*gb-3*gb-500<<20-170<<20), snap.Other.MemBytes)

	again := b.get(context.Background())
	a.Equal(snap.Time, again.Time)
	a.Equal(1, slept)

	clock = clock.Add(5 * time.Second)
	storyden.set(t, 3_000_000+5_000_000, 600<<20, 100<<20, "2147483648")
	host.cpu = cpu.TimesStat{User: 104 + 10, Idle: 904 + 10}

	next := b.get(context.Background())
	a.Equal(1, slept)
	for _, s := range next.Services {
		if s.Name == "storyden" {
			a.InDelta(25, s.CPUPercent, 0.01)
		}
	}
}

func TestServicesUnavailable(t *testing.T) {
	b := &breakdown{
		root:      t.TempDir(),
		namesFile: filepath.Join(t.TempDir(), "fehlt.txt"),
		cores:     func() int { return 2 },
		readHost:  func() (hostReading, bool) { return hostReading{}, true },
		now:       time.Now,
		sleep:     func(context.Context, time.Duration) bool { return true },
		paths:     map[string]string{},
	}

	assert.False(t, b.get(context.Background()).Available)

	require.NoError(t, os.WriteFile(b.namesFile, []byte(idPostgres+" postgres\n"), 0o644))
	assert.False(t, b.get(context.Background()).Available)
}
