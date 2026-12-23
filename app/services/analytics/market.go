package analytics

import (
	"context"
	"slices"
	"sort"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	"github.com/Southclaws/storyden/app/resources/analytics"
)

const (
	// idleAfter is how long a listing may be ignored before it counts as stuck.
	idleAfter = 14 * 24 * time.Hour

	statusActive   = "active"
	statusReserved = "reserved"
	statusSold     = "sold"
)

type MarketListing struct {
	Key        string
	Title      string
	Path       string
	Category   string
	Status     string
	PriceCents int
	CreatedAt  time.Time
	Views      int
	Favourites int
	Offers     int
}

type MarketCategory struct {
	Category         string
	Created          int
	Sold             int
	Active           int
	MedianPriceCents *float64
	MedianDays       *float64
}

type MarketOutcome struct {
	Created    int
	Viewed     int
	Favourited int
	Offered    int
	Sold       int
}

type MarketReport struct {
	From             string
	To               string
	Active           int
	Reserved         int
	Expired          int
	Sold             int
	SoldCents        int64
	MedianPriceCents *float64
	MedianDays       *float64
	OfferShare       *float64
	Outcome          MarketOutcome
	Categories       []MarketCategory
	Popular          []MarketListing
	Idle             []MarketListing
	IdleCount        int
}

func median(values []float64) *float64 {
	if len(values) == 0 {
		return nil
	}
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	mid := len(sorted) / 2
	out := sorted[mid]
	if len(sorted)%2 == 0 {
		out = (sorted[mid-1] + sorted[mid]) / 2
	}
	return &out
}

func (p period) contains(at time.Time) bool {
	day := analytics.Day(at)
	return day >= p.days[0] && day <= p.days[len(p.days)-1]
}

// bounds are the first moment of the period and the first one after it.
func (p period) bounds() (from, until time.Time) {
	from, _ = parseDay(p.days[0])
	last, _ := parseDay(p.days[len(p.days)-1])
	return from, last.AddDate(0, 0, 1)
}

func (s *Service) Market(ctx context.Context, q ReportQuery, now time.Time) (*MarketReport, error) {
	p, err := s.contentPeriod(ctx, q, now)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	items, err := s.repo.MarketItems(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return marketReport(items, p, now), nil
}

func marketReport(items []analytics.MarketItem, p period, now time.Time) *MarketReport {
	out := &MarketReport{
		From: p.days[0], To: p.days[len(p.days)-1],
		Popular: []MarketListing{}, Idle: []MarketListing{}, Categories: []MarketCategory{},
	}

	type figures struct {
		MarketCategory
		prices, days []float64
	}
	categories := map[string]*figures{}
	var prices, days, shares []float64

	for _, item := range items {
		c := categories[item.Category]
		if c == nil {
			c = &figures{MarketCategory: MarketCategory{Category: item.Category}}
			categories[item.Category] = c
		}

		created := p.contains(item.CreatedAt)
		if created {
			c.Created++
			out.Outcome.add(item)
			for _, amount := range item.Offers {
				if !item.Free {
					shares = append(shares, float64(amount)/float64(item.PriceCents))
				}
			}
			if !item.Free {
				prices = append(prices, float64(item.PriceCents))
				c.prices = append(c.prices, float64(item.PriceCents))
			}
		}

		if item.SoldAt != nil && p.contains(*item.SoldAt) {
			took := max(0, item.SoldAt.Sub(item.CreatedAt).Hours()/24)
			out.Sold++
			out.SoldCents += int64(item.PriceCents)
			days = append(days, took)
			c.Sold++
			c.days = append(c.days, took)
		}

		if item.Deleted {
			continue
		}

		row := marketListing(item)
		if created {
			out.Popular = append(out.Popular, row)
		}

		expired := item.ExpiresAt != nil && !item.ExpiresAt.After(now)
		switch {
		case item.Status == statusSold:
		case expired:
			out.Expired++
		case item.Status == statusReserved:
			out.Reserved++
		default:
			out.Active++
			c.Active++
			if now.Sub(item.CreatedAt) >= idleAfter && item.Favourites == 0 && len(item.Offers) == 0 {
				out.Idle = append(out.Idle, row)
			}
		}
	}

	out.MedianPriceCents, out.MedianDays, out.OfferShare = median(prices), median(days), median(shares)

	for _, c := range categories {
		if c.Created+c.Sold+c.Active == 0 {
			continue
		}
		c.MedianPriceCents, c.MedianDays = median(c.prices), median(c.days)
		out.Categories = append(out.Categories, c.MarketCategory)
	}
	sort.Slice(out.Categories, func(i, j int) bool {
		a, b := out.Categories[i], out.Categories[j]
		if a.Created != b.Created {
			return a.Created > b.Created
		}
		return a.Category < b.Category
	})

	sort.Slice(out.Popular, func(i, j int) bool {
		a, b := out.Popular[i], out.Popular[j]
		if a.Views != b.Views {
			return a.Views > b.Views
		}
		return a.Key < b.Key
	})
	out.Popular = out.Popular[:min(len(out.Popular), listLimit)]

	sort.Slice(out.Idle, func(i, j int) bool { return out.Idle[i].CreatedAt.Before(out.Idle[j].CreatedAt) })
	out.IdleCount = len(out.Idle)
	out.Idle = out.Idle[:min(len(out.Idle), listLimit)]

	return out
}

func (o *MarketOutcome) add(item analytics.MarketItem) {
	o.Created++
	if item.Views > 0 {
		o.Viewed++
	}
	if item.Favourites > 0 {
		o.Favourited++
	}
	if len(item.Offers) > 0 {
		o.Offered++
	}
	if item.SoldAt != nil || item.Status == statusSold {
		o.Sold++
	}
}

func marketListing(item analytics.MarketItem) MarketListing {
	return MarketListing{
		Key:        item.ID.String(),
		Title:      item.Title,
		Path:       "/flohmarkt/" + item.Slug,
		Category:   item.Category,
		Status:     item.Status,
		PriceCents: item.PriceCents,
		CreatedAt:  item.CreatedAt,
		Views:      item.Views,
		Favourites: item.Favourites,
		Offers:     len(item.Offers),
	}
}
