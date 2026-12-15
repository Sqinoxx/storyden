package server_metrics

import (
	"bufio"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

const (
	servicesCacheFor   = 1500 * time.Millisecond
	servicesStaleAfter = time.Minute
	servicesFirstGap   = 500 * time.Millisecond
	cgroupSearchDepth  = 4
	selfServiceName    = "storyden"
)

type ServiceUsage struct {
	Name       string
	CPUPercent float64
	MemBytes   uint64
	MemLimit   *uint64
	Parts      []ServicePart
}

type ServicePart struct {
	Name       string
	CPUPercent float64
	MemBytes   uint64
}

type ServicesSnapshot struct {
	Available  bool
	Time       time.Time
	CPUPercent float64
	MemUsed    uint64
	MemTotal   uint64
	Services   []ServiceUsage
	Other      ServicePart
}

type hostReading struct {
	cpu      cpu.TimesStat
	memUsed  uint64
	memTotal uint64
	selfCPU  float64
	selfRSS  uint64
}

type containerReading struct {
	usageUsec uint64
	memBytes  uint64
	memLimit  *uint64
}

type servicesReading struct {
	at         time.Time
	host       hostReading
	containers map[string]containerReading
	names      map[string]string
}

type breakdown struct {
	root      string
	namesFile string
	cores     func() int
	readHost  func() (hostReading, bool)
	now       func() time.Time
	sleep     func(context.Context, time.Duration) bool

	mu     sync.Mutex
	paths  map[string]string
	prev   *servicesReading
	cached *ServicesSnapshot
}

func cgroupRoot() string {
	if root := os.Getenv("HOST_CGROUP"); root != "" {
		return root
	}
	return "/host/cgroup"
}

func containerNamesFile() string {
	if f := os.Getenv("CONTAINER_NAMES_FILE"); f != "" {
		return f
	}
	return "/host/laufzeit/container-namen.txt"
}

func newBreakdown(s *Service) *breakdown {
	return &breakdown{
		root:      cgroupRoot(),
		namesFile: containerNamesFile(),
		cores: func() int {
			s.mu.RLock()
			defer s.mu.RUnlock()
			return s.static.Cores
		},
		readHost: s.readHost,
		now:      time.Now,
		sleep:    sleepCtx,
		paths:    map[string]string{},
	}
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func (s *Service) Services(ctx context.Context) ServicesSnapshot {
	return s.breakdown.get(ctx)
}

func (s *Service) readHost() (hostReading, bool) {
	var h hostReading

	times, err := cpu.Times(false)
	if err != nil || len(times) == 0 {
		return h, false
	}
	h.cpu = times[0]

	if vm, err := mem.VirtualMemory(); err == nil {
		h.memTotal = vm.Total
		h.memUsed = vm.Total - vm.Available
	}

	if s.proc != nil {
		if t, err := s.proc.Times(); err == nil {
			h.selfCPU = t.User + t.System
		}
		if m, err := s.proc.MemoryInfo(); err == nil {
			h.selfRSS = m.RSS
		}
	}

	return h, true
}

func (b *breakdown) get(ctx context.Context) ServicesSnapshot {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.cached != nil && b.now().Sub(b.cached.Time) < servicesCacheFor {
		return *b.cached
	}

	cur, ok := b.read()
	if !ok {
		b.prev = nil
		return ServicesSnapshot{Available: false, Time: b.now()}
	}

	if b.prev == nil || cur.at.Sub(b.prev.at) > servicesStaleAfter {
		if !b.sleep(ctx, servicesFirstGap) {
			return ServicesSnapshot{Available: false, Time: b.now()}
		}
		first := cur
		b.prev = &first
		if cur, ok = b.read(); !ok {
			b.prev = nil
			return ServicesSnapshot{Available: false, Time: b.now()}
		}
	}

	snap := compute(*b.prev, cur, max(1, b.cores()))
	b.prev = &cur
	b.cached = &snap

	return snap
}

func (b *breakdown) read() (servicesReading, bool) {
	names, err := readContainerNames(b.namesFile)
	if err != nil || len(names) == 0 {
		return servicesReading{}, false
	}

	host, ok := b.readHost()
	if !ok {
		return servicesReading{}, false
	}

	r := servicesReading{
		at:         b.now(),
		host:       host,
		containers: make(map[string]containerReading, len(names)),
		names:      names,
	}

	for id := range names {
		path, ok := b.pathFor(id)
		if !ok {
			continue
		}
		if c, ok := readContainer(path); ok {
			r.containers[id] = c
		} else {
			delete(b.paths, id)
		}
	}

	if len(r.containers) == 0 {
		return servicesReading{}, false
	}

	return r, true
}

func (b *breakdown) pathFor(id string) (string, bool) {
	if p, ok := b.paths[id]; ok {
		return p, true
	}

	for _, candidate := range []string{
		filepath.Join(b.root, "system.slice", "docker-"+id+".scope"),
		filepath.Join(b.root, "docker", id),
	} {
		if isDir(candidate) {
			b.paths[id] = candidate
			return candidate, true
		}
	}

	found := ""
	base := strings.Count(filepath.Clean(b.root), string(filepath.Separator))
	_ = filepath.WalkDir(b.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if strings.Count(path, string(filepath.Separator))-base > cgroupSearchDepth {
			return fs.SkipDir
		}
		if strings.Contains(d.Name(), id) {
			found = path
			return fs.SkipAll
		}
		return nil
	})
	if found == "" {
		return "", false
	}

	b.paths[id] = found
	return found, true
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func readContainerNames(file string) (map[string]string, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	names := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 || len(fields[0]) < 12 {
			continue
		}
		names[fields[0]] = fields[1]
	}

	return names, sc.Err()
}

func readContainer(dir string) (containerReading, bool) {
	var c containerReading

	usage, ok := readKeyed(filepath.Join(dir, "cpu.stat"), "usage_usec")
	if !ok {
		return c, false
	}
	c.usageUsec = usage

	current, ok := readUint(filepath.Join(dir, "memory.current"))
	if !ok {
		return c, false
	}
	inactive, _ := readKeyed(filepath.Join(dir, "memory.stat"), "inactive_file")
	if inactive < current {
		c.memBytes = current - inactive
	}

	if limit, ok := readUint(filepath.Join(dir, "memory.max")); ok {
		c.memLimit = &limit
	}

	return c, true
}

func readUint(path string) (uint64, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	v, err := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
	return v, err == nil
}

func readKeyed(path, key string) (uint64, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	for _, line := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(line, " ")
		if ok && k == key {
			n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
			return n, err == nil
		}
	}
	return 0, false
}

func compute(prev, cur servicesReading, cores int) ServicesSnapshot {
	elapsed := cur.at.Sub(prev.at).Seconds()
	capacityUsec := elapsed * 1e6 * float64(cores)

	cpuShare := func(prevUsec, curUsec uint64) float64 {
		if capacityUsec <= 0 || curUsec < prevUsec {
			return 0
		}
		return min(100, float64(curUsec-prevUsec)/capacityUsec*100)
	}

	snap := ServicesSnapshot{
		Available:  true,
		Time:       cur.at,
		CPUPercent: busyPercent(prev.host.cpu, cur.host.cpu),
		MemUsed:    cur.host.memUsed,
		MemTotal:   cur.host.memTotal,
	}

	var sumCPU float64
	var sumMem uint64

	for id, c := range cur.containers {
		p, seen := prev.containers[id]
		usage := ServiceUsage{
			Name:     cur.names[id],
			MemBytes: c.memBytes,
			MemLimit: c.memLimit,
		}
		if seen {
			usage.CPUPercent = cpuShare(p.usageUsec, c.usageUsec)
		}

		if usage.Name == selfServiceName {
			usage.Parts = splitSelf(prev.host, cur.host, usage, elapsed, cores)
		}

		sumCPU += usage.CPUPercent
		sumMem += usage.MemBytes
		snap.Services = append(snap.Services, usage)
	}

	sort.Slice(snap.Services, func(i, j int) bool {
		a, b := snap.Services[i], snap.Services[j]
		if a.MemBytes != b.MemBytes {
			return a.MemBytes > b.MemBytes
		}
		return a.Name < b.Name
	})

	snap.Other = ServicePart{Name: "system"}
	if snap.CPUPercent > sumCPU {
		snap.Other.CPUPercent = snap.CPUPercent - sumCPU
	}
	if snap.MemUsed > sumMem {
		snap.Other.MemBytes = snap.MemUsed - sumMem
	}

	return snap
}

func splitSelf(prev, cur hostReading, total ServiceUsage, elapsed float64, cores int) []ServicePart {
	if cur.selfRSS == 0 || elapsed <= 0 {
		return nil
	}

	api := ServicePart{Name: "api", MemBytes: min(cur.selfRSS, total.MemBytes)}
	if cur.selfCPU >= prev.selfCPU {
		api.CPUPercent = min(total.CPUPercent, (cur.selfCPU-prev.selfCPU)/elapsed/float64(cores)*100)
	}

	web := ServicePart{
		Name:       "web",
		CPUPercent: max(0, total.CPUPercent-api.CPUPercent),
		MemBytes:   total.MemBytes - api.MemBytes,
	}

	return []ServicePart{api, web}
}
