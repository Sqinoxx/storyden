package server_error

import (
	"context"
	"time"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/internal/ent"
	entservererror "github.com/Southclaws/storyden/internal/ent/servererror"
)

type ID xid.ID

func (i ID) String() string { return xid.ID(i).String() }

type ServerError struct {
	ID          ID
	Fingerprint string
	Method      string
	Route       string
	Status      int
	Message     string
	Panic       bool
	Count       int
	FirstSeenAt time.Time
	LastSeenAt  time.Time
	LastTraceID opt.Optional[string]
	ResolvedAt  opt.Optional[time.Time]
}

func Map(r *ent.ServerError) *ServerError {
	return &ServerError{
		ID:          ID(r.ID),
		Fingerprint: r.Fingerprint,
		Method:      r.Method,
		Route:       r.Route,
		Status:      r.Status,
		Message:     r.Message,
		Panic:       r.Panic,
		Count:       r.Count,
		FirstSeenAt: r.FirstSeenAt,
		LastSeenAt:  r.LastSeenAt,
		LastTraceID: opt.NewPtr(r.LastTraceID),
		ResolvedAt:  opt.NewPtr(r.ResolvedAt),
	}
}

type Occurrence struct {
	Fingerprint string
	Method      string
	Route       string
	Status      int
	Message     string
	Panic       bool
	TraceID     opt.Optional[string]
	At          time.Time
}

type Outcome struct {
	Error    *ServerError
	New      bool
	Reopened bool
}

type Repository struct {
	db *ent.Client
}

func New(db *ent.Client) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Record(ctx context.Context, o Occurrence) (*Outcome, error) {
	existing, err := r.db.ServerError.Query().
		Where(entservererror.Fingerprint(o.Fingerprint)).
		Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if existing == nil {
		create := r.db.ServerError.Create().
			SetFingerprint(o.Fingerprint).
			SetMethod(o.Method).
			SetRoute(o.Route).
			SetStatus(o.Status).
			SetMessage(o.Message).
			SetPanic(o.Panic).
			SetCount(1).
			SetFirstSeenAt(o.At).
			SetLastSeenAt(o.At)
		o.TraceID.Call(func(v string) { create.SetLastTraceID(v) })

		created, err := create.Save(ctx)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		return &Outcome{Error: Map(created), New: true}, nil
	}

	update := r.db.ServerError.UpdateOne(existing).
		AddCount(1).
		SetStatus(o.Status).
		SetMessage(o.Message).
		SetPanic(o.Panic).
		SetLastSeenAt(o.At).
		ClearResolvedAt()
	o.TraceID.Call(func(v string) { update.SetLastTraceID(v) })

	updated, err := update.Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return &Outcome{Error: Map(updated), Reopened: existing.ResolvedAt != nil}, nil
}

type Filter struct {
	Resolved opt.Optional[bool]
}

func (r *Repository) List(ctx context.Context, page pagination.Parameters, filter Filter) (pagination.Result[*ServerError], error) {
	query := r.db.ServerError.Query()

	filter.Resolved.Call(func(resolved bool) {
		if resolved {
			query.Where(entservererror.ResolvedAtNotNil())
		} else {
			query.Where(entservererror.ResolvedAtIsNil())
		}
	})

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return pagination.Result[*ServerError]{}, fault.Wrap(err, fctx.With(ctx))
	}

	result, err := query.
		Order(ent.Desc(entservererror.FieldLastSeenAt), ent.Desc(entservererror.FieldID)).
		Limit(page.Limit()).
		Offset(page.Offset()).
		All(ctx)
	if err != nil {
		return pagination.Result[*ServerError]{}, fault.Wrap(err, fctx.With(ctx))
	}

	return pagination.NewPageResult(page, total, dt.Map(result, Map)), nil
}

func (r *Repository) SetResolved(ctx context.Context, id ID, resolved bool) (*ServerError, error) {
	update := r.db.ServerError.UpdateOneID(xid.ID(id))
	if resolved {
		update.SetResolvedAt(time.Now())
	} else {
		update.ClearResolvedAt()
	}

	updated, err := update.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound))
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return Map(updated), nil
}

func (r *Repository) ResolveAll(ctx context.Context) (int, error) {
	n, err := r.db.ServerError.Update().
		Where(entservererror.ResolvedAtIsNil()).
		SetResolvedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}

	return n, nil
}

func (r *Repository) Delete(ctx context.Context, id ID) error {
	err := r.db.ServerError.DeleteOneID(xid.ID(id)).Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound))
		}
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

func (r *Repository) PruneResolved(ctx context.Context, before time.Time) (int, error) {
	n, err := r.db.ServerError.Delete().
		Where(entservererror.ResolvedAtLT(before)).
		Exec(ctx)
	if err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}

	return n, nil
}
