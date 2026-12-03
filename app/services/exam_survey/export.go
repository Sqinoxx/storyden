package exam_survey

import (
	"context"
	"sort"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/opt"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"github.com/Southclaws/storyden/app/resources/exam_protocol"
)

type ExportField struct {
	ID    string
	Label string
	Hint  string
	Value string
}

type ExportProtocol struct {
	SubjectID   string
	SubjectName string
	Fields      []ExportField
}

type Export struct {
	Title       string
	Footer      string
	LogoAsset   opt.Optional[string]
	GeneratedAt time.Time
	Protocols   []ExportProtocol
}

func (m *Manager) Export(ctx context.Context, id exam_protocol.SurveyID) (*Export, error) {
	s, _, err := m.managed(ctx, id)
	if err != nil {
		return nil, err
	}

	set, err := m.settings.Get(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	protocols, err := m.repo.ListProtocols(ctx, s.ID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	order := map[string]int{}
	for i, sub := range s.Subjects {
		order[sub.ID] = i
	}

	submitted := []*exam_protocol.Protocol{}
	for _, p := range protocols {
		if _, ok := order[p.SubjectID]; ok && p.SubmittedAt.Ok() {
			submitted = append(submitted, p)
		}
	}

	col := collate.New(language.German, collate.IgnoreCase)
	sort.SliceStable(submitted, func(i, j int) bool {
		a, b := submitted[i], submitted[j]
		if order[a.SubjectID] != order[b.SubjectID] {
			return order[a.SubjectID] < order[b.SubjectID]
		}
		if c := col.CompareString(a.Content.Examiner, b.Content.Examiner); c != 0 {
			return c < 0
		}
		return a.SubmittedAt.OrZero().Before(b.SubmittedAt.OrZero())
	})

	out := &Export{
		Title:       s.Title,
		Footer:      s.Footer,
		LogoAsset:   set.ExamLogoAsset(),
		GeneratedAt: time.Now(),
		Protocols:   make([]ExportProtocol, 0, len(submitted)),
	}

	for _, p := range submitted {
		ep := ExportProtocol{
			SubjectID:   p.SubjectID,
			SubjectName: s.Subjects[order[p.SubjectID]].Name,
			Fields:      []ExportField{},
		}
		for _, f := range exam_protocol.Fields {
			value := exam_protocol.FormatValue(p.Content, f)
			if value == "" {
				continue
			}
			ep.Fields = append(ep.Fields, ExportField{ID: f.ID, Label: f.Label, Hint: f.Hint, Value: value})
		}
		out.Protocols = append(out.Protocols, ep)
	}

	return out, nil
}
