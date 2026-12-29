package profile_stats

import (
	"context"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/services/account/semester"
	"github.com/Southclaws/storyden/internal/ent"
	ent_account "github.com/Southclaws/storyden/internal/ent/account"
	ent_post "github.com/Southclaws/storyden/internal/ent/post"
)

const window = 30 * 24 * time.Hour

type SemesterCount struct {
	Semester int
	Count    int
}

type Stats struct {
	Total      int
	Joined30d  int
	Active30d  int
	BySemester []SemesterCount
}

type Querier struct {
	db *ent.Client
}

func New(db *ent.Client) *Querier {
	return &Querier{db: db}
}

func (q *Querier) Get(ctx context.Context) (*Stats, error) {
	now := time.Now().UTC()
	since := now.Add(-window)

	total, err := q.members().Count(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	joined, err := q.members().Where(ent_account.CreatedAtGTE(since)).Count(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	active, err := q.members().
		Where(ent_account.HasPostsWith(ent_post.CreatedAtGTE(since))).
		Count(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	accounts, err := q.members().Select(ent_account.FieldMetadata).All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	counts := make(map[int]int)
	for _, a := range accounts {
		counts[semester.Bucket(a.Metadata, now)]++
	}

	return &Stats{
		Total:      total,
		Joined30d:  joined,
		Active30d:  active,
		BySemester: semesterCounts(counts),
	}, nil
}

// MemberIDsInSemester covers the same members that Get counts, so a filtered
// member list always agrees with the published numbers.
func (q *Querier) MemberIDsInSemester(ctx context.Context, bucket int) ([]xid.ID, error) {
	return idsInSemester(ctx, q.members(), bucket)
}

// AccountIDsInSemester also covers bots, suspended and deleted accounts.
func (q *Querier) AccountIDsInSemester(ctx context.Context, bucket int) ([]xid.ID, error) {
	return idsInSemester(ctx, q.db.Account.Query(), bucket)
}

func (q *Querier) members() *ent.AccountQuery {
	return q.db.Account.Query().Where(
		ent_account.KindEQ(ent_account.KindHuman),
		ent_account.DeletedAtIsNil(),
		ent_account.Not(ent_account.HandleHasPrefix("deleted-")),
	)
}

func idsInSemester(ctx context.Context, query *ent.AccountQuery, bucket int) ([]xid.ID, error) {
	accounts, err := query.Select(ent_account.FieldID, ent_account.FieldMetadata).All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	now := time.Now().UTC()
	ids := []xid.ID{}
	for _, a := range accounts {
		if semester.Bucket(a.Metadata, now) == bucket {
			ids = append(ids, a.ID)
		}
	}

	return ids, nil
}

func semesterCounts(counts map[int]int) []SemesterCount {
	points := make([]SemesterCount, 0, semester.Max+3)
	points = append(points, SemesterCount{Semester: semester.Unknown, Count: counts[semester.Unknown]})
	for s := semester.Min; s <= semester.Max; s++ {
		points = append(points, SemesterCount{Semester: s, Count: counts[s]})
	}
	points = append(points, SemesterCount{Semester: semester.Finished, Count: counts[semester.Finished]})

	return points
}
