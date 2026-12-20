package listing

import (
	"sort"
	"time"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/mark"
	"github.com/Southclaws/storyden/app/resources/profile"
	"github.com/Southclaws/storyden/internal/ent"
	ent_listing "github.com/Southclaws/storyden/internal/ent/listing"
	"github.com/Southclaws/storyden/internal/ent/predicate"
)

//go:generate go run -mod=mod github.com/Southclaws/enumerator

type priceTypeEnum string

const (
	priceTypeFixed      priceTypeEnum = "fixed"
	priceTypeNegotiable priceTypeEnum = "negotiable"
	priceTypeFree       priceTypeEnum = "free"
)

type conditionEnum string

const (
	conditionNew       conditionEnum = "new"
	conditionLikeNew   conditionEnum = "like_new"
	conditionUsed      conditionEnum = "used"
	conditionDefective conditionEnum = "defective"
)

type statusEnum string

const (
	statusActive   statusEnum = "active"
	statusReserved statusEnum = "reserved"
	statusSold     statusEnum = "sold"
)

const MaxAssets = 10

type ID xid.ID

func (i ID) String() string { return xid.ID(i).String() }

type (
	QueryKey struct{ mark.Queryable }
)

func NewKey(in string) QueryKey { return QueryKey{mark.NewQueryKey(in)} }
func NewID(id ID) QueryKey      { return QueryKey{mark.NewQueryKeyID(xid.ID(id))} }

func (m QueryKey) Predicate() (p predicate.Listing) {
	m.Apply(
		func(i xid.ID) { p = ent_listing.ID(i) },
		func(s string) { p = ent_listing.Slug(s) })
	return
}

type Listing struct {
	ID          ID
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ExpiresAt   time.Time
	Title       string
	Slug        string
	Description string
	PriceCents  int
	PriceType   PriceType
	Category    string
	Condition   Condition
	Status      Status
	Location    opt.Optional[string]
	PriceDrop   opt.Optional[PriceDrop]
	ViewCount   int
	Assets      []*asset.Asset
	Owner       profile.Ref
}

const PriceDropVisibleFor = 10 * 24 * time.Hour

type PriceDrop struct {
	PreviousCents int
	DroppedAt     time.Time
}

func (d PriceDrop) EndsAt() time.Time {
	return d.DroppedAt.Add(PriceDropVisibleFor)
}

func (l *Listing) ActivePriceDrop(now time.Time) opt.Optional[PriceDrop] {
	d, ok := l.PriceDrop.Get()
	if !ok {
		return opt.NewEmpty[PriceDrop]()
	}
	if l.PriceType == PriceTypeFree || l.Status == StatusSold || l.IsExpired(now) {
		return opt.NewEmpty[PriceDrop]()
	}
	if d.PreviousCents <= l.PriceCents || !d.EndsAt().After(now) {
		return opt.NewEmpty[PriceDrop]()
	}
	return opt.New(d)
}

func (l *Listing) IsExpired(now time.Time) bool {
	return !l.ExpiresAt.After(now)
}

func (l *Listing) Mark() string {
	return l.Slug
}

func (l *Listing) GetID() xid.ID                 { return xid.ID(l.ID) }
func (l *Listing) GetKind() datagraph.Kind       { return datagraph.KindListing }
func (l *Listing) GetSlug() string               { return l.Slug }
func (l *Listing) GetName() string               { return l.Title }
func (l *Listing) GetDesc() string               { return l.Description }
func (l *Listing) GetContent() datagraph.Content { return datagraph.Content{} }
func (l *Listing) GetAssets() []*asset.Asset     { return l.Assets }
func (l *Listing) GetProps() map[string]any      { return nil }
func (l *Listing) GetCreated() time.Time         { return l.CreatedAt }
func (l *Listing) GetUpdated() time.Time         { return l.UpdatedAt }

type Offer struct {
	ID          xid.ID
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ListingID   ID
	AmountCents int
	Message     string
	Buyer       profile.Ref
}

func Map(in *ent.Listing) (*Listing, error) {
	ownerEdge, err := in.Edges.OwnerOrErr()
	if err != nil {
		return nil, fault.Wrap(err)
	}

	owner, err := profile.MapRef(ownerEdge)
	if err != nil {
		return nil, fault.Wrap(err)
	}

	priceType, err := NewPriceType(in.PriceType.String())
	if err != nil {
		return nil, fault.Wrap(err)
	}
	condition, err := NewCondition(in.Condition.String())
	if err != nil {
		return nil, fault.Wrap(err)
	}
	status, err := NewStatus(in.Status.String())
	if err != nil {
		return nil, fault.Wrap(err)
	}

	assets := dt.Map(in.Edges.Assets, asset.Map)
	sortAssets(assets, in.AssetOrder)

	var expires time.Time
	if in.ExpiresAt != nil {
		expires = *in.ExpiresAt
	}

	priceDrop := opt.NewEmpty[PriceDrop]()
	if in.PreviousPriceCents != nil && in.PriceDroppedAt != nil {
		priceDrop = opt.New(PriceDrop{PreviousCents: *in.PreviousPriceCents, DroppedAt: *in.PriceDroppedAt})
	}

	return &Listing{
		ID:          ID(in.ID),
		CreatedAt:   in.CreatedAt,
		UpdatedAt:   in.UpdatedAt,
		ExpiresAt:   expires,
		Title:       in.Title,
		Slug:        in.Slug,
		Description: in.Description,
		PriceCents:  in.PriceCents,
		PriceType:   priceType,
		Category:    in.Category,
		Condition:   condition,
		Status:      status,
		Location:    opt.NewPtr(in.Location),
		PriceDrop:   priceDrop,
		ViewCount:   in.ViewCount,
		Assets:      assets,
		Owner:       *owner,
	}, nil
}

func sortAssets(assets []*asset.Asset, order []string) {
	position := make(map[string]int, len(order))
	for i, id := range order {
		position[id] = i
	}
	rank := func(a *asset.Asset) int {
		if i, ok := position[a.ID.String()]; ok {
			return i
		}
		return len(order)
	}
	sort.SliceStable(assets, func(i, j int) bool { return rank(assets[i]) < rank(assets[j]) })
}

func MapOffer(in *ent.ListingOffer) (*Offer, error) {
	buyerEdge, err := in.Edges.BuyerOrErr()
	if err != nil {
		return nil, fault.Wrap(err)
	}

	buyer, err := profile.MapRef(buyerEdge)
	if err != nil {
		return nil, fault.Wrap(err)
	}

	return &Offer{
		ID:          in.ID,
		CreatedAt:   in.CreatedAt,
		UpdatedAt:   in.UpdatedAt,
		ListingID:   ID(in.ListingID),
		AmountCents: in.AmountCents,
		Message:     in.Message,
		Buyer:       *buyer,
	}, nil
}
