package analytics

import (
	"context"
	"mime"
	"strings"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/accessgrant"
	"github.com/Southclaws/storyden/internal/ent/account"
	"github.com/Southclaws/storyden/internal/ent/accountfollow"
	"github.com/Southclaws/storyden/internal/ent/asset"
	"github.com/Southclaws/storyden/internal/ent/auditlog"
	"github.com/Southclaws/storyden/internal/ent/bugreport"
	"github.com/Southclaws/storyden/internal/ent/emailqueue"
	"github.com/Southclaws/storyden/internal/ent/examprotocol"
	"github.com/Southclaws/storyden/internal/ent/invitation"
	"github.com/Southclaws/storyden/internal/ent/likepost"
	"github.com/Southclaws/storyden/internal/ent/listing"
	"github.com/Southclaws/storyden/internal/ent/listingfavourite"
	"github.com/Southclaws/storyden/internal/ent/listingoffer"
	"github.com/Southclaws/storyden/internal/ent/node"
	"github.com/Southclaws/storyden/internal/ent/nodeversion"
	"github.com/Southclaws/storyden/internal/ent/notification"
	"github.com/Southclaws/storyden/internal/ent/post"
	"github.com/Southclaws/storyden/internal/ent/pushsubscription"
	"github.com/Southclaws/storyden/internal/ent/react"
	"github.com/Southclaws/storyden/internal/ent/report"
	"github.com/Southclaws/storyden/internal/ent/role"
	"github.com/Southclaws/storyden/internal/ent/session"
	"github.com/Southclaws/storyden/internal/ent/tag"
)

// deletedPlaceholderHandle is the system account that adopts the posts of
// removed members. It never was a person.
const deletedPlaceholderHandle = "deleted-user"

type Person struct {
	ID        xid.ID
	Bot       bool
	Team      bool
	Deleted   bool
	Metadata  map[string]any
	CreatedAt time.Time
}

func (r *Repository) People(ctx context.Context) ([]Person, error) {
	rows, err := r.db.Account.Query().
		Where(account.HandleNEQ(deletedPlaceholderHandle)).
		Select(
			account.FieldID,
			account.FieldKind,
			account.FieldAdmin,
			account.FieldMetadata,
			account.FieldCreatedAt,
			account.FieldDeletedAt,
		).
		WithRoles(func(rq *ent.RoleQuery) {
			rq.Select(role.FieldID, role.FieldPermissions)
		}).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]Person, len(rows))
	for i, a := range rows {
		team := a.Admin
		for _, r := range a.Edges.Roles {
			for _, p := range r.Permissions {
				if p == rbac.PermissionAdministrator.String() {
					team = true
				}
			}
		}
		out[i] = Person{
			ID:        a.ID,
			Bot:       a.Kind == account.KindBot,
			Team:      team,
			Deleted:   a.DeletedAt != nil,
			Metadata:  a.Metadata,
			CreatedAt: a.CreatedAt,
		}
	}

	return out, nil
}

// Occurrence is one thing that happened according to an existing table.
type Occurrence struct {
	At        time.Time
	AccountID xid.ID
	Label     string
	Category  string
	Size      int64
}

// Source rebuilds a metric from data the forum stores anyway. Keep marks
// tables whose rows get removed although the thing did happen.
type Source struct {
	Metric string
	Keep   bool
	Load   func(ctx context.Context, since time.Time) ([]Occurrence, error)
}

type sourceRow struct {
	CreatedAt time.Time `json:"created_at"`
	AccountID *xid.ID   `json:"account_id"`
}

type scanner interface {
	Scan(ctx context.Context, v any) error
}

func scanRows[T any](ctx context.Context, s scanner, fn func(T) Occurrence) ([]Occurrence, error) {
	var rows []T
	if err := s.Scan(ctx, &rows); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	out := make([]Occurrence, len(rows))
	for i, row := range rows {
		out[i] = fn(row)
	}
	return out, nil
}

func deref[T any](v *T) T {
	var zero T
	if v == nil {
		return zero
	}
	return *v
}

func idString(v *xid.ID) string {
	if v == nil || v.IsNil() {
		return ""
	}
	return v.String()
}

func plain(row sourceRow) Occurrence {
	return Occurrence{At: row.CreatedAt, AccountID: deref(row.AccountID)}
}

func (r *Repository) Sources() []Source {
	return []Source{
		{Metric: "signup", Keep: true, Load: r.signups},
		{Metric: "login", Keep: true, Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			return scanRows(ctx, r.db.Session.Query().
				Where(session.CreatedAtGTE(since)).
				Select(session.FieldCreatedAt, session.FieldAccountID), plain)
		}},
		{Metric: "thread", Load: r.threads},
		{Metric: "reply", Load: r.replies},
		{Metric: "like", Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			return scanRows(ctx, r.db.LikePost.Query().
				Where(likepost.CreatedAtGTE(since)).
				Select(likepost.FieldCreatedAt, likepost.FieldAccountID), plain)
		}},
		{Metric: "react", Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			type row struct {
				CreatedAt time.Time `json:"created_at"`
				AccountID *xid.ID   `json:"account_id"`
				Emoji     string    `json:"emoji"`
			}
			return scanRows(ctx, r.db.React.Query().
				Where(react.CreatedAtGTE(since)).
				Select(react.FieldCreatedAt, react.FieldAccountID, react.FieldEmoji),
				func(v row) Occurrence {
					return Occurrence{At: v.CreatedAt, AccountID: deref(v.AccountID), Label: v.Emoji}
				})
		}},
		{Metric: "upload", Load: r.uploads},
		{Metric: "library_page", Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			return scanRows(ctx, r.db.Node.Query().
				Where(node.CreatedAtGTE(since)).
				Select(node.FieldCreatedAt, node.FieldAccountID), plain)
		}},
		{Metric: "library_edit", Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			type row struct {
				CreatedAt time.Time `json:"created_at"`
				AuthorID  *xid.ID   `json:"author_id"`
			}
			return scanRows(ctx, r.db.NodeVersion.Query().
				Where(nodeversion.CreatedAtGTE(since)).
				Select(nodeversion.FieldCreatedAt, nodeversion.FieldAuthorID),
				func(v row) Occurrence { return Occurrence{At: v.CreatedAt, AccountID: deref(v.AuthorID)} })
		}},
		{Metric: "follow", Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			type row struct {
				CreatedAt time.Time `json:"created_at"`
				Follower  *xid.ID   `json:"follower_account_id"`
			}
			return scanRows(ctx, r.db.AccountFollow.Query().
				Where(accountfollow.CreatedAtGTE(since)).
				Select(accountfollow.FieldCreatedAt, accountfollow.FieldFollowerAccountID),
				func(v row) Occurrence { return Occurrence{At: v.CreatedAt, AccountID: deref(v.Follower)} })
		}},
		{Metric: "invitation", Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			return scanRows(ctx, r.db.Invitation.Query().
				Where(invitation.CreatedAtGTE(since)).
				Select(invitation.FieldCreatedAt),
				func(v sourceRow) Occurrence { return Occurrence{At: v.CreatedAt} })
		}},
		{Metric: "notification", Keep: true, Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			type row struct {
				CreatedAt time.Time `json:"created_at"`
				EventType string    `json:"event_type"`
			}
			return scanRows(ctx, r.db.Notification.Query().
				Where(notification.CreatedAtGTE(since)).
				Select(notification.FieldCreatedAt, notification.FieldEventType),
				func(v row) Occurrence { return Occurrence{At: v.CreatedAt, Label: v.EventType} })
		}},
		{Metric: "push_subscription", Keep: true, Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			return scanRows(ctx, r.db.PushSubscription.Query().
				Where(pushsubscription.CreatedAtGTE(since)).
				Select(pushsubscription.FieldCreatedAt, pushsubscription.FieldAccountID), plain)
		}},
		{Metric: "email", Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			type row struct {
				CreatedAt time.Time `json:"created_at"`
				Status    string    `json:"status"`
			}
			return scanRows(ctx, r.db.EmailQueue.Query().
				Where(emailqueue.CreatedAtGTE(since)).
				Select(emailqueue.FieldCreatedAt, emailqueue.FieldStatus),
				func(v row) Occurrence { return Occurrence{At: v.CreatedAt, Label: v.Status} })
		}},
		{Metric: "report", Keep: true, Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			type row struct {
				CreatedAt  time.Time `json:"created_at"`
				TargetKind string    `json:"target_kind"`
			}
			return scanRows(ctx, r.db.Report.Query().
				Where(report.CreatedAtGTE(since)).
				Select(report.FieldCreatedAt, report.FieldTargetKind),
				func(v row) Occurrence { return Occurrence{At: v.CreatedAt, Label: v.TargetKind} })
		}},
		{Metric: "feedback", Keep: true, Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			type row struct {
				CreatedAt time.Time `json:"created_at"`
				Category  string    `json:"category"`
			}
			return scanRows(ctx, r.db.BugReport.Query().
				Where(bugreport.CreatedAtGTE(since)).
				Select(bugreport.FieldCreatedAt, bugreport.FieldCategory),
				func(v row) Occurrence { return Occurrence{At: v.CreatedAt, Label: v.Category} })
		}},
		{Metric: "moderation", Keep: true, Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			type row struct {
				CreatedAt time.Time `json:"created_at"`
				Type      string    `json:"type"`
			}
			return scanRows(ctx, r.db.AuditLog.Query().
				Where(auditlog.CreatedAtGTE(since)).
				Select(auditlog.FieldCreatedAt, auditlog.FieldType),
				func(v row) Occurrence { return Occurrence{At: v.CreatedAt, Label: v.Type} })
		}},
		{Metric: "access_request", Keep: true, Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			return scanRows(ctx, r.db.AccessGrant.Query().
				Where(accessgrant.CreatedAtGTE(since)).
				Select(accessgrant.FieldCreatedAt, accessgrant.FieldAccountID), plain)
		}},
		{Metric: "exam_protocol", Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			type row struct {
				SubmittedAt time.Time `json:"submitted_at"`
			}
			return scanRows(ctx, r.db.ExamProtocol.Query().
				Where(examprotocol.SubmittedAtNotNil(), examprotocol.SubmittedAtGTE(since)).
				Select(examprotocol.FieldSubmittedAt),
				func(v row) Occurrence { return Occurrence{At: v.SubmittedAt} })
		}},
		{Metric: "listing", Keep: true, Load: r.listings},
		{Metric: "listing_sold", Keep: true, Load: r.listingsSold},
		{Metric: "listing_offer", Keep: true, Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			return scanRows(ctx, r.db.ListingOffer.Query().
				Where(listingoffer.CreatedAtGTE(since)).
				Select(listingoffer.FieldCreatedAt, listingoffer.FieldAccountID), plain)
		}},
		{Metric: "listing_favourite", Keep: true, Load: func(ctx context.Context, since time.Time) ([]Occurrence, error) {
			return scanRows(ctx, r.db.ListingFavourite.Query().
				Where(listingfavourite.CreatedAtGTE(since)).
				Select(listingfavourite.FieldCreatedAt, listingfavourite.FieldAccountID), plain)
		}},
	}
}

func (r *Repository) signups(ctx context.Context, since time.Time) ([]Occurrence, error) {
	type row struct {
		ID        xid.ID    `json:"id"`
		CreatedAt time.Time `json:"created_at"`
	}
	return scanRows(ctx, r.db.Account.Query().
		Where(account.CreatedAtGTE(since), account.HandleNEQ(deletedPlaceholderHandle)).
		Select(account.FieldID, account.FieldCreatedAt),
		func(v row) Occurrence { return Occurrence{At: v.CreatedAt, AccountID: v.ID} })
}

type postRow struct {
	CreatedAt    time.Time `json:"created_at"`
	AccountPosts xid.ID    `json:"account_posts"`
	CategoryID   *xid.ID   `json:"category_id"`
}

func (r *Repository) threads(ctx context.Context, since time.Time) ([]Occurrence, error) {
	return scanRows(ctx, r.db.Post.Query().
		Where(
			post.RootPostIDIsNil(),
			post.DeletedAtIsNil(),
			post.VisibilityNEQ(post.VisibilityDraft),
			post.CreatedAtGTE(since),
		).
		Select(post.FieldCreatedAt, post.FieldAccountPosts, post.FieldCategoryID),
		func(v postRow) Occurrence {
			return Occurrence{At: v.CreatedAt, AccountID: v.AccountPosts, Category: idString(v.CategoryID)}
		})
}

func (r *Repository) replies(ctx context.Context, since time.Time) ([]Occurrence, error) {
	replies, err := r.db.Post.Query().
		Where(
			post.RootPostIDNotNil(),
			post.DeletedAtIsNil(),
			post.CreatedAtGTE(since),
			post.HasRootWith(post.DeletedAtIsNil()),
		).
		Select(post.FieldID, post.FieldCreatedAt, post.FieldAccountPosts, post.FieldRootPostID).
		WithRoot(func(pq *ent.PostQuery) {
			pq.Select(post.FieldID, post.FieldCategoryID)
		}).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]Occurrence, len(replies))
	for i, p := range replies {
		o := Occurrence{At: p.CreatedAt, AccountID: p.AccountPosts}
		if p.Edges.Root != nil {
			o.Category = idString(&p.Edges.Root.CategoryID)
		}
		out[i] = o
	}
	return out, nil
}

func (r *Repository) uploads(ctx context.Context, since time.Time) ([]Occurrence, error) {
	type row struct {
		CreatedAt time.Time `json:"created_at"`
		AccountID *xid.ID   `json:"account_id"`
		MimeType  string    `json:"mime_type"`
		Size      int64     `json:"size"`
	}
	return scanRows(ctx, r.db.Asset.Query().
		Where(asset.CreatedAtGTE(since)).
		Select(asset.FieldCreatedAt, asset.FieldAccountID, asset.FieldMimeType, asset.FieldSize),
		func(v row) Occurrence {
			return Occurrence{At: v.CreatedAt, AccountID: deref(v.AccountID), Label: FileType(v.MimeType), Size: v.Size}
		})
}

// FileType groups MIME types into the handful of kinds an admin thinks in.
func FileType(mimeType string) string {
	t, _, err := mime.ParseMediaType(mimeType)
	if err != nil {
		t = strings.ToLower(strings.TrimSpace(mimeType))
	}

	switch {
	case t == "application/pdf":
		return "pdf"
	case strings.HasPrefix(t, "image/"):
		return "image"
	case strings.HasPrefix(t, "video/"):
		return "video"
	case strings.HasPrefix(t, "audio/"):
		return "audio"
	case strings.Contains(t, "wordprocessing"), strings.Contains(t, "msword"), strings.Contains(t, "opendocument.text"):
		return "document"
	case strings.Contains(t, "presentation"), strings.Contains(t, "powerpoint"):
		return "presentation"
	case strings.Contains(t, "spreadsheet"), strings.Contains(t, "excel"), t == "text/csv":
		return "spreadsheet"
	case strings.Contains(t, "zip"), strings.Contains(t, "compressed"), strings.Contains(t, "x-tar"), strings.Contains(t, "rar"):
		return "archive"
	case strings.HasPrefix(t, "text/"):
		return "text"
	default:
		return "other"
	}
}

func (r *Repository) listings(ctx context.Context, since time.Time) ([]Occurrence, error) {
	type row struct {
		CreatedAt  time.Time `json:"created_at"`
		AccountID  *xid.ID   `json:"account_id"`
		Category   string    `json:"category"`
		PriceCents int64     `json:"price_cents"`
	}
	return scanRows(ctx, r.db.Listing.Query().
		Where(listing.CreatedAtGTE(since)).
		Select(listing.FieldCreatedAt, listing.FieldAccountID, listing.FieldCategory, listing.FieldPriceCents),
		func(v row) Occurrence {
			return Occurrence{At: v.CreatedAt, AccountID: deref(v.AccountID), Label: v.Category, Size: v.PriceCents}
		})
}

func (r *Repository) listingsSold(ctx context.Context, since time.Time) ([]Occurrence, error) {
	type row struct {
		SoldAt     time.Time `json:"sold_at"`
		AccountID  *xid.ID   `json:"account_id"`
		Category   string    `json:"category"`
		PriceCents int64     `json:"price_cents"`
	}
	return scanRows(ctx, r.db.Listing.Query().
		Where(listing.SoldAtNotNil(), listing.SoldAtGTE(since)).
		Select(listing.FieldSoldAt, listing.FieldAccountID, listing.FieldCategory, listing.FieldPriceCents),
		func(v row) Occurrence {
			return Occurrence{At: v.SoldAt, AccountID: deref(v.AccountID), Label: v.Category, Size: v.PriceCents}
		})
}

// Totals are how much of everything exists right now.
func (r *Repository) Totals(ctx context.Context, now time.Time) (map[string]CounterValue, error) {
	out := map[string]CounterValue{}

	counts := map[string]func(context.Context) (int, error){
		"threads": r.db.Post.Query().
			Where(post.RootPostIDIsNil(), post.DeletedAtIsNil(), post.VisibilityNEQ(post.VisibilityDraft)).Count,
		"replies": r.db.Post.Query().
			Where(post.RootPostIDNotNil(), post.DeletedAtIsNil(), post.HasRootWith(post.DeletedAtIsNil())).Count,
		"threads_unanswered": r.db.Post.Query().
			Where(
				post.RootPostIDIsNil(), post.DeletedAtIsNil(), post.VisibilityNEQ(post.VisibilityDraft),
				post.Not(post.HasPostsWith(post.DeletedAtIsNil())),
			).Count,
		"library_pages":      r.db.Node.Query().Count,
		"categories":         r.db.Category.Query().Count,
		"tags":               r.db.Tag.Query().Where(tag.HasPostsWith(post.DeletedAtIsNil())).Count,
		"push_subscriptions": r.db.PushSubscription.Query().Count,
		"sessions": r.db.Session.Query().
			Where(session.RevokedAtIsNil(), session.ExpiresAtGTE(now)).Count,
		"listings_active": r.db.Listing.Query().
			Where(
				listing.DeletedAtIsNil(), listing.StatusEQ(listing.StatusActive),
				listing.Or(listing.ExpiresAtIsNil(), listing.ExpiresAtGT(now)),
			).Count,
		"reports_open":  r.db.Report.Query().Where(report.StatusNEQ("resolved")).Count,
		"access_active": r.db.AccessGrant.Query().Where(accessgrant.StatusEQ(accessgrant.StatusActive)).Count,
	}
	for name, count := range counts {
		n, err := count(ctx)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		out[name] = CounterValue{Count: int64(n)}
	}

	var assets []struct {
		Count int64  `json:"count"`
		Sum   *int64 `json:"sum"`
	}
	err := r.db.Asset.Query().Aggregate(ent.Count(), ent.Sum(asset.FieldSize)).Scan(ctx, &assets)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if len(assets) > 0 {
		out["files"] = CounterValue{Count: assets[0].Count, Sum: deref(assets[0].Sum)}
	}

	return out, nil
}
