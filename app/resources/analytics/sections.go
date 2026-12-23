package analytics

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/exam_protocol"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/accessgrant"
	"github.com/Southclaws/storyden/internal/ent/accesspass"
	"github.com/Southclaws/storyden/internal/ent/account"
	"github.com/Southclaws/storyden/internal/ent/analyticsevent"
	"github.com/Southclaws/storyden/internal/ent/auditlog"
	"github.com/Southclaws/storyden/internal/ent/bugreport"
	"github.com/Southclaws/storyden/internal/ent/examprotocol"
	"github.com/Southclaws/storyden/internal/ent/examsurvey"
	"github.com/Southclaws/storyden/internal/ent/listing"
	"github.com/Southclaws/storyden/internal/ent/listingfavourite"
	"github.com/Southclaws/storyden/internal/ent/listingoffer"
	"github.com/Southclaws/storyden/internal/ent/node"
	"github.com/Southclaws/storyden/internal/ent/post"
	"github.com/Southclaws/storyden/internal/ent/report"
	"github.com/Southclaws/storyden/internal/ent/servererror"
	"github.com/Southclaws/storyden/internal/ent/servermetrichour"
	"github.com/Southclaws/storyden/internal/ent/warning"
)

type MarketItem struct {
	ID         xid.ID
	Title      string
	Slug       string
	Category   string
	PriceCents int
	Free       bool
	Status     string
	CreatedAt  time.Time
	ExpiresAt  *time.Time
	SoldAt     *time.Time
	Deleted    bool
	Views      int
	Favourites int
	Offers     []int
}

// MarketItems lists every listing there ever was, deleted ones included.
func (r *Repository) MarketItems(ctx context.Context) ([]MarketItem, error) {
	rows, err := r.db.Listing.Query().
		Select(
			listing.FieldID, listing.FieldTitle, listing.FieldSlug, listing.FieldCategory,
			listing.FieldPriceCents, listing.FieldPriceType, listing.FieldStatus, listing.FieldCreatedAt,
			listing.FieldExpiresAt, listing.FieldSoldAt, listing.FieldDeletedAt, listing.FieldViewCount,
		).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	var offers []struct {
		ListingID   xid.ID `json:"listing_id"`
		AmountCents int    `json:"amount_cents"`
	}
	err = r.db.ListingOffer.Query().
		Select(listingoffer.FieldListingID, listingoffer.FieldAmountCents).
		Scan(ctx, &offers)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	offersOf := map[xid.ID][]int{}
	for _, o := range offers {
		offersOf[o.ListingID] = append(offersOf[o.ListingID], o.AmountCents)
	}

	var favourites []struct {
		ListingID xid.ID `json:"listing_id"`
		Count     int    `json:"count"`
	}
	err = r.db.ListingFavourite.Query().
		GroupBy(listingfavourite.FieldListingID).
		Aggregate(ent.Count()).
		Scan(ctx, &favourites)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	favouritesOf := map[xid.ID]int{}
	for _, f := range favourites {
		favouritesOf[f.ListingID] = f.Count
	}

	out := make([]MarketItem, len(rows))
	for i, l := range rows {
		out[i] = MarketItem{
			ID:         l.ID,
			Title:      l.Title,
			Slug:       l.Slug,
			Category:   l.Category,
			PriceCents: l.PriceCents,
			Free:       l.PriceType == listing.PriceTypeFree || l.PriceCents == 0,
			Status:     l.Status.String(),
			CreatedAt:  l.CreatedAt,
			ExpiresAt:  l.ExpiresAt,
			SoldAt:     l.SoldAt,
			Deleted:    l.DeletedAt != nil,
			Views:      l.ViewCount,
			Favourites: favouritesOf[l.ID],
			Offers:     offersOf[l.ID],
		}
	}
	return out, nil
}

type SubmittedProtocol struct {
	*exam_protocol.Protocol
	SubmittedAt     time.Time
	SurveyStartedAt time.Time
	Subject         string
}

func (r *Repository) SubmittedProtocols(ctx context.Context, since time.Time) ([]SubmittedProtocol, error) {
	surveys, err := r.db.ExamSurvey.Query().
		Select(examsurvey.FieldID, examsurvey.FieldSubjects, examsurvey.FieldCreatedAt).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	started := map[xid.ID]time.Time{}
	subjects := map[xid.ID]map[string]string{}
	for _, s := range surveys {
		started[s.ID] = s.CreatedAt
		subjects[s.ID] = map[string]string{}
		for _, subject := range s.Subjects {
			subjects[s.ID][subject.ID] = subject.Name
		}
	}

	rows, err := r.db.ExamProtocol.Query().
		Where(examprotocol.SubmittedAtNotNil(), examprotocol.SubmittedAtGTE(since)).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]SubmittedProtocol, len(rows))
	for i, p := range rows {
		out[i] = SubmittedProtocol{
			Protocol:        exam_protocol.MapProtocol(p),
			SubmittedAt:     *p.SubmittedAt,
			SurveyStartedAt: started[p.SurveyID],
			Subject:         subjects[p.SurveyID][p.SubjectID],
		}
	}
	return out, nil
}

type Case struct {
	Kind      string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
	Automatic bool
	HandledBy *xid.ID
}

func (r *Repository) Reports(ctx context.Context) ([]Case, error) {
	rows, err := r.db.Report.Query().
		Select(
			report.FieldID, report.FieldTargetKind, report.FieldStatus, report.FieldCreatedAt,
			report.FieldUpdatedAt, report.FieldReportedByID, report.FieldHandledByID,
		).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]Case, len(rows))
	for i, v := range rows {
		out[i] = Case{
			Kind: v.TargetKind, Status: v.Status, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt,
			Automatic: v.ReportedByID == nil, HandledBy: v.HandledByID,
		}
	}
	return out, nil
}

func (r *Repository) Feedback(ctx context.Context) ([]Case, error) {
	rows, err := r.db.BugReport.Query().
		Select(bugreport.FieldID, bugreport.FieldCategory, bugreport.FieldStatus, bugreport.FieldCreatedAt, bugreport.FieldUpdatedAt).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]Case, len(rows))
	for i, v := range rows {
		out[i] = Case{Kind: v.Category, Status: v.Status, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt}
	}
	return out, nil
}

type PassGrant struct {
	PassID      xid.ID
	Status      string
	CreatedAt   time.Time
	ExpiresAt   *time.Time
	RequestedAt *time.Time
	DecidedAt   *time.Time
}

type Pass struct {
	ID   xid.ID
	Name string
}

func (r *Repository) Passes(ctx context.Context) ([]Pass, []PassGrant, error) {
	passes, err := r.db.AccessPass.Query().
		Order(accesspass.BySort(), accesspass.ByName()).
		Select(accesspass.FieldID, accesspass.FieldName).
		All(ctx)
	if err != nil {
		return nil, nil, fault.Wrap(err, fctx.With(ctx))
	}
	grants, err := r.db.AccessGrant.Query().
		Select(
			accessgrant.FieldID, accessgrant.FieldPassID, accessgrant.FieldStatus, accessgrant.FieldCreatedAt,
			accessgrant.FieldExpiresAt, accessgrant.FieldRequestedAt, accessgrant.FieldDecidedAt,
		).
		All(ctx)
	if err != nil {
		return nil, nil, fault.Wrap(err, fctx.With(ctx))
	}

	names := make([]Pass, len(passes))
	for i, p := range passes {
		names[i] = Pass{ID: p.ID, Name: p.Name}
	}
	out := make([]PassGrant, len(grants))
	for i, g := range grants {
		out[i] = PassGrant{
			PassID: g.PassID, Status: g.Status.String(), CreatedAt: g.CreatedAt,
			ExpiresAt: g.ExpiresAt, RequestedAt: g.RequestedAt, DecidedAt: g.DecidedAt,
		}
	}
	return names, out, nil
}

type Waiting struct {
	Count    int
	OldestAt *time.Time
}

func (r *Repository) PostsInReview(ctx context.Context) (Waiting, error) {
	query := r.db.Post.Query().Where(post.VisibilityEQ(post.VisibilityReview), post.DeletedAtIsNil())
	n, err := query.Clone().Count(ctx)
	if err != nil || n == 0 {
		return Waiting{}, fault.Wrap(err, fctx.With(ctx))
	}
	oldest, err := query.Order(post.ByCreatedAt()).Select(post.FieldID, post.FieldCreatedAt).First(ctx)
	if err != nil {
		return Waiting{}, fault.Wrap(err, fctx.With(ctx))
	}
	return Waiting{Count: n, OldestAt: &oldest.CreatedAt}, nil
}

func (r *Repository) PagesInReview(ctx context.Context) (Waiting, error) {
	query := r.db.Node.Query().Where(node.VisibilityEQ(node.VisibilityReview))
	n, err := query.Clone().Count(ctx)
	if err != nil || n == 0 {
		return Waiting{}, fault.Wrap(err, fctx.With(ctx))
	}
	oldest, err := query.Order(node.ByCreatedAt()).Select(node.FieldID, node.FieldCreatedAt).First(ctx)
	if err != nil {
		return Waiting{}, fault.Wrap(err, fctx.With(ctx))
	}
	return Waiting{Count: n, OldestAt: &oldest.CreatedAt}, nil
}

func (r *Repository) WarningsBetween(ctx context.Context, from, until time.Time) (int, error) {
	n, err := r.db.Warning.Query().Where(warning.CreatedAtGTE(from), warning.CreatedAtLT(until)).Count(ctx)
	if err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}
	return n, nil
}

// ActionsBy counts the entries of the audit log per person.
func (r *Repository) ActionsBy(ctx context.Context, from, until time.Time) (map[xid.ID]int, error) {
	var rows []struct {
		By    *xid.ID `json:"enacted_by_id"`
		Count int     `json:"count"`
	}
	err := r.db.AuditLog.Query().
		Where(auditlog.EnactedByIDNotNil(), auditlog.CreatedAtGTE(from), auditlog.CreatedAtLT(until)).
		GroupBy(auditlog.FieldEnactedByID).
		Aggregate(ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := map[xid.ID]int{}
	for _, row := range rows {
		out[deref(row.By)] = row.Count
	}
	return out, nil
}

func (r *Repository) MemberNames(ctx context.Context, ids []xid.ID) (map[xid.ID]string, error) {
	rows, err := r.db.Account.Query().
		Where(account.IDIn(ids...)).
		Select(account.FieldID, account.FieldName).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	out := make(map[xid.ID]string, len(rows))
	for _, a := range rows {
		out[a.ID] = a.Name
	}
	return out, nil
}

func (r *Repository) ServerHoursBetween(ctx context.Context, from, until time.Time) ([]ServerHour, error) {
	rows, err := r.db.ServerMetricHour.Query().
		Where(servermetrichour.HourGTE(from.UTC()), servermetrichour.HourLT(until.UTC())).
		Order(servermetrichour.ByHour()).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	out := make([]ServerHour, len(rows))
	for i, row := range rows {
		out[i] = mapServerHour(row)
	}
	return out, nil
}

// LoadsByRoute counts the measured page loads per area. With a limit only those
// that took no longer.
func (r *Repository) LoadsByRoute(ctx context.Context, vital, from, to string, limit int64) (map[string]int, error) {
	query := r.db.AnalyticsEvent.Query().Where(
		analyticsevent.Kind(KindVital),
		analyticsevent.LabelEQ(vital),
		analyticsevent.RouteNEQ(""),
		analyticsevent.DayGTE(from),
		analyticsevent.DayLTE(to),
	)
	if limit > 0 {
		query.Where(analyticsevent.ValueLTE(limit))
	}

	var rows []struct {
		Route string `json:"route"`
		Count int    `json:"count"`
	}
	if err := query.GroupBy(analyticsevent.FieldRoute).Aggregate(ent.Count()).Scan(ctx, &rows); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	out := make(map[string]int, len(rows))
	for _, row := range rows {
		out[row.Route] = row.Count
	}
	return out, nil
}

type OpenError struct {
	ID          xid.ID
	Method      string
	Route       string
	Status      int
	Panic       bool
	Count       int
	FirstSeenAt time.Time
	LastSeenAt  time.Time
}

func (r *Repository) OpenErrors(ctx context.Context, limit int) ([]OpenError, int, error) {
	query := r.db.ServerError.Query().Where(servererror.ResolvedAtIsNil())
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fault.Wrap(err, fctx.With(ctx))
	}
	rows, err := query.Order(servererror.ByLastSeenAt(sql.OrderDesc())).Limit(limit).All(ctx)
	if err != nil {
		return nil, 0, fault.Wrap(err, fctx.With(ctx))
	}
	out := make([]OpenError, len(rows))
	for i, e := range rows {
		out[i] = OpenError{
			ID: e.ID, Method: e.Method, Route: e.Route, Status: e.Status, Panic: e.Panic,
			Count: e.Count, FirstSeenAt: e.FirstSeenAt, LastSeenAt: e.LastSeenAt,
		}
	}
	return out, total, nil
}
