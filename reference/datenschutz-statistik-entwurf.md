# Entwurf: Abschnitt „Statistik“ für die Datenschutzerklärung

Stand: 22. Dezember 2026. Noch nicht veröffentlicht und nicht rechtlich geprüft.
Der Text beschreibt, was das Forum mit den Standardeinstellungen erfasst.

---

## Statistik zur Nutzung des Forums

### Worum es geht

Wir werten aus, wie das Forum genutzt wird. So sehen wir, welche Inhalte helfen, wonach vergeblich gesucht wird und ob die Technik zuverlässig läuft. Die Auswertung läuft auf unserem eigenen Server. Wir geben die Daten nicht an Analyse- oder Werbedienste weiter, setzen dafür keine Cookies und speichern dafür nichts auf deinem Gerät.

### Was wir ohne Namen erfassen

Bei Gästen und Mitgliedern erfassen wir:

- aufgerufene Seiten, Themen, Kategorien, Wiki-Seiten und Inserate sowie die Verweildauer
- die Seite, von der du innerhalb des Forums kommst, und die Adresse der Website, die dich zu uns geführt hat (nur der Name der Website, nicht die genaue Seite)
- angeklickte Links zu anderen Websites (ebenfalls nur der Name der Website)
- angesehene und heruntergeladene Dateien
- Suchbegriffe und die Zahl der Treffer. Eingaben, die wie eine E-Mail-Adresse, Telefon- oder Matrikelnummer aussehen, blenden wir aus.
- Geräteart, Browser, Betriebssystem und ob du das Forum als App nutzt
- Ladezeiten und nicht gefundene Seiten
- ob ein Gast oder ein Mitglied die Seite aufgerufen hat, bei Mitgliedern auch das Fachsemester, sofern mindestens fünf Mitglieder in diesem Semester sind

Diese Einträge enthalten weder deinen Namen noch dein Konto noch deine IP-Adresse und sind nur auf die Stunde genau. Außerdem zählen wir ohne Bezug zu Personen, wie oft Anmeldungen gelingen oder scheitern, wie viele Benachrichtigungen verschickt und gelesen werden und wie oft KI-Funktionen genutzt werden.

Um gleichzeitige Besuche von Gästen auseinanderzuhalten, verwenden wir IP-Adresse und Browserkennung kurzzeitig im Arbeitsspeicher. Für die Statistik speichern wir sie nicht. Bei Mitgliedern merken wir uns im Arbeitsspeicher bis zum Ende des Tages, welche Seiten sie schon geöffnet haben, damit wir sie nicht doppelt zählen.

### Was wir zu deinem Konto speichern

Wenn du angemeldet bist, speichern wir für jeden Tag, an dem du da bist:

- wann du zuerst und zuletzt da warst
- wie lange du aktiv warst
- die Zahl deiner Besuche und Seitenaufrufe
- Geräteart, Browser und Betriebssystem

Welche Seiten du liest, wonach du suchst und was du herunterlädst, speichern wir in der Statistik nicht zu deinem Konto.

Für die Auswertung nutzen wir außerdem Angaben, die im Forum ohnehin vorhanden sind, zum Beispiel dein Beitrittsdatum, dein Fachsemester und die Zahl deiner Beiträge. Daraus ergibt sich auch eine Liste von Mitgliedern, die früher aktiv waren und seit mindestens 30 Tagen nicht mehr da waren.

### Wer die Daten sieht

Die Statistik sehen nur die Administration und Personen, denen sie dieses Recht gegeben hat. Auswertungen mit Namen sieht nur die Administration.

### Wie lange wir die Daten speichern

- einzelne Einträge ohne Namen: 90 Tage
- Angaben zu deinem Konto: 400 Tage
- Tagessummen ohne Bezug zu Personen: dauerhaft

Löschst du dein Konto, löschen wir auch die Angaben der Statistik, die damit verknüpft sind.

### Rechtsgrundlage

Rechtsgrundlage ist Art. 6 Abs. 1 Buchst. f DSGVO. Unser berechtigtes Interesse ist es, das Forum zu verbessern, sicher zu betreiben und Fehler zu finden.

### Dein Widerspruchsrecht

Du kannst der Verarbeitung aus Gründen, die sich aus deiner besonderen Situation ergeben, jederzeit widersprechen (Art. 21 DSGVO). Schreib uns dafür an info@zahnmedizin-rgbg.de. Dort kannst du auch Auskunft, Berichtigung oder Löschung verlangen.

---

## Vor der Veröffentlichung klären

1. **Gesamte Datenschutzerklärung:** Im Forum gibt es bisher keine. Dieser Abschnitt deckt nur die Statistik ab. Es fehlen unter anderem Verantwortlicher, Hosting, Registrierung, E-Mail-Versand, Push, KI-Funktionen und die Aufsichtsbehörde.
2. **Widerspruch:** Das Forum kann einzelne Mitglieder noch nicht von der Erfassung ausnehmen. Ein Widerspruch ließe sich derzeit nur umsetzen, indem die Erfassung „Aktivität“ für alle abgeschaltet wird.
3. **Kontolöschung:** Löscht ein Mitglied sein Konto selbst, bleiben Name, Benutzername und E-Mail-Adresse in den Metadaten des Kontos stehen (`original_name`, `original_handle`, `original_email` in `app/services/account/account_deletion/service.go`). Eine Datenschutzerklärung darf deshalb nicht versprechen, dass alles gelöscht wird.
4. **Rechtsgrundlage:** Prüfen lassen, ob das berechtigte Interesse für die Aktivität pro Konto und die Liste inaktiver Mitglieder reicht und ob § 25 TDDDG für Ladezeiten und den App-Modus eine Einwilligung verlangt.
5. **Speicherfristen:** 90 und 400 Tage sind die Standardwerte. Wer sie in den Einstellungen ändert, muss den Text anpassen.
6. **Backups:** Ergänzen, wie lange gelöschte Daten noch in Sicherungen liegen.
