# Funktionen und Bauphasen

## Funktionen

**Konto:** Registrierung (vorerst nur ein Konto), Login, Logout.

**Parfüm anlegen:** Suchen, Treffer wählen, prüfen, ergänzen, speichern, oder alles selbst eintragen. Die Treffer stehen auf einer eigenen Suchseite, sortierbar nach Name oder Marke und auf „nur mit Noten“ einschränkbar. Ablauf in [datenquellen.md](datenquellen.md).

**Pro Parfüm:**
- Name, Marke, Konzentration, Jahr
- Kopf-, Herz- und Basisnoten, oder eine Liste ohne Aufteilung
- Duftrichtungen (13 Richtungen: zitrisch-frisch, aquatisch, grün-aromatisch, blumig, fruchtig, würzig, orientalisch/Amber, holzig, süß/Gourmand, ledrig, rauchig, Oud, pudrig/Moschus), Jahreszeiten, Tag/Abend, Anlässe, eigene Notiz, Link
- Sillage und Haltbarkeit jeweils **angegeben** und **bei mir** (5 Stufen oder „noch offen“). „Angegeben“ kommt von Fragella oder wird von Hand eingetragen
- Gefallen (1 bis 5)
- Dupe von: Name und Marke des Originals (freiwillig), siehe [design.md](design.md)
- Hauptrichtung: bestimmt die Farbe des Dufts
- Bilder zu rund 200 verbreiteten Noten (frei lizenziert, im Programm enthalten); jede Note führt per Tipp zu ihrer Parfumo-Duftnote, unbekannte Namen zur Wikipedia-Suche
- Titelbild aus der Datenquelle (nur Fragella) und eigene Fotos (schon beim Anlegen oder später auf der Detailseite; das Titelbild ist wählbar)

**Inventur:** Der Nutzer hat noch keine Bestandsliste, sie entsteht in der App.
- Art (Flakon, Probe, Abfüllung), ml, Füllstand (voll, halb, fast leer, leer) oder genauer Rest in ml. Aus dem ml-Rest folgt die Stufe, ein Tipp auf eine Stufe löscht den ml-Wert. Grenzen: 0 → leer, Rest <= 20% → fast leer, Rest <= 75% → halb, sonst voll
- Zahlen oben: gesamt (ohne leere), pro Duftrichtung, fast leer
- Suche nach Name, Marke, Note. Filter nach Richtung und Füllstand, Sortierung nach Name, Marke, Neu, Gefallen oder Bestand
- Proben, Abfüllungen und fast leere Flaschen stehen dezent direkt auf der Kachel

**Layering (Kombis aus zwei Parfüms):**
- Eigene Seite `/layering` zum Erkunden von Duftpaaren, Vorschlagen von Partnern und Speichern von getesteten Kombinationen
- Bewertbar (1 bis 5), eigene Notiz, Anlässe und Jahreszeiten
- Symmetrisch: (A, B) entspricht (B, A). Einzigartigkeit wird über Datenbank-Index garantiert
- Analyse & Sprühreihenfolge: Das schwerere Parfüm wird zuerst gesprüht (nach Haltbarkeit, Sillage, Konzentration). Warnung bei zwei schweren Düften (Sillage >= 4)
- Partner-Vorschläge pro Parfüm anhand verwandter Duftrichtungen, gemeinsamer Basisnoten/Noten sowie Boni für unkomplizierte Düfte und Favoriten
- Detailseite: Zeigt getestete Kombis und Vorschläge mit Sprühreihenfolge; beim Löschen Hinweis auf verknüpfte Kombis
- Auf der Startseite: „Als Kombi“ schlägt passende Favoriten-Kombis (Bewertung >= 4) für Anlass und Jahreszeit vor

**Was trage ich?** (Startseite): Anlass wählen (Vorauswahl „Allrounder“), optional Tag/Abend und Duftrichtung. Die Jahreszeit folgt automatisch dem Datum (Frühling ab März, Sommer ab Juni, Herbst ab September, Winter ab Dezember).

Anlässe: Allrounder (Standard), Uni/Arbeit, Alltag, Date, Ausgehen, Sport, festlich.

**Kaufcheck:** Eigener Menüpunkt und eigene Seite `/purchase`, getrennt vom Anlegen. Ein möglicher Kauf wird zuerst kostenlos bei Scento gesucht. Nur ohne exakten Treffer mit abrufbaren Details oder bei einem Scento-Ausfall bietet die Seite eine ausdrücklich auszulöste Fragella-Suche an. Für den gewählten Kandidaten prüft die App eine fehlende Anlass-Abdeckung und Ähnlichkeit bei Noten, Duftrichtungen, Jahreszeiten und Anlässen. Die direkte Einschätzung sagt „Kauf ist eher sinnvoll“, „Kauf ist eher nicht nötig“ oder bleibt nachvollziehbar offen. Exakt gleiche oder sehr ähnliche leere Einträge führen zu einem Nachkauf-Hinweis. Das Urteil nennt seine Gründe und verlinkt bis zu drei ähnliche eigene Düfte. Kandidaten werden nicht gespeichert. Regeln und Gewichte stehen im [Kaufcheck-Plan](superpowers/plans/2026-11-28-kaufcheck.md).

## Regeln der Empfehlung

| Trifft zu | Punkte |
|---|---|
| Allrounder (kein Anlass gewählt): je angehakter Anlass beim Parfüm | +1 |
| Anlass beim Parfüm angehakt | +3 |
| Gewünschte Duftrichtung | +3 |
| Jahreszeit | +2 |
| Tag oder Abend wie gewählt | +1 |
| Uni/Arbeit: Sillage 1 bis 3 | +1 |
| Date: Sillage 3 | +1 |
| Date: Haltbarkeit 4 oder 5 | +1 |
| Ausgehen: Sillage 4 oder 5 | +1 |
| Ausgehen: Haltbarkeit 4 oder 5 | +1 |
| Sport: Sillage 1 oder 2 | +1 |
| Favorit (Gefallen 5), wenn sonst schon mindestens 1 Punkt | +1 |

- Beim Allrounder geben Sillage und Haltbarkeit keine Punkte; auch Düfte mit 0 Punkten werden vorgeschlagen
- Für Sillage und Haltbarkeit zählt „bei mir“, sonst „angegeben“. Fehlt beides, gibt es 0 Punkte
- Leere Flaschen fallen raus
- Gleichstand: höheres „Gefallen“ zuerst (ohne Angabe zuletzt), dann täglicher Wechsel (damit die ganze Sammlung drankommt, mit „Andere mischen“ ab vier passenden Düften), sonst Name
- Gezeigt werden die besten drei mit mehr als 0 Punkten, mit Bild, Duftverlauf und den **Gründen** („Passt: Date, Herbst, hält lang“)
- Gibt es die gewünschte Richtung in der Sammlung nicht, steht das über den anderen Vorschlägen
- Hat kein Parfüm Punkte, sagt die Seite das

## Bauphasen

Eine Phase nach der anderen. Jede endet mit grünem `make check`.

| Nr. | Inhalt | Fertig, wenn |
|---|---|---|
| 0 | Prüfen, siehe unten | Ergebnisse stehen in der Doku |
| 1 | Projektgerüst: `git init`, `.gitignore`, Makefile, `go.mod`, shadcn-templ, Tailwind, Layout, Design-Tokens, Sicherheits-Header | Eine Beispielseite mit Komponenten läuft ohne CSP-Fehler in der Konsole |
| 2 | Datenbank, Registrierung, Login, Sitzungen, Rate Limits, `set-password` | Sicherheitstests zu Konto, Sperre und `Origin` sind grün |
| 3 | Erster Deploy: systemd, `ufw`, `backup`, Wiederherstellung | Login am Handy geht, Backup in einem Testordner wiederhergestellt |
| 4 | Parfüm von Hand anlegen, ändern, löschen, ansehen mit Duftverlauf und Vergleich. Fotos, Schriften | Parfüm mit Foto vom Handy angelegt, Konto-Trennung getestet |
| 5 | Inventur mit Zahlen, Suche, Filtern, Füllstand | Bei 375 px gut bedienbar, auch leer und ohne Treffer |
| 6 | Duftdaten: Scento und Fragella, Titelbild | Treffer, keine Treffer, keine Details, Kontingent leer, Ausfall und fehlender Key getestet |
| 7 | Was trage ich? | Jede Regel hat einen Test, jede Anzeige-Situation wurde ausprobiert |
| 8 | Abschluss: Security- und UX-Prüfung, README | Befunde behoben oder dem Nutzer genannt |
| 9 | Design v2, Regler und Zeitstrahl, Notenbilder, Dupes ([Plan](superpowers/plans/2026-11-26-design-v2.md)) | Bei 1280 und 375 px vom Nutzer abgenommen |
| 10 | Design v3: Hintergrund, Pyramide, Richtungskreise, ml-Rest, Allrounder ([Plan](superpowers/plans/2026-11-27-design-v3.md)) | An den Haltepunkten bei 1280 und 375 px abgenommen |
| 11 | Layering: Kombis aus zwei Parfüms, Regeln, Empfehlungen, Partner-Vorschläge, Detail-Verknüpfung ([Plan](superpowers/plans/2026-11-27-layering.md)) | Alle Regeln getestet, Symmetrie geprüft, bei 375 px bedienbar |
| 12 | Einstellungen: System/Hell/Dunkel und verschlüsselter Fragella-Schlüssel pro Konto | Alle drei Modi bei 375 und 1280 px geprüft, Schlüsselwechsel ohne Neustart getestet |
| 13 | Kaufcheck als eigener Bereich: Scento zuerst, bewusster Fragella-Rückfall, Anlass-Lücken und Duftähnlichkeit ([Plan](superpowers/plans/2026-11-28-kaufcheck.md)) | Alle Regeln und Quellwechsel getestet, bei 375 und 1280 px hell und dunkel geprüft |
| 14 | Kaufcheck kompakter; 200 freie Notenbilder mit Aliasen, Richtungszuordnung und Nachweisen | Mindestens 200 Bilder, jede bekannte Note mit Bild und Credit, Kontaktbögen geprüft, `make check` grün |

Nach Phase 4 kann der Nutzer schon eintragen. Wer vor allem schnell die Inventur füllen will, kann Phase 6 mit Zustimmung des Nutzers vor Phase 5 ziehen.

## Phase 0: prüfen, bevor gebaut wird

1. **Pi:** `uname -m`, freier RAM und Speicher, freier Port, Name des VPN-Interfaces. Nur lesende Befehle, vorher fragen
2. **shadcn-templ v2:** in einem Wegwerf-Ordner eine Seite mit Button, Toggle Group, Native Select, Radio Group, Alert Dialog und Toast bauen. Laufen sie mit der CSP aus der Architektur? Auf Konsolenfehler achten, auch durch Icons als `data:`-Adresse in Formularelementen. Stimmen die Befehle aus [architektur.md](architektur.md)? Braucht wirklich nichts Node?
3. **Fragella:** Den Nutzer fragen, ob er einen Gratis-Key anlegen will. Wenn ja: **eine** Suche (z. B. Chanel) und die Antwort mit der Doku vergleichen: Feldnamen, Skalenwörter, Bildadresse. Antwort als Testdatei ablegen, ohne Key. Auch den Hinweis zu den Bildrechten nennen
4. **Scento:** ein paar Parfüms des Nutzers suchen

Ohne Fragella-Key wird trotzdem gebaut. Dann gibt es kein Titelbild aus dem Netz und keine automatischen Werte für Sillage und Haltbarkeit.

### Ergebnis (26.11.2026)

1. **Pi** (am 27.11.2026 vor Phase 3 nachgeholt): `armv7l`, Raspbian 13, genug RAM und Speicher, der vorgesehene Port war frei, das VPN-Interface heißt `wg0`. Zusätzlich läuft Tailscale. Der Memory-cgroup-Controller fehlt, deshalb wirkt `MemoryMax` nicht.
2. **shadcn-templ v2:** läuft ohne Node. Icons sind Inline-SVG, keine `data:`-Adressen. Die Komponenten setzen aber Inline-`style`-Attribute, deshalb braucht die CSP `style-src-attr 'unsafe-inline'` (siehe [architektur.md](architektur.md), Abschnitt 6). Korrektur der Befehle: `add` ohne `--path`, stattdessen `aliases.components` setzen.
3. **Fragella:** noch kein Key, wird nachgereicht. Bis dahin wird ohne gebaut (Scento + Handeingabe).
4. **Scento:** funktioniert wie dokumentiert, inklusive der Ungenauigkeit („Bleu de Chanel“ → Layton zuerst) und dem `page → /brand/…`-Fall ohne Details.

## Später

Wunschliste, Link einfügen, Trage-Tagebuch, mehrere Nutzer, ähnliche Düfte, Wetter, HTTPS mit Offline-Modus. Wie sie andocken: [architektur.md](architektur.md), Abschnitt 8.
