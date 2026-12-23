# Designänderungen vom 23.12.2026

Diese Notiz hält fest, was sich am Aussehen geändert hat, warum, und wie man es
zurücknimmt. Anlass war ein Fehler im Gedankenprotokoll. Die Korrektur an der
Wurzel hat auch andere Seiten verändert. Ob das überall gewünscht ist, ist offen.

## Was war der Auslöser?

Die Leiste mit „Abgeben“ im Gedankenprotokoll blieb beim Scrollen nicht am
unteren Rand. Ursache: Der Layout-Baustein `LStack` gab Stilangaben nicht an die
CSS-Erzeugung weiter. In `web/panda.config.ts` stand die Zeile `// ...props,`
auskommentiert, seit Commit `3d4e10717` vom 21.06.2026 (ursprüngliches Projekt).
Ob das Absicht war, ist nicht dokumentiert.

Eine Stilangabe an `LStack` wirkte trotzdem, wenn dieselbe Angabe zufällig an
anderer Stelle der App vorkam. Es fehlten deshalb nur rund 40 CSS-Regeln.

## War das notwendig?

- **Für die Abgabeleiste: nein.** Sie wurde vorher eigenständig repariert
  (`e346d785a`, dort `VStack` statt `LStack`) und bleibt auch dann heil, wenn die
  Änderung an `LStack` zurückgenommen wird.
- **Für alles in der Tabelle: Geschmackssache.** Die Angaben standen so im Code,
  waren aber teils nie sichtbar. Das bisherige Aussehen war also das gewohnte.

## Was sieht anders aus? (Commit `6d08c22b8`)

| Wo | Vorher | Jetzt | Stelle |
| --- | --- | --- | --- |
| Inserat, Desktop | Preis und Infos scrollen weg | bleiben unter der Kopfzeile stehen | `ListingScreen.tsx` |
| Inserat erstellen, Desktop | Vorschau scrollt weg | bleibt unter der Kopfzeile stehen | `ListingFormScreen.tsx` |
| Inserat löschen | Bestätigung mit grauem Rahmen | rot hinterlegt, roter Rahmen | `ListingOwnerPanel.tsx` |
| Flohmarkt, Desktop | Suchleiste rutscht halb unter die Kopfzeile, Reiter verschwinden | Reiter und Suche bleiben ganz sichtbar, brauchen beim Scrollen mehr Höhe | `MarketplaceIndexScreen.tsx` |
| Flohmarkt | größerer Abstand über den Inseraten | Inserate rücken etwas nach oben, weicher Übergang unter der Leiste | `MarketplaceIndexScreen.tsx` |
| Umfragekarte | Rahmen ändert sich beim Darüberfahren nicht | Rahmen wird heller | `ExamSurveyThreadCard.tsx` |
| Umfragekarte, schmal | mehr Innenabstand | etwas weniger Innenabstand | `ExamSurveyThreadCard.tsx` |
| Beitrag und Antwort schreiben | Textfeld etwas niedriger | wenige Pixel höher | `ContentComposerRich.tsx` |
| Gedankenprotokoll, Desktop | kleinerer Abstand zwischen den Abschnitten | größerer Abstand | `ExamProtocolForm.tsx` |

Im Code ebenfalls betroffen, aber nicht als Bild verglichen: „Zuletzt angesehen“
im Flohmarkt, Ladeplatzhalter, Listen aus Karten (`rich-card.tsx`), der untere
Abstand auf der Beitragsseite und der Markdown-Editor.

Verglichen wurden Startseite, Beitrag, Kategorie, Flohmarkt und Gedankenprotokoll
auf Desktop und Handy, nur im dunklen Design.

## Zurücknehmen

**Alles auf einmal:**

```bash
git revert 6d08c22b8
```

Danach muss das Image neu gebaut werden. Die Abgabeleiste ist davon nicht
betroffen. Nicht getestet ist, wie sich die Browsertests danach verhalten.

**Nur einzelne Punkte:** `LStack` so lassen und an der genannten Stelle die
Angabe entfernen, zum Beispiel `position` und `top` in `ListingScreen.tsx`, damit
die Infos wieder mitscrollen.

## Verhalten, kein Design (Commits `da50773a9`, `95ce0e6be`)

Der Hinweis „Jetzt neu: Flohmarkt“ wartet, solange ein Menü oder Dialog offen
ist. Vorher verdeckte er am Handy die Menüeinträge. Das ist ein echter
Bedienfehler gewesen und sollte bleiben. Sein Aussehen ist unverändert.
