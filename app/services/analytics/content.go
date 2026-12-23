package analytics

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	"github.com/Southclaws/storyden/app/resources/analytics"
)

const (
	listLimit       = 100
	happeningLimit  = 40
	happeningWindow = 7 * 24 * time.Hour

	driveNameTTL     = 24 * time.Hour
	driveNameTimeout = 4 * time.Second
	driveNameLookups = 25

	// growthDays is how far back the storage forecast looks.
	growthDays = 90
)

type LiveReport struct {
	Live
	Happenings []analytics.Happening
	Today      []analytics.Attendance
}

func (s *Service) Live(ctx context.Context, now time.Time, everything bool) (*LiveReport, error) {
	out := &LiveReport{Live: s.collector.Live()}

	keys := map[string][]string{}
	for _, p := range out.Pages {
		if p.TargetKind != "" {
			keys[p.TargetKind] = append(keys[p.TargetKind], p.TargetKey)
		}
	}
	for dimension, k := range keys {
		labels, err := s.repo.Labels(ctx, dimension, k, everything)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		for i := range out.Pages {
			if out.Pages[i].TargetKind == dimension {
				label := labels[out.Pages[i].TargetKey]
				out.Pages[i].Label, out.Pages[i].Path = label.Name, label.Path
			}
		}
	}

	var err error
	out.Happenings, err = s.repo.Happenings(ctx, now.Add(-happeningWindow), happeningLimit, everything)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if everything {
		out.Today, err = s.repo.AttendanceOn(ctx, analytics.Day(now))
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	return out, nil
}

type SearchTerm struct {
	Term    string
	Count   int64
	Empty   int64
	Results float64
	LastDay string
}

type MissingPage struct {
	Path    string
	Count   int64
	LastDay string
}

type SearchReport struct {
	From         string
	To           string
	Since        string
	Total        int64
	Terms        []SearchTerm
	Unanswered   []SearchTerm
	MissingPages []MissingPage
}

// Searches tells what people looked for. It reads the raw events, so it only
// reaches back as far as those are kept.
func (s *Service) Searches(ctx context.Context, q ReportQuery, now time.Time) (*SearchReport, error) {
	p, err := s.contentPeriod(ctx, q, now)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	from, to := p.days[0], p.days[len(p.days)-1]

	all, err := s.repo.EventLabels(ctx, analytics.KindSearch, from, to, false)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	empty, err := s.repo.EventLabels(ctx, analytics.KindSearch, from, to, true)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	missing, err := s.repo.EventLabels(ctx, analytics.KindNotFound, from, to, false)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	since, err := s.repo.FirstEventDay(ctx, analytics.KindSearch)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := &SearchReport{From: from, To: to, Since: since, MissingPages: []MissingPage{}}
	out.Terms, out.Unanswered, out.Total = searchTerms(all, empty)
	for _, m := range missing {
		out.MissingPages = append(out.MissingPages, MissingPage{Path: m.Label, Count: m.Count, LastDay: m.LastDay})
	}
	sort.Slice(out.MissingPages, func(i, j int) bool {
		a, b := out.MissingPages[i], out.MissingPages[j]
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		return a.Path < b.Path
	})
	out.MissingPages = out.MissingPages[:min(len(out.MissingPages), listLimit)]

	return out, nil
}

func searchTerms(all, empty []analytics.LabelCount) (terms, unanswered []SearchTerm, total int64) {
	misses := make(map[string]int64, len(empty))
	for _, e := range empty {
		misses[e.Label] = e.Count
	}

	terms, unanswered = []SearchTerm{}, []SearchTerm{}
	for _, a := range all {
		total += a.Count
		t := SearchTerm{
			Term:    a.Label,
			Count:   a.Count,
			Empty:   misses[a.Label],
			Results: float64(a.Sum) / float64(a.Count),
			LastDay: a.LastDay,
		}
		terms = append(terms, t)
		if t.Empty > 0 {
			unanswered = append(unanswered, t)
		}
	}

	by := func(list []SearchTerm, value func(SearchTerm) int64) {
		sort.Slice(list, func(i, j int) bool {
			if a, b := value(list[i]), value(list[j]); a != b {
				return a > b
			}
			return list[i].Term < list[j].Term
		})
	}
	by(terms, func(t SearchTerm) int64 { return t.Count })
	by(unanswered, func(t SearchTerm) int64 { return t.Empty })

	return terms[:min(len(terms), listLimit)], unanswered[:min(len(unanswered), listLimit)], total
}

func (s *Service) contentPeriod(ctx context.Context, q ReportQuery, now time.Time) (period, error) {
	first, err := s.firstDays(ctx)
	if err != nil {
		return period{}, fault.Wrap(err, fctx.With(ctx))
	}
	return q.period(now, first[originHistory])
}

type PageRow struct {
	Key           string
	Label         string
	Path          string
	Views         int64
	Readers       int64
	Exits         int64
	Seconds       float64
	PreviousViews *int64
}

type PageReport struct {
	From  string
	To    string
	Since string
	Kind  string
	Total int64
	Pages []PageRow
}

var pageKinds = map[string]bool{
	"route": true, "thread": true, "node": true, "category": true, "tag": true, "listing": true,
}

// Pages puts everything known about how a kind of page is used side by side.
func (s *Service) Pages(ctx context.Context, kind string, q ReportQuery, now time.Time) (*PageReport, error) {
	if !pageKinds[kind] {
		return nil, fault.Wrap(invalid("unknown page kind", "This kind of page does not exist."), fctx.With(ctx))
	}

	first, err := s.firstDays(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	p, err := q.period(now, first[originHistory])
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	since := first[originUsage]
	from, to := p.days[0], p.days[len(p.days)-1]

	values := map[string]map[string]analytics.CounterValue{}
	for _, metric := range []string{analytics.KindPageView, analytics.KindPageTime, "page_reader", analytics.KindPageExit} {
		if values[metric], err = s.repo.SumByKey(ctx, metric, kind, from, to); err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	var previous map[string]analytics.CounterValue
	compared := isComparable(p.previous, since)
	if compared {
		previous, err = s.repo.SumByKey(ctx, analytics.KindPageView, kind, p.previous[0], p.previous[len(p.previous)-1])
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	keys := make([]string, 0, len(values[analytics.KindPageView]))
	for k := range values[analytics.KindPageView] {
		keys = append(keys, k)
	}
	labels := map[string]analytics.Label{}
	for start := 0; start < len(keys); start += labelBatch {
		part, err := s.repo.Labels(ctx, kind, keys[start:min(start+labelBatch, len(keys))], q.Everything)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		for k, l := range part {
			labels[k] = l
		}
	}

	out := &PageReport{From: from, To: to, Since: since, Kind: kind}
	out.Pages, out.Total = pageRows(values, previous, compared, labels)
	return out, nil
}

const labelBatch = 400

// pageRows joins the counters per page. Pages counted by ID and by slug end up
// in the same row.
func pageRows(values map[string]map[string]analytics.CounterValue, previous map[string]analytics.CounterValue, compared bool, labels map[string]analytics.Label) ([]PageRow, int64) {
	type sums struct {
		PageRow
		timed, ms, before int64
	}
	rows := map[string]*sums{}
	total := int64(0)

	for key, v := range values[analytics.KindPageView] {
		id := key
		label, known := labels[key]
		if known {
			id = label.ID
		}
		row := rows[id]
		if row == nil {
			row = &sums{PageRow: PageRow{Key: id, Label: label.Name, Path: label.Path}}
			rows[id] = row
		}
		total += v.Count
		row.Views += v.Count
		row.Readers += values["page_reader"][key].Count
		row.Exits += values[analytics.KindPageExit][key].Count
		row.timed += values[analytics.KindPageTime][key].Count
		row.ms += values[analytics.KindPageTime][key].Sum
		row.before += previous[key].Count
	}

	out := make([]PageRow, 0, len(rows))
	for _, row := range rows {
		if row.timed > 0 {
			row.Seconds = float64(row.ms) / float64(row.timed) / 1000
		}
		if compared {
			row.PreviousViews = &row.before
		}
		out = append(out, row.PageRow)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Views != out[j].Views {
			return out[i].Views > out[j].Views
		}
		return out[i].Key < out[j].Key
	})
	return out[:min(len(out), listLimit)], total
}

type FileRow struct {
	Kind      string
	Key       string
	Name      string
	Type      string
	Size      int64
	CreatedAt *time.Time
	Previews  int64
	Downloads int64
}

type FileType struct {
	Type  string
	Count int64
	Bytes int64
}

type StoragePoint struct {
	Day   string
	Bytes int64
}

type Storage struct {
	Files       int64
	Bytes       int64
	DiskUsed    int64
	DiskTotal   int64
	BytesPerDay float64
	FullInDays  *int
	Points      []StoragePoint
}

type UnreadPage struct {
	Key       string
	Name      string
	Path      string
	UpdatedAt time.Time
}

type FileReport struct {
	From            string
	To              string
	Since           string
	Opened          []FileRow
	Unopened        []FileRow
	UnopenedCount   int64
	UnopenedBytes   int64
	Documents       int64
	Types           []FileType
	Storage         Storage
	UnreadPages     []UnreadPage
	UnreadPageCount int64
	PublishedPages  int64
}

func (s *Service) Files(ctx context.Context, q ReportQuery, now time.Time) (*FileReport, error) {
	first, err := s.firstDays(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	p, err := q.period(now, first[originHistory])
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	files, err := s.repo.Files(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := &FileReport{From: p.days[0], To: p.days[len(p.days)-1], Since: first[originUsage]}
	if out.Opened, err = s.openedFiles(ctx, files, out.From, out.To, q.Everything); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	opened, err := s.repo.KeysOf(ctx, []string{analytics.KindFilePreview, analytics.KindFileDownload}, "asset")
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	out.fillUnopened(files, opened, q.Everything)
	out.Types = fileTypes(files)

	server, err := s.repo.LastServerHour(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	out.Storage = storageOf(files, p.days, server, now)

	pages, err := s.repo.PublishedPages(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	read, err := s.repo.KeysOf(ctx, []string{analytics.KindPageView}, "node")
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	out.fillUnread(pages, read)

	return out, nil
}

func (s *Service) openedFiles(ctx context.Context, files []analytics.File, from, to string, everything bool) ([]FileRow, error) {
	byID := make(map[string]analytics.File, len(files))
	for _, f := range files {
		byID[f.ID.String()] = f
	}

	rows := map[[2]string]*FileRow{}
	for _, kind := range []string{"asset", "drive_file"} {
		for _, metric := range []string{analytics.KindFilePreview, analytics.KindFileDownload} {
			values, err := s.repo.SumByKey(ctx, metric, kind, from, to)
			if err != nil {
				return nil, fault.Wrap(err, fctx.With(ctx))
			}
			for key, v := range values {
				k := [2]string{kind, key}
				if rows[k] == nil {
					rows[k] = &FileRow{Kind: kind, Key: key}
				}
				if metric == analytics.KindFilePreview {
					rows[k].Previews += v.Count
				} else {
					rows[k].Downloads += v.Count
				}
			}
		}
	}

	out := make([]FileRow, 0, len(rows))
	for _, row := range rows {
		if f, ok := byID[row.Key]; ok && row.Kind == "asset" {
			row.Type, row.Size, row.CreatedAt = f.Type, f.Size, &f.CreatedAt
			if everything || f.Public {
				row.Name = f.Filename
			}
		}
		out = append(out, *row)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].Previews+out[i].Downloads, out[j].Previews+out[j].Downloads
		if a != b {
			return a > b
		}
		return out[i].Key < out[j].Key
	})
	out = out[:min(len(out), listLimit)]

	if everything {
		s.nameDriveFiles(ctx, out)
	}
	return out, nil
}

// nameDriveFiles asks Google for the names, a few at a time and only once a
// day. A file that can't be looked up simply stays without a name.
func (s *Service) nameDriveFiles(ctx context.Context, rows []FileRow) {
	if s.drive == nil || !s.drive.Enabled() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, driveNameTimeout)
	defer cancel()

	var jobs sync.WaitGroup
	lookups := 0
	for i := range rows {
		row := &rows[i]
		if row.Kind != "drive_file" {
			continue
		}
		key := "analytics:drive_file:" + row.Key
		if name, err := s.cache.Get(ctx, key); err == nil && name != "" {
			row.Name = name
			continue
		}
		if lookups++; lookups > driveNameLookups {
			continue
		}
		jobs.Add(1)
		go func() {
			defer jobs.Done()
			file, err := s.drive.Get(ctx, row.Key)
			if err != nil || file == nil {
				return
			}
			row.Name = file.Name
			_ = s.cache.Set(ctx, key, file.Name, driveNameTTL)
		}()
	}
	jobs.Wait()
}

// fillUnopened leaves out images, which are seen within a post without anybody
// opening them.
func (r *FileReport) fillUnopened(files []analytics.File, opened map[string]bool, everything bool) {
	r.Unopened = []FileRow{}
	for _, f := range files {
		if f.Type == "image" {
			continue
		}
		r.Documents++
		if opened[f.ID.String()] {
			continue
		}
		r.UnopenedCount++
		r.UnopenedBytes += f.Size
		if everything || f.Public {
			r.Unopened = append(r.Unopened, FileRow{
				Kind: "asset", Key: f.ID.String(), Name: f.Filename, Type: f.Type, Size: f.Size, CreatedAt: &f.CreatedAt,
			})
		}
	}
	sort.Slice(r.Unopened, func(i, j int) bool { return r.Unopened[i].Size > r.Unopened[j].Size })
	r.Unopened = r.Unopened[:min(len(r.Unopened), listLimit)]
}

func (r *FileReport) fillUnread(pages []analytics.LibraryPage, read map[string]bool) {
	seen := map[string]bool{}
	for key := range read {
		seen[strings.ToLower(key)] = true
	}

	r.UnreadPages = []UnreadPage{}
	r.PublishedPages = int64(len(pages))
	for _, p := range pages {
		id, slug := p.ID.String(), strings.ToLower(p.Slug)
		if seen[id] || seen[slug] || seen[id+"-"+slug] {
			continue
		}
		r.UnreadPages = append(r.UnreadPages, UnreadPage{Key: id, Name: p.Name, Path: "/l/" + p.Slug, UpdatedAt: p.UpdatedAt})
	}
	sort.Slice(r.UnreadPages, func(i, j int) bool { return r.UnreadPages[i].UpdatedAt.Before(r.UnreadPages[j].UpdatedAt) })
	r.UnreadPageCount = int64(len(r.UnreadPages))
	r.UnreadPages = r.UnreadPages[:min(len(r.UnreadPages), listLimit)]
}

func fileTypes(files []analytics.File) []FileType {
	types := map[string]*FileType{}
	for _, f := range files {
		if types[f.Type] == nil {
			types[f.Type] = &FileType{Type: f.Type}
		}
		types[f.Type].Count++
		types[f.Type].Bytes += f.Size
	}

	out := make([]FileType, 0, len(types))
	for _, t := range types {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bytes != out[j].Bytes {
			return out[i].Bytes > out[j].Bytes
		}
		return out[i].Type < out[j].Type
	})
	return out
}

// storageOf works out how the files still here added up over time and when the
// disk is full if as much is uploaded as lately.
func storageOf(files []analytics.File, days []string, server *analytics.ServerHour, now time.Time) Storage {
	out := Storage{Files: int64(len(files)), Points: make([]StoragePoint, len(days))}

	added := map[string]int64{}
	before := int64(0)
	recent := int64(0)
	growthSince := now.AddDate(0, 0, -growthDays)
	oldest := now
	for _, f := range files {
		out.Bytes += f.Size
		if day := analytics.Day(f.CreatedAt); day < days[0] {
			before += f.Size
		} else {
			added[day] += f.Size
		}
		if f.CreatedAt.After(growthSince) {
			recent += f.Size
		}
		if f.CreatedAt.Before(oldest) {
			oldest = f.CreatedAt
		}
	}
	for i, day := range days {
		before += added[day]
		out.Points[i] = StoragePoint{Day: day, Bytes: before}
	}

	observed := min(now.Sub(oldest).Hours()/24, growthDays)
	if observed >= 1 {
		out.BytesPerDay = float64(recent) / observed
	}

	if server != nil {
		out.DiskUsed, out.DiskTotal = server.DiskUsedBytes, server.DiskTotalBytes
		if free := out.DiskTotal - out.DiskUsed; out.BytesPerDay > 0 && free >= 0 {
			left := int(float64(free) / out.BytesPerDay)
			out.FullInDays = &left
		}
	}
	return out
}
