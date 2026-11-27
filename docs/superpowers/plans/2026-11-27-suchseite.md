# Eigene Suchseite für Duftdaten: Umsetzungsplan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Alle Treffer einer Duftdaten-Suche auf einer eigenen Seite zeigen, sortierbar und auf „nur mit Noten“ einschränkbar.

**Architecture:** Der Scento-Client lädt selbst über `continuation` nach und meldet, warum die Liste unvollständig ist. `POST /perfumes/lookup` sucht, merkt die Treffer wie bisher im Speicher und leitet auf `GET /perfumes/search` weiter. Diese Seite liest nur aus dem Speicher, Sortieren und Einschränken sind Links.

**Tech Stack:** Go, templ, chi, Tailwind. Keine neue Abhängigkeit, kein neues JavaScript.

**Spec:** [docs/superpowers/specs/2026-11-27-suchseite-design.md](../specs/2026-11-27-suchseite-design.md)

## Global Constraints

- Höchstens 5 Anfragen an Scento pro Suche, zusammen höchstens 15 Sekunden
- Fragella bleibt bei einer Anfrage mit `limit=10`
- Keine Gesamtzahl „von N“, `detail.total` wird nicht gelesen
- Kein `GET` ändert etwas. `GET /perfumes/search` ruft weder Scento noch die Fragella-Suche auf
- Tests nur mit `httptest`, nie gegen die echten APIs, table-driven mit `t.Run`, Meldungen `got X, want Y`
- Bezeichner englisch, Oberflächentexte deutsch in du-Form
- `make check` ist nach jeder Aufgabe grün
- **Kein Commit ohne Absprache.** Wenn committet wird, nur eigene Dateien: Im selben Ordner arbeitet die Deploy-Session (u. a. `deploy/`, `internal/web/middleware*.go`, Doku, `.waypoint.json`). Vor Aufgabe 1 `git status` ansehen und mit ihr klären, dass sie gerade nicht aus dem Arbeitsverzeichnis baut

## Review Focus

1. Eine spätere Anfrage scheitert und die Teilliste wird gemerkt: Erneutes Suchen muss wirklich neu fragen (Aufgabe 2)
2. Der Hinweis „Fragella-Kontingent ist leer“ darf bei Weiterleitung und Sortieren nicht verschwinden (Aufgabe 2)
3. Suchbegriffe wie `L'Air & Eau #5` müssen Weiterleitung und Sortierlinks heil überstehen (Aufgabe 2)
4. Nach einem Neustart beginnen die Suchnummern von vorn: Eine alte Adresse darf keine fremde Treffermenge zeigen (Aufgabe 2)
5. „nur mit Noten“ lässt nichts übrig: Die Seite darf nicht „Keine Treffer“ behaupten (Aufgabe 2)

---

### Task 1: Scento lädt alle Treffer nach

**Files:**
- Modify: `internal/source/source.go`, `internal/source/scento/scento.go`, `internal/source/fragella/fragella.go`, `internal/web/lookup.go`, `internal/web/lookup_handlers.go`
- Test: `internal/source/scento/scento_test.go`, `internal/source/fragella/fragella_test.go`

**Interfaces:**
- Produces in `internal/source`:

```go
// Rest says why a search may not hold every hit.
type Rest int

const (
	RestNone        Rest = iota // all hits are here
	RestBeyondLimit             // more exist than we load
	RestFailed                  // a later part did not arrive
	RestPossible                // the source caps its answer without saying so
)

type Results struct {
	Hits []Candidate
	Rest Rest
}
```

- `Candidate` bekommt `Family string`
- `Source.Search(ctx context.Context, query string) (Results, error)`

- [ ] **Step 1: Failing Tests für das Nachladen**

`TestSearchLoadsFollowingParts`, table-driven. Der Testserver beantwortet `/search` je nach Query-Parameter `continuation` und zählt die Anfragen. Antworten im Test erzeugen, je Teil ein Treffer `Duft <n>`.

| Fall | Server | Erwartet |
|---|---|---|
| `two parts` | Teil 1 mit `"continuation":"next-1"`, Teil 2 mit `null` | 2 Treffer, `RestNone`, 2 Anfragen |
| `stops after five parts` | immer eine `continuation` | 5 Treffer, `RestBeyondLimit`, 5 Anfragen |
| `later part fails` | Teil 2 antwortet 502 | 1 Treffer, `RestFailed`, kein Fehler |
| `later part is too slow` | Teil 2 wartet auf `r.Context().Done()`, Test sucht mit `context.WithTimeout(t.Context(), 200*time.Millisecond)` | 1 Treffer, `RestFailed`, kein Fehler |
| `continuation too long` | `continuation` mit 201 Zeichen | 1 Treffer, `RestFailed`, 1 Anfrage |
| `first part fails` | 502 | `errors.Is(err, source.ErrUnavailable)` |

Außerdem in `TestSearchTakesTheReferenceOnlyFromAPerfumePage` prüfen: `results.Hits[0].Family` ist `Wood & Root` (steht schon in `testdata/search.json`).

In `fragella_test.go`: `TestSearchSaysWhenThereMayBeMore` mit 9 Treffern → `RestNone`, mit 10 → `RestPossible`.

- [ ] **Step 2:** `go test ./internal/source/...` scheitert, weil `Results` fehlt
- [ ] **Step 3: Umsetzen**

In `scento.go`: `maxParts = 5`, `searchTimeout = 15 * time.Second`, `maxContinuationLength = 200`. `Search` legt `context.WithTimeout(ctx, searchTimeout)` über die ganze Schleife. Die `continuation` steht auf oberster Ebene der Antwort (nicht in `detail`) und geht als Query-Parameter `continuation` in die nächste Anfrage. `family` je Treffer durch `source.Text` schicken. Ein Fehler nach dem ersten Teil wird mit `slog.Warn` protokolliert.

Fragella: `RestPossible`, wenn die Antwort 10 Treffer hat. In `internal/web` nur so weit anpassen, dass es baut (`results.Hits`).

- [ ] **Step 4:** `make check` ist grün

### Task 2: Suchseite

**Files:**
- Create: `ui/pages/search.templ`, `internal/web/search_view.go`, `internal/web/search_view_test.go`
- Modify: `internal/web/lookup.go`, `internal/web/lookup_handlers.go`, `internal/web/server.go`, `ui/pages/lookup.templ`
- Test: `internal/web/lookup_test.go`

**Interfaces:**
- Consumes: `source.Results`, `source.Rest`, `source.Candidate.Family`
- `internal/web/lookup.go`: `search` bekommt `rest source.Rest` neben `hits`. Neu `func (l *lookup) kept(userID int64, searchID int, query string) (search, bool)`, Vergleich mit `strings.ToLower(query)`. `ask` verwendet eine gemerkte Suche **nicht** wieder, wenn ihr `rest == source.RestFailed` ist
- `find(...)` gibt statt des Hinweistexts `pages.Fallback` zurück: `""`, `"quota"`, `"down"`. Der Text dazu entsteht beim Anzeigen aus den vorhandenen Konstanten `noticeQuota` und `noticeFragellaDown`. Unbekannte Werte aus der Adresse ergeben keinen Text
- `ui/pages/search.templ`:

```go
type Fallback string // why Scento answered instead of Fragella

const (
	FallbackNone  Fallback = ""
	FallbackQuota Fallback = "quota"
	FallbackDown  Fallback = "down"
)

type HitOrder string

const (
	HitOrderSource HitOrder = ""
	HitOrderName   HitOrder = "name"
	HitOrderBrand  HitOrder = "brand"
)

type SearchData struct {
	Lookup      LookupData
	SearchID    int
	Fallback    Fallback
	Searched    perfume.Source // empty: nothing to list
	Order       HitOrder
	OnlyDetails bool
	Total       int // loaded hits, before filtering
	WithDetails int
	Rest        source.Rest
	Hits        []LookupHit
}
```

- `LookupData` behält nur `Query`, `Notice`, `HasFragella`, `Remaining`. `lookupSection` bleibt Suchfeld plus Hinweis, ohne Trefferliste, und steht auf Formular und Suchseite
- `internal/web/search_view.go`: `func shownHits(hits []source.Candidate, order pages.HitOrder, onlyDetails bool) []int` liefert **Positionen** in der ursprünglichen Liste. Sortiert wird stabil ohne Groß-/Kleinschreibung wie `compareText` in `internal/perfume`, bei Marke dann nach Name

**Adressen:** `GET /perfumes/search?search=<id>&q=<Suchbegriff>&sort=name|brand&details=1&fallback=quota|down`. Leere Werte fehlen, gebaut mit `url.Values`.

| Anfrage | Antwort |
|---|---|
| `POST` mit Treffern oder leerer Liste | `303` auf die Suchseite |
| `POST` mit zu kurzer Eingabe oder Ausfall | `200`, Suchseite mit heutigem Hinweistext |
| `GET` ohne `search` | Suchseite nur mit Suchfeld |
| `GET` mit abgelaufener, fremder oder nicht passender Suche | `noticeExpired`, `q` steht im Feld |

**Texte** (`n` = geladene Treffer, `m` = davon mit Noten):

| Wann | Text |
|---|---|
| Anzahl | `1 Treffer` bzw. `n Treffer`, dahinter ` · m mit Noten` |
| Treffer ohne `Reference` | `nur Name und Marke` |
| `RestBeyondLimit` | `Die ersten n Treffer, es gibt noch mehr. Such genauer.` |
| `RestFailed` | `Nicht alle Treffer ließen sich laden. Such noch einmal.` |
| `RestPossible` | `Fragella zeigt höchstens 10 Treffer, es kann mehr geben. Such genauer oder bei Scento.` |
| Quelle liefert nichts | wie heute `Keine Treffer bei …` |
| Filter lässt nichts übrig | `Keiner dieser Treffer hat Noten.` mit Link `Alle zeigen` |
| Sortierung | `Wie von Scento` bzw. `Wie von Fragella`, `Name`, `Marke` |
| Schalter | `nur mit Noten` |
| Link unten | `Selbst eintragen` → `/perfumes/new` |

**Aufbau:** `layouts.App("Duftdaten suchen · PerfumeLog", …, layouts.SectionAdd)`, Zurück-Link wie auf dem Formular, `main` mit denselben Breiten (`max-w-xl`, `lg:max-w-6xl`). Das Suchfeld ist `lg:max-w-xl`. Sortieren und Schalter nutzen `fillSwitch` aus `collection.templ`. Treffer als `<ul aria-label="Treffer">` mit `grid lg:grid-cols-3 lg:gap-x-8`, je `li` eine Trennlinie oben, kein Kasten. Jeder Treffer ist ein Link auf `/perfumes/new?result=…` mit Name, `hitDetails` und bei Bedarf `Schon in deiner Sammlung`. `hitDetails` zeigt Marke, Jahr, Konzentration, Familie, „nur Name und Marke“. Die Quelle steht nicht mehr in jedem Treffer, sondern einmal bei der Anzahl (`von Scento`).

- [ ] **Step 1: Failing Test für die Reihenfolge**

`TestShownHits` mit den Treffern `{b, Zeta, ref}`, `{A, beta, ohne ref}`, `{c, Alpha, ref}` (Name, Marke):

| Fall | Erwartete Positionen |
|---|---|
| `HitOrderSource` | `0 1 2` |
| `HitOrderName` | `1 0 2` |
| `HitOrderBrand` | `2 1 0` |
| `HitOrderName`, nur mit Noten | `0 2` |
| unbekannte Reihenfolge `"x"` | `0 1 2` |

- [ ] **Step 2: Seitentests anpassen und ergänzen**

Helfer `searchPage(t, server, cookie, form) string`: schickt den `POST`, folgt bei `303` der `Location` mit `getAs`, verlangt am Ende `200`. `TestLookupSituations`, `TestChoosingAHitPrefillsTheForm` und `TestLookupWarnsAboutAnOwnedPerfume` benutzen ihn. In `TestLookupSituations` kommen die Fälle `cap reached`, `later part fails` dazu (`fakeSources` bekommt dafür die Antwort je `continuation`).

Neue Tests:

| Test | Prüft |
|---|---|
| `TestSortingKeepsTheRightHit` | mit `sort=name` führt der Link von `Ohnedetails` zum Formular mit `value="Ohnedetails"` |
| `TestSortingCostsNoRequest` | `POST`, dann drei `GET` mit verschiedenen `sort`/`details`: `searches` bleibt 1 |
| `TestFailedPartIsAskedAgain` | Teil 2 scheitert, dann geht er wieder: die zweite gleiche Suche zeigt beide Treffer |
| `TestFallbackNoticeSurvivesSorting` | Kontingent leer: Weiterleitung und jeder Sortierlink zeigen `Fragella-Kontingent ist leer` |
| `TestSearchKeepsSpecialCharacters` | `q = L'Air & Eau #5`: Seite zeigt die Treffer, auch nach `GET` über den Sortierlink |
| `TestSearchPageRefusesOtherSearches` | table-driven: erfundene Nummer, richtige Nummer mit anderem `q`, fremdes Konto → `Such noch einmal`, kein `Scentoduft` |
| `TestFilterWithoutHits` | nur Treffer ohne Noten und `details=1`: `Keiner dieser Treffer hat Noten`, `Alle zeigen`, kein `Keine Treffer` |

Im Formular-Test sicherstellen: `GET /perfumes/new` enthält das Suchfeld (`action="/perfumes/lookup"`).

- [ ] **Step 3:** `go test ./internal/web/` scheitert
- [ ] **Step 4:** Umsetzen. Route `r.Get("/perfumes/search", s.lookupResults)` in der angemeldeten Gruppe, neben `/perfumes/lookup`. `renderLookup` rendert die Suchseite
- [ ] **Step 5:** `make check` ist grün
- [ ] **Step 6: Im Browser prüfen** bei 375 und 1280 px, hell und dunkel. Mit `make build`, eigenem `DATA_DIR` (Scratchpad), `DEV_NO_LOGIN=true` und freiem Port, damit der laufende Entwicklungsserver ungestört bleibt. Höchstens ein paar echte Suchen: `Lattafa` (23 Treffer am 27.11.2026), `Bleu de Chanel` (Grenze). Prüfen: kein CSP-Fehler in der Konsole, nichts läuft seitlich über, Tippziele mindestens 44 px, Zurück-Knopf führt vom Formular zu den Treffern. Danach `vectorlab-ux-skills:ux-audit`

### Task 3: Doku

**Files:** `docs/datenquellen.md`, `docs/architektur.md`, `docs/design.md`, `docs/plan.md`, `.waypoint.json`. Jede Datei vor dem Ändern neu lesen, die Deploy-Session ändert sie auch.

- [ ] `datenquellen.md`, Scento: 10 Treffer pro Anfrage, `continuation` auf oberster Ebene (am 27.11.2026 echt geprüft, `limit`, `page` und `offset` wirkungslos), höchstens 5 Anfragen in 15 Sekunden, `total` nicht festgelegt. Fragella: bei 10 Treffern Hinweis. Taktik: Trefferliste zeigt zusätzlich die Duftfamilie
- [ ] `architektur.md` §5: Zeile `GET /perfumes/search`, bei `POST /perfumes/lookup` die Weiterleitung nennen
- [ ] `design.md`, Seitentabelle: `Duftdaten suchen | Treffer in 3 Spalten | eine Spalte`
- [ ] `plan.md`, „Parfüm anlegen“: Suchseite mit Sortieren und „nur mit Noten“
- [ ] `.waypoint.json`: neue Aufgabe für die Suchseite mit Status und dem, was nicht getestet wurde
- [ ] `make check` ist grün. Der zweite Deploy auf den Pi passiert nur nach Absprache
