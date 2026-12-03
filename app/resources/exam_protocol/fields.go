package exam_protocol

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"golang.org/x/text/unicode/norm"
)

type FieldKind string

const (
	FieldKindText     FieldKind = "text"
	FieldKindMulti    FieldKind = "multi"
	FieldKindTextarea FieldKind = "textarea"
	FieldKindGrade    FieldKind = "grade"
)

const (
	FieldExaminer = "examiner"
	FieldGrade    = "grade"
)

type Field struct {
	ID      string
	Label   string
	Hint    string
	Kind    FieldKind
	Options []string
	MaxLen  int
}

var Fields = []Field{
	{ID: FieldExaminer, Label: "Prüfer:", Kind: FieldKindText, MaxLen: 200},
	{ID: "question_sharing", Label: "Die Fragen werden:", Kind: FieldKindMulti, MaxLen: 500, Options: []string{
		"Nicht weitergegeben", "Mitunter weitergegeben", "Weitergegeben",
	}},
	{ID: "examiner_style", Label: "Der Prüfer:", Kind: FieldKindMulti, MaxLen: 500, Options: []string{
		"unterbricht einen", "Unterbricht einen nicht", "Hilft schon mal weiter", "Fragt reihum/nacheinander", "Fragt alles auf einmal",
	}},
	{ID: "question_difficulty", Label: "Die Fragen sind:", Kind: FieldKindMulti, MaxLen: 500, Options: []string{
		"Leicht", "Angemessen", "Schwer", "Sehr schwer", "Oberflächlich",
	}},
	{ID: "grading", Label: "Die Benotung ist:", Kind: FieldKindMulti, MaxLen: 500, Options: []string{
		"Gerecht", "Großzügig", "Ungerecht",
	}},
	{ID: "atmosphere", Label: "Ich empfand die Prüfungssituation als:", Kind: FieldKindMulti, MaxLen: 500, Options: []string{
		"Angenehm", "Ruhig", "Verwirrend", "Unangenehm", "Hektisch",
	}},
	{ID: "examiner_quirks", Label: "Eigenarten des Prüfers:", Kind: FieldKindTextarea, MaxLen: 10000},
	{ID: "general_advice", Label: "Allgemeine Ratschläge:", Kind: FieldKindTextarea, MaxLen: 10000},
	{ID: "study_tips", Label: "Lerntipp:", Hint: "(Literatur, Skripte etc.)", Kind: FieldKindTextarea, MaxLen: 10000},
	{ID: FieldGrade, Label: "Note:", Kind: FieldKindGrade},
	{ID: "questions", Label: "Fragen:", Kind: FieldKindTextarea, MaxLen: 50000},
}

func FieldByID(id string) (Field, bool) {
	i := slices.IndexFunc(Fields, func(f Field) bool { return f.ID == id })
	if i < 0 {
		return Field{}, false
	}
	return Fields[i], true
}

func IsField(id string) bool {
	_, ok := FieldByID(id)
	return ok
}

func clean(s string) string {
	return strings.TrimSpace(norm.NFC.String(strings.ReplaceAll(s, "\r\n", "\n")))
}

func Normalize(c Content) Content {
	out := Content{
		Examiner: strings.Join(strings.Fields(clean(c.Examiner)), " "),
		Answers:  map[string]Answer{},
		Grade:    c.Grade,
	}

	for id, a := range c.Answers {
		f, ok := FieldByID(id)
		if !ok {
			out.Answers[id] = a
			continue
		}

		switch f.Kind {
		case FieldKindMulti:
			values := []string{}
			for _, opt := range f.Options {
				if slices.Contains(a.Values, opt) {
					values = append(values, opt)
				}
			}
			for _, v := range a.Values {
				if !slices.Contains(f.Options, v) {
					values = append(values, v)
				}
			}
			other := clean(a.Other)
			if len(values) == 0 && other == "" {
				continue
			}
			out.Answers[id] = Answer{Values: values, Other: other}

		case FieldKindTextarea:
			text := clean(a.Text)
			if text == "" {
				continue
			}
			out.Answers[id] = Answer{Text: text}
		}
	}

	return out
}

func Check(c Content) error {
	if len([]rune(c.Examiner)) > 200 {
		return invalid("Der Prüfername ist zu lang.")
	}

	if g, ok := c.Grade.Get(); ok && (g < 1 || g > 5) {
		return invalid("Die Note muss zwischen 1 und 5 liegen.")
	}

	for id, a := range c.Answers {
		f, ok := FieldByID(id)
		if !ok || f.Kind == FieldKindText || f.Kind == FieldKindGrade {
			return invalid(fmt.Sprintf("Unbekanntes Feld: %s", id))
		}

		switch f.Kind {
		case FieldKindMulti:
			for _, v := range a.Values {
				if !slices.Contains(f.Options, v) {
					return invalid(fmt.Sprintf("Ungültige Auswahl für %q: %s", f.Label, v))
				}
			}
			if len([]rune(a.Other)) > f.MaxLen {
				return invalid(fmt.Sprintf("%q ist zu lang.", f.Label))
			}
		case FieldKindTextarea:
			if len([]rune(a.Text)) > f.MaxLen {
				return invalid(fmt.Sprintf("%q ist zu lang.", f.Label))
			}
		}
	}

	return nil
}

func Missing(c Content, required func(id string) bool) []Field {
	missing := []Field{}
	for _, f := range Fields {
		if !required(f.ID) {
			continue
		}
		if !IsFilled(c, f) {
			missing = append(missing, f)
		}
	}
	return missing
}

func IsFilled(c Content, f Field) bool {
	switch f.Kind {
	case FieldKindText:
		return c.Examiner != ""
	case FieldKindGrade:
		return c.Grade.Ok()
	case FieldKindMulti:
		a := c.Answers[f.ID]
		return len(a.Values) > 0 || a.Other != ""
	default:
		return c.Answers[f.ID].Text != ""
	}
}

func FormatValue(c Content, f Field) string {
	switch f.Kind {
	case FieldKindText:
		return c.Examiner
	case FieldKindGrade:
		if g, ok := c.Grade.Get(); ok {
			return fmt.Sprint(g)
		}
		return ""
	case FieldKindMulti:
		a := c.Answers[f.ID]
		parts := append([]string{}, a.Values...)
		if a.Other != "" {
			parts = append(parts, a.Other)
		}
		return strings.Join(parts, ", ")
	default:
		return c.Answers[f.ID].Text
	}
}

func invalid(msg string) error {
	return fault.Wrap(fault.New(msg), ftag.With(ftag.InvalidArgument), fmsg.WithDesc("invalid protocol", msg))
}
