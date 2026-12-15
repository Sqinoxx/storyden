// Package storage_volumes reports on local file storage directories and
// hands the external disk automount switch to the host. The host helper
// (docker/compose/ubuntuserver/externe-platte.sh) reads AutomountFile and
// writes HostStatusFile, both in the primary storage directory, which the
// container and the host share.
package storage_volumes

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/disk"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/infrastructure/object"
)

const (
	AutomountFile  = ".extern-automount"
	HostStatusFile = ".extern-host"
)

type Volume struct {
	Path    string
	Primary bool
	Online  bool
	Total   uint64
	Used    uint64
	Free    uint64
}

type Host struct {
	Installed bool
	LastRun   *time.Time
	Result    string
}

type Status struct {
	Volumes   []Volume
	Automount bool
	Host      Host
}

type Service struct {
	primary string
	extras  []string
}

func Build() fx.Option {
	return fx.Provide(New)
}

func New(cfg config.Config) *Service {
	return &Service{
		primary: object.LocalPrimaryPath(cfg),
		extras:  cfg.AssetStorageExtraPaths,
	}
}

func (s *Service) Get() Status {
	vols := []Volume{volume(s.primary, true)}
	for _, p := range s.extras {
		if p == "" || p == s.primary {
			continue
		}
		vols = append(vols, volume(p, false))
	}

	return Status{
		Volumes:   vols,
		Automount: s.automount(),
		Host:      s.host(),
	}
}

func (s *Service) SetAutomount(on bool) error {
	value := "off\n"
	if on {
		value = "on\n"
	}
	return os.WriteFile(filepath.Join(s.primary, AutomountFile), []byte(value), 0o644)
}

func volume(path string, primary bool) Volume {
	v := Volume{Path: path, Primary: primary, Online: primary}
	if !primary {
		_, err := os.Stat(filepath.Join(path, object.VolumeMarker))
		v.Online = err == nil
	}
	if !v.Online {
		return v
	}
	if u, err := disk.Usage(path); err == nil {
		v.Total, v.Used, v.Free = u.Total, u.Used, u.Free
	}
	return v
}

func (s *Service) automount() bool {
	b, err := os.ReadFile(filepath.Join(s.primary, AutomountFile))
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(b)) == "on"
}

func (s *Service) host() Host {
	f, err := os.Open(filepath.Join(s.primary, HostStatusFile))
	if err != nil {
		return Host{}
	}
	defer f.Close()

	h := Host{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		key, value, ok := strings.Cut(sc.Text(), "=")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		switch strings.TrimSpace(key) {
		case "installiert":
			h.Installed = value == "1"
		case "zeit":
			if t, err := time.Parse(time.RFC3339, value); err == nil {
				h.LastRun = &t
			}
		case "ergebnis":
			h.Result = value
		}
	}
	return h
}
