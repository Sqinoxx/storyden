package pdf_summary

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"
	"github.com/rs/xid"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/app/resources/asset/asset_querier"
	"github.com/Southclaws/storyden/app/resources/asset/asset_writer"
	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/app/resources/post"
	"github.com/Southclaws/storyden/app/services/summary_text"
	thread_service "github.com/Southclaws/storyden/app/services/thread"
	"github.com/Southclaws/storyden/internal/config"
	ent_asset "github.com/Southclaws/storyden/internal/ent/asset"
	"github.com/Southclaws/storyden/internal/infrastructure/ai"
	"github.com/Southclaws/storyden/internal/infrastructure/object"
	"github.com/Southclaws/storyden/internal/infrastructure/ocr"
)

// Version identifies how summaries are made. Changing it queues every PDF
// for a new summary.
const Version = "pdf-v2"

const (
	minTextChars = 300
	previewTerms = 6

	mapMaxTokens    = 250
	mapAttempts     = 2
	reduceMaxTokens = 500
	reduceAttempts  = 3

	temperature = 0.1
)

type Status string

const (
	StatusReady       Status = "ready"
	StatusPending     Status = "pending"
	StatusUnavailable Status = "unavailable"
)

type Result struct {
	Status  Status
	Summary string
	Quality string
	Preview string
}

var errNotFound = fault.New("attachment not found in thread", ftag.With(ftag.NotFound))

// progress keeps the notes of chunks already read, so a job interrupted by a
// member request continues where it stopped instead of starting over.
type progress struct {
	hash  string
	notes []*chunkNotes
}

type Service struct {
	logger   *slog.Logger
	cfg      config.Config
	prompter ai.Prompter
	threads  thread_service.Service
	assetQ   *asset_querier.Querier
	assetW   *asset_writer.Writer
	objects  object.Storer
	now      func() time.Time

	mu                sync.Mutex
	progress          map[xid.ID]*progress
	largeBlockedUntil time.Time
}

func Build() fx.Option {
	return fx.Options(
		fx.Provide(New, newWorker),
		fx.Invoke(func(*Worker) {}),
	)
}

func New(logger *slog.Logger, cfg config.Config, prompter ai.Prompter, threads thread_service.Service, assetQ *asset_querier.Querier, assetW *asset_writer.Writer, objects object.Storer) *Service {
	return &Service{
		logger:   logger,
		cfg:      cfg,
		prompter: prompter,
		threads:  threads,
		assetQ:   assetQ,
		assetW:   assetW,
		objects:  objects,
		now:      time.Now,
		progress: map[xid.ID]*progress{},
	}
}

func isPDF(a *asset.Asset) bool {
	name := strings.ToLower(a.Name.String())
	return a.MIME.String() == "application/pdf" || strings.HasSuffix(name, ".pdf") || strings.HasSuffix(name, "-pdf")
}

func textOf(a *asset.Asset) (string, bool) {
	if a.OCRStatus != string(ent_asset.OcrStatusCompleted) {
		return "", false
	}
	t := strings.TrimSpace(a.OCRText.OrZero())
	return t, len([]rune(t)) >= minTextChars
}

func hashOf(text string) string {
	h := sha256.Sum256([]byte(Version + "\x00" + text))
	return hex.EncodeToString(h[:16])
}

func stored(a *asset.Asset, text string) (asset.Summary, bool) {
	s, ok := a.Summary.Get()
	if !ok || !slices.Contains(textHashes(text), s.Hash) {
		return asset.Summary{}, false
	}
	return s, true
}

// textHashes also covers the forms the same text was stored in before the
// extractor kept page breaks, so extracting a PDF again does not discard
// its summary.
func textHashes(text string) []string {
	hashes := []string{hashOf(text)}
	if !strings.Contains(text, ocr.PageBreak) {
		return hashes
	}

	for _, legacy := range []string{
		strings.ReplaceAll(text, ocr.PageBreak, ""),
		strings.ReplaceAll(text, ocr.PageBreak, "\n"),
		strings.ReplaceAll(text, "\n"+ocr.PageBreak, "\n\n"),
	} {
		hashes = append(hashes, hashOf(strings.TrimSpace(legacy)))
	}
	return hashes
}

func (s *Service) load(ctx context.Context, threadID post.ID, assetID asset.AssetID) (*asset.Asset, error) {
	thr, err := s.threads.Get(ctx, threadID, pagination.NewPageParams(1, 1))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if thr.Access.Ok() {
		return nil, fault.Wrap(errNotFound, fctx.With(ctx))
	}

	a, err := s.assetQ.GetInThread(ctx, xid.ID(assetID), xid.ID(threadID))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound))
	}
	if !isPDF(a) {
		return nil, fault.Wrap(errNotFound, fctx.With(ctx))
	}
	return a, nil
}

// Get returns the stored summary, or a preview of the computed facts while
// the summary is still waiting for the night.
func (s *Service) Get(ctx context.Context, threadID post.ID, assetID asset.AssetID) (*Result, error) {
	a, err := s.load(ctx, threadID, assetID)
	if err != nil {
		return nil, err
	}

	text, ok := textOf(a)
	if !ok {
		return &Result{Status: StatusUnavailable}, nil
	}

	if sum, ok := stored(a, text); ok {
		return &Result{Status: StatusReady, Summary: sum.HTML, Quality: sum.Quality}, nil
	}

	name := summary_text.DisplayName(a.Name.String())
	f := factsOf(name, text, s.pageCount(ctx, a), s.now())
	terms := selectText(text, chunkChars).terms
	if len(terms) > previewTerms {
		terms = terms[:previewTerms]
	}
	return &Result{Status: StatusPending, Preview: renderPreview(f, terms)}, nil
}

// pageCount reads the page count from the file once and stores it. Zero means
// it could not be read.
func (s *Service) pageCount(ctx context.Context, a *asset.Asset) int {
	if n, ok := a.PageCount.Get(); ok {
		return n
	}

	n, err := s.readPageCount(ctx, a)
	if err != nil {
		s.logger.Warn("could not read pdf page count", slog.String("asset", a.ID.String()), slog.String("error", err.Error()))
		if ctx.Err() != nil {
			return 0
		}
	}
	if err := s.assetW.SetPageCount(ctx, xid.ID(a.ID), n); err != nil {
		s.logger.Error("failed to store pdf page count", slog.String("asset", a.ID.String()), slog.String("error", err.Error()))
	}
	return n
}

func (s *Service) readPageCount(ctx context.Context, a *asset.Asset) (int, error) {
	maxBytes := int64(s.cfg.OCRMaxFileSizeMB) * 1024 * 1024
	if maxBytes > 0 && int64(a.Size) > maxBytes {
		return 0, fault.New("file exceeds size limit")
	}

	rc, _, err := s.objects.Read(ctx, asset.BuildAssetPath(a.Name))
	if err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}
	if c, ok := rc.(io.Closer); ok {
		defer c.Close()
	}

	var r io.Reader = rc
	if maxBytes > 0 {
		r = io.LimitReader(rc, maxBytes+1)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}
	return ocr.PDFPageCount(ctx, data)
}

func interrupted(ctx context.Context, err error) bool {
	return errors.Is(err, ai.ErrPreempted) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil
}

// summariseFull reads the whole document in chunks, then asks for one overview built from the notes of every chunk.
func (s *Service) summariseFull(ctx context.Context, a *asset.Asset, j *job) (err error) {
	defer func() {
		if r := recover(); r != nil {
			s.logger.Error("pdf summary panicked", slog.String("asset", a.ID.String()), slog.Any("panic", r), slog.String("stack", string(debug.Stack())))
			err = fault.Newf("pdf summary panicked: %v", r)
		}
	}()

	id := xid.ID(a.ID)

	text, ok := textOf(a)
	if !ok || !isPDF(a) {
		return s.assetW.SetSummaryStatus(ctx, id, ent_asset.AiSummaryStatusSkipped)
	}
	if _, ok := stored(a, text); ok {
		return s.assetW.SetSummaryStatus(ctx, id, ent_asset.AiSummaryStatusDone)
	}

	name := summary_text.DisplayName(a.Name.String())
	hash := hashOf(text)
	f := factsOf(name, text, s.pageCount(ctx, a), s.now())

	notes, err := s.readChunks(ctx, j, id, name, hash, text)
	if err != nil {
		return err
	}

	fl, err := s.overview(ctx, j, name, text, f, notes)
	if err != nil {
		return err
	}

	s.forget(id)

	if fl == nil {
		return s.assetW.SetSummaryStatus(ctx, id, ent_asset.AiSummaryStatusFailed)
	}

	html, err := summary_text.SanitiseHTML(render(*fl))
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return s.assetW.SetSummary(ctx, id, html, hash, Version)
}

func (s *Service) readChunks(ctx context.Context, j *job, id xid.ID, name, hash, text string) ([]*chunkNotes, error) {
	chunks := sampleChunks(chunkText(text), maxChunks)

	s.mu.Lock()
	p, ok := s.progress[id]
	if !ok || p.hash != hash || len(p.notes) != len(chunks) {
		p = &progress{hash: hash, notes: make([]*chunkNotes, len(chunks))}
		s.progress[id] = p
	}
	s.mu.Unlock()

	for i, chunk := range chunks {
		if p.notes[i] != nil {
			continue
		}
		n, err := s.readChunk(ctx, j, name, i, len(chunks), chunk)
		if err != nil {
			return nil, err
		}
		p.notes[i] = n
	}
	return p.notes, nil
}

func (s *Service) readChunk(ctx context.Context, j *job, name string, i, total int, chunk string) (*chunkNotes, error) {
	for range mapAttempts {
		n, err := ask(ctx, s, j, "Notizen zu einem Abschnitt", mapPrompt(name, i, total, chunk), chunkNotes{},
			ai.WithSystem(mapInstructions), ai.WithLowPriority(), ai.WithMaxTokens(mapMaxTokens), ai.WithTemperature(temperature))
		if err == nil {
			return n, nil
		}
		if interrupted(ctx, err) || !errors.Is(err, ai.ErrInvalidAnswer) {
			return nil, err
		}
	}
	return &chunkNotes{}, nil
}

// overview returns nil fields when the model gave no usable answer.
func (s *Service) overview(ctx context.Context, j *job, name, text string, f facts, notes []*chunkNotes) (*fields, error) {
	prompt := reducePrompt(name, text, f, mergeTopics(notes))
	for range reduceAttempts {
		o, err := ask(ctx, s, j, "Übersicht über ein Dokument", prompt, overview{},
			ai.WithSystem(reduceInstructions), ai.WithLowPriority(), ai.WithMaxTokens(reduceMaxTokens), ai.WithTemperature(temperature))
		if err != nil {
			if interrupted(ctx, err) || !errors.Is(err, ai.ErrInvalidAnswer) {
				return nil, err
			}
			continue
		}
		if fl, ok := buildFields(f, o, notes, text); ok {
			return &fl, nil
		}
	}
	return nil, nil
}

func (s *Service) forget(id xid.ID) {
	s.mu.Lock()
	delete(s.progress, id)
	s.mu.Unlock()
}
