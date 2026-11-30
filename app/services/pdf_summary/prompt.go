package pdf_summary

import (
	"fmt"
	"strings"
)

const mapInstructions = `Du liest einen Abschnitt eines Dokuments aus einem Forum für Zahnmedizin-Studierende, zum Beispiel eine Altklausur, ein Skript oder ein Gedächtnisprotokoll.

Antworte nur mit JSON nach dem vorgegebenen Schema:
- themen: bis zu 5 fachliche Hauptthemen dieses Abschnitts als kurze Stichworte mit 1 bis 4 Wörtern, in der Sprache des Dokuments. Keine allgemeinen Wörter wie "Einleitung", "Fragen" oder "Inhalt".
- loesungen_enthalten: true nur, wenn in diesem Abschnitt Antworten oder Lösungen zu Fragen stehen, zum Beispiel markierte richtige Antworten oder Musterlösungen. Sonst false.
- dozent: Name einer Dozentin oder eines Dozenten, nur wenn er wörtlich im Text steht. Sonst "".
- uni: Name der Universität oder Klinik, nur wenn er wörtlich im Text steht. Sonst "".

Erfinde nichts. Nutze nur, was im Abschnitt steht.`

const reduceInstructions = `Du erstellst eine Übersicht zu einem Dokument aus einem Forum für Zahnmedizin-Studierende. Sie hilft beim Entscheiden, ob sich das Lesen lohnt.

Du bekommst den Dateinamen, den Anfang des Dokuments, aus dem Text berechnete Angaben und die Themen aus allen Abschnitten des Dokuments.

Antworte nur mit JSON nach dem vorgegebenen Schema:
- dokumentart: die passende Art aus der erlaubten Liste. Gedächtnisprotokoll heißt: Studierende haben Prüfungsfragen aus dem Gedächtnis aufgeschrieben.
- fach: das Fach, zum Beispiel Prothetik, Zahnerhaltung, Kieferorthopädie, Chirurgie, Parodontologie, Kinderzahnheilkunde, Anatomie, Physiologie, Biochemie, Histologie, Werkstoffkunde, Pharmakologie, Pathologie oder Radiologie. "" wenn es nicht erkennbar ist.
- kurzbeschreibung: 2 bis 3 vollständige Sätze in der Sprache des Dokuments. Sage, was für ein Dokument es ist und was es abdeckt. Keine Aufzählung, keine Wiederholung des Dateinamens.
- themen: 3 bis 8 fachliche Hauptthemen als kurze Stichworte, die wichtigsten zuerst. Nutze die Themenliste aus den Abschnitten.

Erfinde nichts. Nutze nur, was in den Angaben steht.`

type chunkNotes struct {
	Topics     []string `json:"themen" jsonschema:"description=Bis zu 5 fachliche Hauptthemen dieses Abschnitts"`
	Solutions  bool     `json:"loesungen_enthalten" jsonschema:"description=Ob dieser Abschnitt Antworten oder Lösungen enthält"`
	Lecturer   string   `json:"dozent" jsonschema:"description=Wörtlich genannter Name einer Dozentin oder eines Dozenten oder leer"`
	University string   `json:"uni" jsonschema:"description=Wörtlich genannte Universität oder Klinik oder leer"`
}

type overview struct {
	DocType     string   `json:"dokumentart" jsonschema:"enum=Altklausur,enum=Testat/Kolloquium,enum=Gedächtnisprotokoll,enum=Skript/Vorlesung,enum=Zusammenfassung/Lernzettel,enum=Praktikum/Anleitung,enum=Sonstiges"`
	Subject     string   `json:"fach" jsonschema:"description=Fach des Dokuments oder leer"`
	Description string   `json:"kurzbeschreibung" jsonschema:"description=2 bis 3 Sätze über das Dokument"`
	Topics      []string `json:"themen" jsonschema:"description=3 bis 8 fachliche Hauptthemen"`
}

const (
	openingChars = 2500
	promptTopics = 40
)

func mapPrompt(name string, i, n int, chunk string) string {
	return fmt.Sprintf("Datei: %s\nAbschnitt %d von %d:\n\n%s", name, i+1, n, chunk)
}

func reducePrompt(name, text string, f facts, topics []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Datei: %s\n\nAus dem Text berechnet:\n", name)
	if f.pages > 0 {
		fmt.Fprintf(&b, "- Seitenanzahl: %d\n", f.pages)
	}
	if f.docType != "" {
		fmt.Fprintf(&b, "- vermutete Dokumentart: %s\n", f.docType)
	}
	if f.semester != "" {
		fmt.Fprintf(&b, "- Semester: %s\n", f.semester)
	}
	if f.questions > 0 {
		fmt.Fprintf(&b, "- Zeilen, die wie Fragen oder Aufgaben aussehen: %d\n", f.questions)
	}

	fmt.Fprintf(&b, "\nAnfang des Dokuments:\n%s\n", firstRunes(strings.TrimSpace(text), openingChars))

	if len(topics) > promptTopics {
		topics = topics[:promptTopics]
	}
	if len(topics) > 0 {
		b.WriteString("\nThemen aus allen Abschnitten, häufigste zuerst:\n")
		for _, t := range topics {
			fmt.Fprintf(&b, "- %s\n", t)
		}
	}
	return b.String()
}
