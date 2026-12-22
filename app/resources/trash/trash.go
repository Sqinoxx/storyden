package trash

import (
	"time"

	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/profile"
)

const Retention = 30 * 24 * time.Hour

type Item struct {
	ID          xid.ID
	Kind        datagraph.Kind
	Slug        string
	Title       string
	Description string
	ThreadID    opt.Optional[xid.ID]
	Published   bool
	Owner       profile.Ref
	DeletedBy   opt.Optional[profile.Ref]
	DeletedAt   time.Time
}

func (i *Item) ExpiresAt() time.Time { return i.DeletedAt.Add(Retention) }

// Viewer describes whose trash is being accessed. Members only reach their own
// content that they deleted themselves, so nobody can undo a moderator's
// decision. Managers additionally reach what others deleted, except for drafts
// and unlisted content which stays private to its owner.
type Viewer struct {
	AccountID      account.AccountID
	ManagePosts    bool
	ManageLibrary  bool
	ManageListings bool

	// HiddenCategories are withheld from the viewer, including their own posts.
	HiddenCategories []xid.ID
}

type Scope struct {
	// OnlyOwnDeletions hides what other people deleted, even from managers.
	OnlyOwnDeletions bool
}
