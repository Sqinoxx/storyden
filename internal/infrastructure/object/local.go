package object

import (
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"
	"github.com/shirou/gopsutil/v4/disk"

	"github.com/Southclaws/storyden/internal/config"
)

const VolumeMarker = ".storyden-volume"

type volume struct {
	root    string
	fs      fs.FS
	primary bool
}

func (v volume) online() bool {
	if v.primary {
		return true
	}
	_, err := os.Stat(filepath.Join(v.root, VolumeMarker))
	return err == nil
}

type localStorer struct {
	volumes []volume
	minFree uint64
	free    func(root string) (uint64, error)
}

func NewLocalStorer(cfg config.Config) Storer {
	path := primaryPath(cfg)

	if err := os.MkdirAll(path, 0o755); err != nil {
		panic(err)
	}
	if err := os.MkdirAll(filepath.Join(path, "assets"), 0o755); err != nil {
		panic(err)
	}

	return newLocalStorer(path, cfg.AssetStorageExtraPaths, uint64(max(cfg.AssetStorageMinFreeGB, 0))<<30, freeBytes)
}

func newLocalStorer(primary string, extras []string, minFree uint64, free func(string) (uint64, error)) *localStorer {
	vols := []volume{{root: primary, fs: os.DirFS(primary), primary: true}}
	for _, p := range extras {
		if p == "" || p == primary {
			continue
		}
		vols = append(vols, volume{root: p, fs: os.DirFS(p)})
	}
	return &localStorer{volumes: vols, minFree: minFree, free: free}
}

func primaryPath(cfg config.Config) string {
	if cfg.AssetStorageLocalPath != "" {
		return cfg.AssetStorageLocalPath
	}
	return "./data"
}

// LocalVolumeRoots returns the primary storage directory and every extra
// directory that is currently mounted and marked as a storage volume.
func LocalVolumeRoots(cfg config.Config) []string {
	s := newLocalStorer(primaryPath(cfg), cfg.AssetStorageExtraPaths, 0, freeBytes)
	roots := []string{}
	for _, v := range s.online() {
		roots = append(roots, v.root)
	}
	return roots
}

func freeBytes(root string) (uint64, error) {
	u, err := disk.Usage(root)
	if err != nil {
		return 0, err
	}
	return u.Free, nil
}

func (s *localStorer) online() []volume {
	vols := make([]volume, 0, len(s.volumes))
	for _, v := range s.volumes {
		if v.online() {
			vols = append(vols, v)
		}
	}
	return vols
}

func (s *localStorer) locate(path string) (volume, bool, error) {
	name := filepath.ToSlash(path)
	for _, v := range s.online() {
		_, err := fs.Stat(v.fs, name)
		if err == nil {
			return v, true, nil
		}
		if !os.IsNotExist(err) {
			return volume{}, false, err
		}
	}
	return volume{}, false, nil
}

func (s *localStorer) writeTarget(path string) (volume, error) {
	existing, found, err := s.locate(path)
	if err != nil {
		return volume{}, err
	}
	if found {
		return existing, nil
	}

	online := s.online()
	ordered := append(online[1:len(online):len(online)], online[0])

	var best volume
	var bestFree uint64
	haveBest := false
	for _, v := range ordered {
		free, err := s.free(v.root)
		if err != nil {
			continue
		}
		if free >= s.minFree {
			return v, nil
		}
		if !haveBest || free > bestFree {
			best, bestFree, haveBest = v, free, true
		}
	}
	if haveBest {
		return best, nil
	}
	return online[0], nil
}

func (s *localStorer) Exists(ctx context.Context, path string) (bool, error) {
	_, found, err := s.locate(path)
	if err != nil {
		return false, fault.Wrap(err, fctx.With(ctx))
	}
	return found, nil
}

func (s *localStorer) Read(ctx context.Context, path string) (io.Reader, int64, error) {
	v, found, err := s.locate(path)
	if err != nil {
		return nil, 0, fault.Wrap(err, fctx.With(ctx))
	}
	if !found {
		return nil, 0, fault.Wrap(fs.ErrNotExist, fctx.With(ctx), ftag.With(ftag.NotFound))
	}

	f, err := v.fs.Open(filepath.ToSlash(path))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, 0, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound))
		}
		return nil, 0, fault.Wrap(err, fctx.With(ctx))
	}

	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, 0, fault.Wrap(err, fctx.With(ctx))
	}

	return f, info.Size(), nil
}

func (s *localStorer) Write(ctx context.Context, path string, r io.Reader, size int64) error {
	v, err := s.writeTarget(path)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	fullpath := filepath.Join(v.root, path)

	dir := filepath.Dir(fullpath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	f, err := os.OpenFile(fullpath,
		os.O_CREATE|os.O_WRONLY|os.O_TRUNC,
		0o644,
	)
	if err != nil {
		if os.IsNotExist(err) {
			return fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound))
		}
		return fault.Wrap(err, fctx.With(ctx))
	}

	_, err = io.Copy(f, r)
	if err != nil {
		f.Close()
		os.Remove(fullpath)
		return fault.Wrap(err, fctx.With(ctx))
	}

	if err := f.Close(); err != nil {
		os.Remove(fullpath)
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

func (s *localStorer) Delete(ctx context.Context, path string) error {
	deleted := false
	for _, v := range s.online() {
		err := os.Remove(filepath.Join(v.root, path))
		if err == nil {
			deleted = true
			continue
		}
		if !os.IsNotExist(err) {
			return fault.Wrap(err, fctx.With(ctx))
		}
	}

	if !deleted {
		return fault.Wrap(fs.ErrNotExist, fctx.With(ctx), ftag.With(ftag.NotFound))
	}

	return nil
}

func (s *localStorer) List(ctx context.Context, prefix string) ([]string, error) {
	seen := map[string]struct{}{}
	names := []string{}
	for _, v := range s.online() {
		entries, err := fs.ReadDir(v.fs, filepath.ToSlash(prefix))
		if err != nil {
			// NOTE: The Storer interface is an abstraction over both S3-style and
			// local filesystems. In the case of S3, listing a non-existent prefix
			// returns an empty list, whereas in the case of a local filesystem, it
			// returns an error. To maintain a consistent interface, we don't error.
			if os.IsNotExist(err) {
				continue
			}
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		for _, entry := range entries {
			if entry.Name() == VolumeMarker {
				continue
			}
			if _, ok := seen[entry.Name()]; ok {
				continue
			}
			seen[entry.Name()] = struct{}{}
			names = append(names, entry.Name())
		}
	}

	return names, nil
}
