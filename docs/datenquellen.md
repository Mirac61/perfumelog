# Duftdaten aus dem Netz

Stand 26.11.2026.

## Taktik

Keine allgemeine Websuche und kein Auslesen von Webseiten, sondern zwei **APIs** mit festen Datenfeldern und das Formular als Rückfall. Für das Anlegen gilt:

1. **Eigene Sammlung:** Gibt es Marke und Name schon, warnen
2. **Fragella**, wenn ein API-Key eingerichtet ist und noch Kontingent da ist: liefert laut Doku am meisten
3. **Scento**, wenn kein Key da ist, das Kontingent leer ist, Fragella ausfällt oder der Nutzer umschaltet
4. **Von Hand:** geht immer

Regeln:
- Gesucht wird **nur beim Absenden**, nie beim Tippen. Mindestens 3 Zeichen
- Alle Anfragen laufen **über den Pi**. So bleibt der Key geheim, die CSP bei `'self'`, und Limits und Timeouts liegen an einer Stelle
- **Nie automatisch den ersten Treffer nehmen.** Die Treffer stehen auf einer eigenen Suchseite mit Name, Marke und je nach Quelle Jahr und Konzentration (Fragella) oder Duftfamilie, so wie Scento sie nennt. Die Quelle steht einmal bei der Anzahl (ohne fremde Bilder)
- Nach der Auswahl wird ein **vorausgefülltes Formular** geöffnet. Gespeichert wird erst, wenn der Nutzer bestätigt
- Pro gespeichertem Parfüm eine Kopie der Daten mit Quelle und Abrufdatum. Kein automatisches Aktualisieren. Eigene Änderungen werden nie überschrieben
- Jede Anfrage: feste Basisadresse, 10 Sekunden Timeout, Antwort auf 1 MB begrenzt, keine Weiterleitung auf andere Hosts
- Antworten sind fremde Eingaben: Längen und Werte prüfen, unbekannte Werte werden „noch offen“

### Kaufcheck

Der eigene Bereich `/purchase` dreht die Quellenreihenfolge bewusst um: **Scento zuerst**, Fragella erst nach einem Klick. Der Rückfall erscheint nur mit eingerichtetem Schlüssel und wenn unter den geladenen Scento-Treffern kein exakter Treffer mit Detail-Reference ist. Auch ein Scento-Ausfall löst keine automatische Fragella-Suche aus. Die Kontingentanzeige wird erst auf einer Treffer- oder Fehlerseite geladen, nicht schon auf der leeren Kaufcheck-Seite.

Der Kaufcheck wählt nie automatisch einen Treffer. Erst das Öffnen eines Treffers lädt bei Scento dessen Details. Fragella liest den bereits bei der Suche gemerkten Draft. Die Regeleinstufung gegen die eigene Sammlung steht im [Kaufcheck-Plan](superpowers/plans/2026-11-28-kaufcheck.md). Kandidaten und externe Bilder werden dabei nicht gespeichert.

## Schnittstelle

```go
type Source interface {
	Search(ctx context.Context, query string) (Results, error)
	Details(ctx context.Context, reference string) (perfume.Draft, error)
}
```

`Results` enthält die Treffer und sagt, warum die Liste unvollständig sein kann. Zwei Umsetzungen: `fragella` und `scento`. Fehlerarten unterscheiden: keine Treffer (leere Liste), Kontingent leer (`429`, `402`), nicht erreichbar (alles andere, auch `503`), keine Details. Tests laufen gegen gespeicherte Beispielantworten mit `httptest`, **nie gegen die echten APIs**.

## Fragella

[Doku](https://api.fragella.com/docs.html) · [Bedingungen](https://api.fragella.com/terms-of-use.html)

**Laut Doku, noch nie mit echtem Key getestet.** Auch die Testdaten in `internal/source/fragella/testdata/` sind nach der Doku (Stand 1.11.2026) von Hand geschrieben, nicht aus einer echten Antwort. Die einfache Suche liefert laut Doku eine Liste, nur die gefilterte oder geblätterte ein Objekt mit `data`.

- `GET https://api.fragella.com/api/v1/fragrances?search=…&limit=10`, Header `x-api-key`
- Es bleibt bei dieser einen Anfrage pro Suche. Kommen 10 Treffer, steht auf der Suchseite, dass es mehr geben kann
- Gratis: **20 Anfragen pro Monat**. Erfolgreiche leere Antworten zählen, Fehler nicht. Bei leerem Kontingent `429` (laut Doku auch `402` oder `503` möglich)
- `GET /usage` nennt das Restkontingent (`usage.requests_remaining`) und zählt selbst nicht. Anzeigen als „noch X Suchen diesen Monat“, 10 Minuten im Speicher gecacht. Nach einer erfolgreichen Suche zieht die App selbst 1 ab, statt neu zu fragen, sonst wartet die Trefferseite auf eine zweite Anfrage. Nur bei leerem Kontingent wird sofort neu gefragt. Eine Nutzung desselben Keys an anderer Stelle (z. B. `make dev`) zeigt sich deshalb erst nach bis zu 10 Minuten
- **Sparsam:** Die Suche liefert schon alle Daten. Treffer 10 Minuten pro Konto im Speicher halten und beim Auswählen daraus lesen, ohne zweite Anfrage. Dieselbe Suche in dieser Zeit nicht erneut senden
- Beim ersten Erfassen der Sammlung reichen 20 Suchen eventuell nicht. Dann Scento oder Handeingabe
- Den Key legt **der Nutzer** im [Fragella Developer Dashboard](https://api.fragella.com/dashboard.html) an. Er steht entweder in `FRAGELLA_API_KEY` auf dem Pi oder wird pro Konto unter `/settings` eingetragen. Die Servervariable hat Vorrang. In der Datenbank liegt der Key mit AES-256-GCM verschlüsselt; `SETTINGS_ENCRYPTION_KEY` bleibt in der Serverkonfiguration. Eintragen und Löschen wirken ohne Neustart und verwerfen die gemerkten Suchen dieses Kontos. Ein vorhandener Key kann nicht überschrieben werden; zum Ersetzen wird er zuerst gelöscht

| Feld der API | Bei uns |
|---|---|
| `Name`, `Brand`, `Year`, `OilType` | Name, Marke, Jahr, Konzentration |
| `Notes.Top` / `Middle` / `Base` (je `name`) | top / heart / base |
| `General Notes`, falls keine Pyramide | unsorted |
| `Sillage`, `Longevity` | `listed_sillage`, `listed_longevity` |
| `Main Accords` | Vorschlag für Duftrichtungen |
| `Season Ranking` | Vorschlag Jahreszeiten: alle mit mindestens halbem Höchstwert |
| `Occasion Ranking` | Vorschlag für den stärksten Anlass: professional → Uni/Arbeit, casual → Alltag, night out → Ausgehen |
| `Image URL` | Titelbild |

**Skalen** (aus der Doku, in beide Richtungen 1:1, damit „angegeben“ und „bei mir“ vergleichbar sind):

| Wert | `Longevity` | Anzeige | `Sillage` | Anzeige |
|---|---|---|---|---|
| 1 | Poor | sehr kurz (unter 2 h) | Intimate | hautnah |
| 2 | Weak | kurz (2 bis 3 h) | Soft | leicht |
| 3 | Moderate | mittel (4 bis 7 h) | Moderate | mittel |
| 4 | Long Lasting | lang (8 bis 12 h) | Strong | stark |
| 5 | Very Long Lasting | sehr lang (über 12 h) | Enormous | raumfüllend |

**Titelbild:** einmal herunterladen, nur per HTTPS von `cdn.fragella.com`, höchstens 5 MB und 4096 px pro Seite, wie ein Upload prüfen und neu kodieren, `origin = source`. Ein eigenes Foto ersetzt es als Titelbild. Schlägt der Download fehl, wird trotzdem gespeichert.

**Rechtliches, eine Abwägung und kein Rechtsrat:** Die Bedingungen verbieten, *große Teile* der Daten so zu speichern, dass man die API umgeht. Wir speichern nur die eigenen Parfüms, privat. Die Bilder bezeichnet Fragella als sein Eigentum, eine ausdrückliche Erlaubnis zum Speichern habe ich nicht gefunden. In Phase 0 dem Nutzer nennen. Woher Fragella seine Daten hat, wurde nicht geprüft.

## Scento

[Doku](https://github.com/Scento-com/perfume-api) · [Entwicklerseite](https://www.scento.com/developers/perfume-api)

Mit Stichproben getestet, die Antwortform am 26.11.2026 noch einmal geprüft. Die Testdaten sind erfunden und folgen nur dieser Form. Kostenlos, ohne Key. Die Entwicklerseite bittet um Caching und maßvolle Nutzung und verbietet laut ihrer Zusammenfassung, den Bestand zum Nachbau zu kopieren.

- Basis `https://www.scento.com/api/perfume/v1`
- Suche: `GET /search?q=…&kind=perfume`, Treffer in `detail.matches[]` mit `name`, `house`, `family`, `page`
- **10 Treffer pro Anfrage.** Gibt es mehr, steht `continuation` auf oberster Ebene der Antwort (nicht in `detail`) und geht als Query-Parameter `continuation` in die nächste Anfrage (am 27.11.2026 echt geprüft, `limit`, `page` und `offset` waren wirkungslos)
- Pro Suche **höchstens 5 Anfragen**, zusammen höchstens 15 Sekunden. Gibt es danach noch eine Fortsetzung, sagt die Suchseite das. Scheitert eine spätere Anfrage, läuft die Zeit ab oder ist `continuation` länger als 200 Zeichen, bleiben die geladenen Treffer mit Hinweis stehen. Eine so abgebrochene Suche wird beim nächsten Mal neu gesendet
- Das Feld `total` ist in der Schnittstellenbeschreibung nicht festgelegt und wird nicht gelesen
- Details: `GET /perfumes/{slug}`, Daten in `detail`: `pyramid.top/heart/base`, `notes`, `year`, `concentration`, `family`, `character_words`, `wears.seasons`, `wears.hours`
- Den Slug **immer aus `page` lesen** (`/perfumes/{slug}`) und auf `[a-z0-9-]` prüfen, nie aus dem Namen bauen
- Zeigt `page` auf `/brand/…`, gibt es keine Details: Formular nur mit Name und Marke füllen
- Keine Bilder, keine Sillage, keine Haltbarkeit
- **Chanel fehlte** im Test. Die Suche ist ungenau („Bleu de Chanel“ lieferte zuerst Layton)

## Zuordnung der Duftrichtungen

Eine kleine Tabelle im Code, für Fragellas `Main Accords` (die ersten drei) und Scentos `character_words`, ergänzt um `family`. Unbekanntes wird ignoriert. Scentos `family` wirkte im Test teils seltsam, deshalb zählen die Wörter mehr.

| Unsere Richtung | Beispielwörter |
|---|---|
| `citrus_fresh` | citrus, fresh |
| `aquatic` | aquatic, marine, ozonic |
| `green_aromatic` | green, aromatic, herbal |
| `floral` | floral, white floral, rose |
| `fruity` | fruity, tropical |
| `woody` | woody |
| `spicy` | spicy, warm spicy, fresh spicy |
| `sweet_gourmand` | sweet, gourmand, vanilla, caramel |
| `amber` | amber, balsamic, oriental |
| `leather` | leather |
| `smoky` | smoky, smoke, tobacco |
| `oud` | oud |
| `powdery_musk` | powdery, musk, musky |

Noten bleiben so, wie die Quelle sie liefert (meist englisch), und sind änderbar.

## Parfumo und Fragrantica

Der Nutzer liest dort nur nach, ob sich ein Kauf lohnt. Die App **liest diese Seiten nicht aus**.

- Auf der Detailseite zwei Zeilen (Parfumo und Fragrantica): Zeigt `reference_url` auf die jeweilige Seite (`parfumo.de`/`parfumo.com` bzw. `fragrantica.com`/`fragrantica.de`), öffnet sie direkt diese gespeicherte Seite; sonst führt Fragrantica direkt zur Trefferliste (`/search/?query=…`) und Parfumo zu einer auf `site:parfumo.de` eingeschränkten DuckDuckGo-Suche. Gehört `reference_url` zu einer dritten Seite, erscheint darunter eine eigene Zeile mit deren Hostnamen
- Ein selbst eingefügter Link kann als `reference_url` gespeichert werden
- Werte von dort trägt der Nutzer von Hand ein

## Verworfen

| Weg | Grund |
|---|---|
| Scraping von Parfumo oder Fragrantica | Rechtlich unsicher und bruchanfällig. Das Fragrantica-Verbot kennen wir nur [von einem Konkurrenten](https://www.scento.com/developers/perfume-apis-compared.md), Parfumos Bedingungen wurden nicht gefunden. Es ist eine vorsichtige Entscheidung |
| Headless-Browser auf dem Pi | Zu schwer für den Pi, gleiches Problem |
| KI mit Websuche | Kostet Geld und kann Noten erfinden |
| 10ML-API | Im getesteten Eintrag keine Pyramide, Haltbarkeit und Projektion in den Stichproben leer |
