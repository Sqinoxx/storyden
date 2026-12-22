package listing_repo

import (
	"context"
	stdsql "database/sql"
	"errors"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/role/role_hydrate"
	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/app/resources/listing"
	"github.com/Southclaws/storyden/app/resources/mark"
	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/internal/ent"
	ent_account "github.com/Southclaws/storyden/internal/ent/account"
	ent_asset "github.com/Southclaws/storyden/internal/ent/asset"
	ent_listing "github.com/Southclaws/storyden/internal/ent/listing"
	"github.com/Southclaws/storyden/internal/ent/listingfavourite"
	"github.com/Southclaws/storyden/internal/ent/listingoffer"
	"github.com/Southclaws/storyden/internal/ent/listingview"
)

type Repository struct {
	db    *ent.Client
	roles *role_hydrate.Hydrator
}

func New(db *ent.Client, roles *role_hydrate.Hydrator) *Repository {
	return &Repository{db: db, roles: roles}
}

type Option func(*ent.ListingMutation)

func WithTitle(v string) Option {
	return func(m *ent.ListingMutation) { m.SetTitle(v) }
}

func WithDescription(v string) Option {
	return func(m *ent.ListingMutation) { m.SetDescription(v) }
}

func WithPrice(cents int) Option {
	return func(m *ent.ListingMutation) { m.SetPriceCents(cents) }
}

func WithPriceType(v listing.PriceType) Option {
	return func(m *ent.ListingMutation) { m.SetPriceType(ent_listing.PriceType(v.String())) }
}

func WithPriceDrop(previousCents int, at time.Time) Option {
	return func(m *ent.ListingMutation) {
		m.SetPreviousPriceCents(previousCents)
		m.SetPriceDroppedAt(at)
	}
}

func WithoutPriceDrop() Option {
	return func(m *ent.ListingMutation) {
		m.ClearPreviousPriceCents()
		m.ClearPriceDroppedAt()
	}
}

func WithCategory(v string) Option {
	return func(m *ent.ListingMutation) { m.SetCategory(v) }
}

func WithCondition(v listing.Condition) Option {
	return func(m *ent.ListingMutation) { m.SetCondition(ent_listing.Condition(v.String())) }
}

func WithStatus(v listing.Status) Option {
	return func(m *ent.ListingMutation) { m.SetStatus(ent_listing.Status(v.String())) }
}

func WithSoldAt(t time.Time) Option {
	return func(m *ent.ListingMutation) { m.SetSoldAt(t) }
}

func WithoutSoldAt() Option {
	return func(m *ent.ListingMutation) { m.ClearSoldAt() }
}

func WithLocation(v opt.Optional[string]) Option {
	return func(m *ent.ListingMutation) {
		if s, ok := v.Get(); ok && s != "" {
			m.SetLocation(s)
		} else {
			m.ClearLocation()
		}
	}
}

func WithExpiresAt(t time.Time) Option {
	return func(m *ent.ListingMutation) {
		m.SetExpiresAt(t)
		m.ClearExpiryNotifiedAt()
	}
}

func WithAssets(ids []asset.AssetID) Option {
	return func(m *ent.ListingMutation) {
		m.ClearAssets()
		m.AddAssetIDs(ids...)
		m.SetAssetOrder(dt.Map(ids, func(id asset.AssetID) string { return id.String() }))
	}
}

func (r *Repository) Create(ctx context.Context, owner account.AccountID, title string, expiresAt time.Time, opts ...Option) (*listing.Listing, error) {
	id := xid.New()
	create := r.db.Listing.Create()
	mutation := create.Mutation()

	mutation.SetID(id)
	mutation.SetAccountID(xid.ID(owner))
	mutation.SetTitle(title)
	mutation.SetSlug(fmt.Sprintf("%s-%s", id, mark.Slugify(title)))
	mutation.SetDescription("")
	mutation.SetExpiresAt(expiresAt)

	for _, fn := range opts {
		fn(mutation)
	}

	err := create.Exec(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.AlreadyExists))
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return r.Get(ctx, listing.NewID(listing.ID(id)))
}

func (r *Repository) Update(ctx context.Context, id listing.ID, opts ...Option) (*listing.Listing, error) {
	update := r.db.Listing.UpdateOneID(xid.ID(id))
	mutation := update.Mutation()

	for _, fn := range opts {
		fn(mutation)
	}

	if title, ok := mutation.Title(); ok {
		mutation.SetSlug(fmt.Sprintf("%s-%s", xid.ID(id), mark.Slugify(title)))
	}

	err := update.Exec(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return r.Get(ctx, listing.NewID(id))
}

func (r *Repository) query() *ent.ListingQuery {
	return r.db.Listing.Query().
		Where(ent_listing.DeletedAtIsNil()).
		WithOwner().
		WithAssets()
}

func (r *Repository) mapMany(ctx context.Context, rows []*ent.Listing) ([]*listing.Listing, error) {
	owners := make([]*ent.Account, 0, len(rows))
	for _, row := range rows {
		if row.Edges.Owner != nil {
			owners = append(owners, row.Edges.Owner)
		}
	}
	if err := r.roles.HydrateRoleEdges(ctx, owners...); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return dt.MapErr(rows, listing.Map)
}

func (r *Repository) Get(ctx context.Context, key listing.QueryKey) (*listing.Listing, error) {
	row, err := r.query().Where(key.Predicate()).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound))
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	items, err := r.mapMany(ctx, []*ent.Listing{row})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return items[0], nil
}

func (r *Repository) GetMany(ctx context.Context, ids ...listing.ID) ([]*listing.Listing, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	rows, err := r.query().
		Where(ent_listing.IDIn(dt.Map(ids, func(id listing.ID) xid.ID { return xid.ID(id) })...)).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return r.mapMany(ctx, rows)
}

type Filter func(*ent.ListingQuery)

func WithCategories(v ...string) Filter {
	return func(lq *ent.ListingQuery) { lq.Where(ent_listing.CategoryIn(v...)) }
}

func WithConditions(v ...listing.Condition) Filter {
	return func(lq *ent.ListingQuery) {
		lq.Where(ent_listing.ConditionIn(dt.Map(v, func(c listing.Condition) ent_listing.Condition { return ent_listing.Condition(c.String()) })...))
	}
}

func WithPriceTypes(v ...listing.PriceType) Filter {
	return func(lq *ent.ListingQuery) {
		lq.Where(ent_listing.PriceTypeIn(dt.Map(v, func(c listing.PriceType) ent_listing.PriceType { return ent_listing.PriceType(c.String()) })...))
	}
}

func WithStatuses(v ...listing.Status) Filter {
	return func(lq *ent.ListingQuery) {
		lq.Where(ent_listing.StatusIn(dt.Map(v, func(c listing.Status) ent_listing.Status { return ent_listing.Status(c.String()) })...))
	}
}

func WithPriceMin(cents int) Filter {
	return func(lq *ent.ListingQuery) { lq.Where(ent_listing.PriceCentsGTE(cents)) }
}

func WithPriceMax(cents int) Filter {
	return func(lq *ent.ListingQuery) { lq.Where(ent_listing.PriceCentsLTE(cents)) }
}

func WithOwner(id account.AccountID) Filter {
	return func(lq *ent.ListingQuery) { lq.Where(ent_listing.AccountID(xid.ID(id))) }
}

func WithFavouritedBy(id account.AccountID) Filter {
	return func(lq *ent.ListingQuery) {
		lq.Where(ent_listing.HasFavouritesWith(listingfavourite.AccountID(xid.ID(id))))
	}
}

func WithActiveAt(now time.Time) Filter {
	return func(lq *ent.ListingQuery) { lq.Where(ent_listing.ExpiresAtGT(now)) }
}

type Sort string

const (
	SortNewest    Sort = "newest"
	SortPriceAsc  Sort = "price_asc"
	SortPriceDesc Sort = "price_desc"
)

func NewSort(s string) Sort {
	switch Sort(s) {
	case SortPriceAsc, SortPriceDesc:
		return Sort(s)
	default:
		return SortNewest
	}
}

func (r *Repository) List(ctx context.Context, params pagination.Parameters, sort Sort, filters ...Filter) (*pagination.Result[*listing.Listing], error) {
	q := r.query()
	for _, fn := range filters {
		fn(q)
	}

	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	switch sort {
	case SortPriceAsc:
		q.Order(ent_listing.ByPriceCents(), ent_listing.ByCreatedAt(sql.OrderDesc()))
	case SortPriceDesc:
		q.Order(ent_listing.ByPriceCents(sql.OrderDesc()), ent_listing.ByCreatedAt(sql.OrderDesc()))
	default:
		q.Order(ent_listing.ByCreatedAt(sql.OrderDesc()))
	}

	rows, err := q.Limit(params.Limit()).Offset(params.Offset()).All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	items, err := r.mapMany(ctx, rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	result := pagination.NewPageResult(params, total, items)

	return &result, nil
}

const adminBoostSlot = 4

func (r *Repository) ListWithAdminBoost(ctx context.Context, params pagination.Parameters, sort Sort, filters ...Filter) (*pagination.Result[*listing.Listing], error) {
	if sort != SortNewest {
		return r.List(ctx, params, sort, filters...)
	}

	q := r.query()
	for _, fn := range filters {
		fn(q)
	}

	boosted, err := q.Clone().
		Where(ent_listing.HasOwnerWith(ent_account.Admin(true))).
		Order(ent_listing.ByCreatedAt(sql.OrderDesc())).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return r.List(ctx, params, sort, filters...)
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	ahead, err := q.Clone().Where(ent_listing.CreatedAtGT(boosted.CreatedAt)).Count(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if ahead <= adminBoostSlot {
		return r.List(ctx, params, sort, filters...)
	}

	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	rest := q.Where(ent_listing.IDNEQ(boosted.ID)).Order(ent_listing.ByCreatedAt(sql.OrderDesc()))
	offset, limit := params.Offset(), params.Limit()

	var rows []*ent.Listing
	switch {
	case offset > adminBoostSlot:
		rows, err = rest.Limit(limit).Offset(offset - 1).All(ctx)
	case offset+limit > adminBoostSlot:
		rows, err = rest.Limit(limit - 1).Offset(offset).All(ctx)
		if err == nil {
			at := min(adminBoostSlot-offset, len(rows))
			rows = append(rows[:at], append([]*ent.Listing{boosted}, rows[at:]...)...)
		}
	default:
		rows, err = rest.Limit(limit).Offset(offset).All(ctx)
	}
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	items, err := r.mapMany(ctx, rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	result := pagination.NewPageResult(params, total, items)

	return &result, nil
}

func (r *Repository) PriceBounds(ctx context.Context, filters ...Filter) (int, int, error) {
	q := r.query()
	for _, fn := range filters {
		fn(q)
	}

	var rows []struct {
		Min *int `json:"min"`
		Max *int `json:"max"`
	}
	err := q.Aggregate(ent.Min(ent_listing.FieldPriceCents), ent.Max(ent_listing.FieldPriceCents)).Scan(ctx, &rows)
	if err != nil {
		return 0, 0, fault.Wrap(err, fctx.With(ctx))
	}
	if len(rows) == 0 || rows[0].Min == nil || rows[0].Max == nil {
		return 0, 0, nil
	}

	return *rows[0].Min, *rows[0].Max, nil
}

func (r *Repository) ListExpiringUnnotified(ctx context.Context, now time.Time, before time.Time) ([]*listing.Listing, error) {
	rows, err := r.query().
		Where(
			ent_listing.ExpiresAtGT(now),
			ent_listing.ExpiresAtLTE(before),
			ent_listing.ExpiryNotifiedAtIsNil(),
			ent_listing.StatusNEQ(ent_listing.StatusSold),
		).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return r.mapMany(ctx, rows)
}

func (r *Repository) MarkExpiryNotified(ctx context.Context, id listing.ID, at time.Time) error {
	err := r.db.Listing.UpdateOneID(xid.ID(id)).SetExpiryNotifiedAt(at).Exec(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

func (r *Repository) ListSoldBefore(ctx context.Context, cutoff time.Time) ([]listing.ID, error) {
	ids, err := r.db.Listing.Query().
		Where(
			ent_listing.DeletedAtIsNil(),
			ent_listing.StatusEQ(ent_listing.StatusSold),
			ent_listing.Or(
				ent_listing.SoldAtLTE(cutoff),
				ent_listing.And(ent_listing.SoldAtIsNil(), ent_listing.UpdatedAtLTE(cutoff)),
			),
		).
		IDs(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return dt.Map(ids, func(id xid.ID) listing.ID { return listing.ID(id) }), nil
}

func (r *Repository) ListExpiredUnsoldBefore(ctx context.Context, cutoff time.Time) ([]listing.ID, error) {
	ids, err := r.db.Listing.Query().
		Where(
			ent_listing.DeletedAtIsNil(),
			ent_listing.StatusNEQ(ent_listing.StatusSold),
			ent_listing.ExpiresAtLTE(cutoff),
		).
		IDs(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return dt.Map(ids, func(id xid.ID) listing.ID { return listing.ID(id) }), nil
}

func (r *Repository) ListTrashedBefore(ctx context.Context, cutoff time.Time) ([]listing.ID, error) {
	ids, err := r.db.Listing.Query().Where(ent_listing.DeletedAtLTE(cutoff)).IDs(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return dt.Map(ids, func(id xid.ID) listing.ID { return listing.ID(id) }), nil
}

func (r *Repository) Trash(ctx context.Context, id listing.ID, by account.AccountID) error {
	err := r.db.Listing.Update().
		Where(ent_listing.ID(xid.ID(id)), ent_listing.DeletedAtIsNil()).
		SetDeletedAt(time.Now()).
		SetDeletedBy(xid.ID(by)).
		Exec(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

func (r *Repository) Purge(ctx context.Context, id listing.ID) ([]asset.AssetID, error) {
	tx, err := r.db.Tx(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	defer func() { _ = tx.Rollback() }()

	lid := xid.ID(id)

	assetIDs, err := tx.Asset.Query().Where(ent_asset.HasListingsWith(ent_listing.ID(lid))).IDs(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if _, err := tx.ListingOffer.Delete().Where(listingoffer.ListingID(lid)).Exec(ctx); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if _, err := tx.ListingFavourite.Delete().Where(listingfavourite.ListingID(lid)).Exec(ctx); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if _, err := tx.ListingView.Delete().Where(listingview.ListingID(lid)).Exec(ctx); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := tx.Listing.UpdateOneID(lid).ClearAssets().Exec(ctx); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := tx.Listing.DeleteOneID(lid).Exec(ctx); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := tx.Commit(); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return assetIDs, nil
}

func (r *Repository) UpsertOffer(ctx context.Context, id listing.ID, buyer account.AccountID, amountCents int, message string) (*listing.Offer, error) {
	err := r.db.ListingOffer.Create().
		SetListingID(xid.ID(id)).
		SetAccountID(xid.ID(buyer)).
		SetAmountCents(amountCents).
		SetMessage(message).
		OnConflictColumns(listingoffer.FieldListingID, listingoffer.FieldAccountID).
		Update(func(u *ent.ListingOfferUpsert) {
			u.UpdateAmountCents()
			u.UpdateMessage()
			u.UpdateUpdatedAt()
		}).
		Exec(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	offer, ok, err := r.GetOffer(ctx, id, buyer)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if !ok {
		return nil, fault.New("offer missing after upsert", fctx.With(ctx))
	}

	return offer, nil
}

func (r *Repository) offerQuery() *ent.ListingOfferQuery {
	return r.db.ListingOffer.Query().WithBuyer()
}

func (r *Repository) mapOffers(ctx context.Context, rows []*ent.ListingOffer) ([]*listing.Offer, error) {
	buyers := make([]*ent.Account, 0, len(rows))
	for _, row := range rows {
		if row.Edges.Buyer != nil {
			buyers = append(buyers, row.Edges.Buyer)
		}
	}
	if err := r.roles.HydrateRoleEdges(ctx, buyers...); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return dt.MapErr(rows, listing.MapOffer)
}

func (r *Repository) GetOffer(ctx context.Context, id listing.ID, buyer account.AccountID) (*listing.Offer, bool, error) {
	row, err := r.offerQuery().
		Where(listingoffer.ListingID(xid.ID(id)), listingoffer.AccountID(xid.ID(buyer))).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, false, nil
		}
		return nil, false, fault.Wrap(err, fctx.With(ctx))
	}

	offers, err := r.mapOffers(ctx, []*ent.ListingOffer{row})
	if err != nil {
		return nil, false, fault.Wrap(err, fctx.With(ctx))
	}

	return offers[0], true, nil
}

func (r *Repository) ListOffers(ctx context.Context, id listing.ID) ([]*listing.Offer, error) {
	rows, err := r.offerQuery().
		Where(listingoffer.ListingID(xid.ID(id))).
		Order(listingoffer.ByUpdatedAt(sql.OrderDesc())).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return r.mapOffers(ctx, rows)
}

func (r *Repository) OfferedBy(ctx context.Context, buyer account.AccountID, ids ...listing.ID) (map[listing.ID]bool, error) {
	rows, err := r.db.ListingOffer.Query().
		Where(
			listingoffer.AccountID(xid.ID(buyer)),
			listingoffer.ListingIDIn(toXIDs(ids)...),
		).
		Select(listingoffer.FieldListingID).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make(map[listing.ID]bool, len(rows))
	for _, row := range rows {
		out[listing.ID(row.ListingID)] = true
	}
	return out, nil
}

func (r *Repository) OfferCounts(ctx context.Context, ids ...listing.ID) (map[listing.ID]int, error) {
	var rows []struct {
		ListingID xid.ID `json:"listing_id"`
		Count     int    `json:"count"`
	}

	err := r.db.ListingOffer.Query().
		Where(listingoffer.ListingIDIn(toXIDs(ids)...)).
		GroupBy(listingoffer.FieldListingID).
		Aggregate(ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make(map[listing.ID]int, len(rows))
	for _, row := range rows {
		out[listing.ID(row.ListingID)] = row.Count
	}
	return out, nil
}

func (r *Repository) AddFavourite(ctx context.Context, id listing.ID, acc account.AccountID) error {
	err := r.db.ListingFavourite.Create().
		SetListingID(xid.ID(id)).
		SetAccountID(xid.ID(acc)).
		OnConflictColumns(listingfavourite.FieldListingID, listingfavourite.FieldAccountID).
		DoNothing().
		Exec(ctx)
	if err != nil && !errors.Is(err, stdsql.ErrNoRows) {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

func (r *Repository) RemoveFavourite(ctx context.Context, id listing.ID, acc account.AccountID) error {
	_, err := r.db.ListingFavourite.Delete().
		Where(listingfavourite.ListingID(xid.ID(id)), listingfavourite.AccountID(xid.ID(acc))).
		Exec(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

func (r *Repository) FavouritedBy(ctx context.Context, acc account.AccountID, ids ...listing.ID) (map[listing.ID]bool, error) {
	rows, err := r.db.ListingFavourite.Query().
		Where(
			listingfavourite.AccountID(xid.ID(acc)),
			listingfavourite.ListingIDIn(toXIDs(ids)...),
		).
		Select(listingfavourite.FieldListingID).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make(map[listing.ID]bool, len(rows))
	for _, row := range rows {
		out[listing.ID(row.ListingID)] = true
	}
	return out, nil
}

func (r *Repository) FavouriteCounts(ctx context.Context, ids ...listing.ID) (map[listing.ID]int, error) {
	var rows []struct {
		ListingID xid.ID `json:"listing_id"`
		Count     int    `json:"count"`
	}

	err := r.db.ListingFavourite.Query().
		Where(listingfavourite.ListingIDIn(toXIDs(ids)...)).
		GroupBy(listingfavourite.FieldListingID).
		Aggregate(ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make(map[listing.ID]int, len(rows))
	for _, row := range rows {
		out[listing.ID(row.ListingID)] = row.Count
	}
	return out, nil
}

func (r *Repository) RecordView(ctx context.Context, id listing.ID, acc account.AccountID, now time.Time, window time.Duration) (bool, error) {
	tx, err := r.db.Tx(ctx)
	if err != nil {
		return false, fault.Wrap(err, fctx.With(ctx))
	}
	defer func() { _ = tx.Rollback() }()

	lid, aid := xid.ID(id), xid.ID(acc)

	existing, err := tx.ListingView.Query().
		Where(listingview.ListingID(lid), listingview.AccountID(aid)).
		Only(ctx)
	switch {
	case ent.IsNotFound(err):
		err = tx.ListingView.Create().
			SetListingID(lid).
			SetAccountID(aid).
			SetViewedAt(now).
			OnConflictColumns(listingview.FieldListingID, listingview.FieldAccountID).
			DoNothing().
			Exec(ctx)
		if err != nil {
			if errors.Is(err, stdsql.ErrNoRows) {
				return false, nil
			}
			return false, fault.Wrap(err, fctx.With(ctx))
		}
	case err != nil:
		return false, fault.Wrap(err, fctx.With(ctx))
	default:
		if now.Sub(existing.ViewedAt) < window {
			return false, nil
		}
		if err := tx.ListingView.UpdateOne(existing).SetViewedAt(now).Exec(ctx); err != nil {
			return false, fault.Wrap(err, fctx.With(ctx))
		}
	}

	if err := tx.Listing.UpdateOneID(lid).AddViewCount(1).Exec(ctx); err != nil {
		return false, fault.Wrap(err, fctx.With(ctx))
	}

	if err := tx.Commit(); err != nil {
		return false, fault.Wrap(err, fctx.With(ctx))
	}
	return true, nil
}

func (r *Repository) Watchers(ctx context.Context, id listing.ID) ([]account.AccountID, error) {
	rows, err := r.db.ListingFavourite.Query().
		Where(listingfavourite.ListingID(xid.ID(id))).
		Select(listingfavourite.FieldAccountID).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return dt.Map(rows, func(row *ent.ListingFavourite) account.AccountID { return account.AccountID(row.AccountID) }), nil
}

func toXIDs(ids []listing.ID) []xid.ID {
	return dt.Map(ids, func(id listing.ID) xid.ID { return xid.ID(id) })
}
