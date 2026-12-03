package exam_protocol

import (
	"github.com/Southclaws/storyden/app/resources/account"
)

type AccountSet map[account.AccountID]struct{}

type ParticipationInput struct {
	Closed  bool
	Live    AccountSet
	Authors AccountSet
	Members map[account.AccountID]Member
}

func ResolveParticipants(in ParticipationInput) map[account.AccountID]Source {
	out := map[account.AccountID]Source{}

	if in.Closed {
		for id, m := range in.Members {
			if m.Frozen {
				out[id] = SourceFrozen
			}
		}
	} else {
		for id := range in.Live {
			out[id] = SourceAccess
		}
		for id := range in.Authors {
			if _, ok := out[id]; !ok {
				out[id] = SourceAuthor
			}
		}
	}

	for id, m := range in.Members {
		switch m.Inclusion {
		case InclusionIncluded:
			if _, ok := out[id]; !ok {
				out[id] = SourceIncluded
			}
		case InclusionExcluded:
			delete(out, id)
		}
	}

	return out
}

type Completion struct {
	Statuses map[string]SubjectStatus
	Done     int
	Total    int
}

func (c Completion) Complete() bool { return c.Total > 0 && c.Done == c.Total }

func ComputeCompletion(subjects []Subject, protocols []*Protocol, member Member) Completion {
	byID := map[string]*Protocol{}
	for _, p := range protocols {
		byID[p.SubjectID] = p
	}

	c := Completion{Statuses: map[string]SubjectStatus{}, Total: len(subjects)}
	for _, s := range subjects {
		status := SubjectStatusOpen
		if p, ok := byID[s.ID]; ok {
			status = p.Status()
		}
		if status != SubjectStatusSubmitted && member.IsExempt(s.ID) {
			status = SubjectStatusExempt
		}
		if status == SubjectStatusSubmitted || status == SubjectStatusExempt {
			c.Done++
		}
		c.Statuses[s.ID] = status
	}

	return c
}
