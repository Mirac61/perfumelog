# Entwurf: Eigene Suchseite für Duftdaten

Stand 27.11.2026. Kleine Änderung, abgenommen. Danach geändert: Zeitgrenze 15 statt 20 Sekunden.

## Warum

Man sieht nicht, ob es mehr Treffer gibt. Scento liefert 10 pro Anfrage, für „Lattafa“ gab es am 27.11.2026 aber 23. Die App holt nur die ersten 10 und sagt nichts dazu. Der Rest kommt über den dokumentierten Parameter `continuation`. 9 der 23 hatten keine Noten, was man vor dem Antippen nicht sieht.

## Ziele

- Alle Treffer sehen, oder klar lesen, dass es noch mehr gibt
- Treffer sortieren und auf „nur mit Noten“ einschränken
- Am Laptop die Breite nutzen, am Handy gut bedienbar bleiben

**Nicht dabei:** eine bessere Trefferqualität (Scentos Suche bleibt ungenau), Sortieren nach Jahr oder Konzentration (fehlt in Scentos Trefferliste), ein Knopf „Mehr laden“, Blättern bei Fragella.

## Wege

| Weg | Dafür | Dagegen |
|---|---|---|
| **A: Eigene Suchseite** (gewählt) | Platz für Raster und Sortierung, das Formular bleibt kurz | eine Seite und eine Route mehr |
| B: Im Formular lassen | weniger Arbeit | viele Treffer schieben das Formular weit nach unten |
| C: „Mehr laden“ | weniger Anfragen | sortiert nur die schon geladenen Treffer |

## Ablauf

1. Das Suchfeld bleibt im Anlege-Formular. Die Trefferliste dort fällt weg
2. `POST /perfumes/lookup` holt die Treffer, merkt sie wie bisher 10 Minuten im Speicher und leitet auf `GET /perfumes/search?search=…&q=…` weiter
3. Die Suchseite liest nur aus dem Speicher. Sortieren und Einschränken sind Links wie in der Inventur, ohne JavaScript und ohne neue Anfrage an die Datenquelle
4. Ein Tipp auf einen Treffer öffnet wie bisher das ausgefüllte Formular. Zurück geht mit dem Zurück-Knopf des Browsers

## Die Seite

Von oben: Suchfeld, Anzahl, Sortierung (**Wie von Scento** bzw. von Fragella, Name, Marke), Schalter **nur mit Noten**, Treffer, Link **Selbst eintragen**. Am Handy eine Spalte, am Laptop drei.

Pro Treffer: Name, Marke, bei Fragella Jahr und Konzentration, bei Scento die Duftfamilie so, wie Scento sie nennt (wirkte in früheren Tests teils seltsam). Dazu bei Bedarf „nur Name und Marke“ und „Schon in deiner Sammlung“.

Der Knopf „Bei Scento suchen“, das Fragella-Restkontingent und die bisherigen Hinweise ziehen mit.

## Regeln

- **Höchstens 5 Anfragen** an Scento pro Suche, also 50 Treffer. Gibt es danach noch eine Fortsetzung, steht dort: „Die ersten 50 Treffer, es gibt noch mehr. Such genauer.“
- Eine Gesamtzahl wie „von 103“ wird nicht angezeigt. Scentos Feld `total` ist in der Schnittstellenbeschreibung nicht festgelegt
- Alle Anfragen an Scento zusammen haben **15 Sekunden**. Der Server bricht eine Antwort nach 30 Sekunden ab, und vorher kann Fragella schon 10 Sekunden gebraucht haben. Scheitert eine spätere Anfrage oder läuft die Zeit ab, bleiben die geladenen Treffer stehen, mit dem Hinweis, dass nicht alle geladen wurden. Scheitert die erste, gilt die heutige Fehlermeldung
- `continuation` ist eine fremde Eingabe: zu lange Werte beenden das Nachladen
- Beim Sortieren behält jeder Treffer seine ursprüngliche Nummer, sonst öffnet ein Tipp das falsche Parfüm
- Sind die Treffer abgelaufen oder passen `search`, `q` und Konto nicht zusammen, sagt die Seite das, und der Suchbegriff steht schon im Feld
- Fragella bleibt bei einer Anfrage mit höchstens 10 Treffern, wegen 20 Anfragen im Monat und ohne Key zum Testen. Bei genau 10 steht der Hinweis, dass es mehr geben kann

## Was sich ändert

- `internal/source`: Die Suche meldet zusätzlich, ob es mehr gibt. `Candidate` bekommt die Duftfamilie
- `internal/source/scento`: Nachladen über `continuation`
- `internal/web`: neue Route, Weiterleitung, Sortieren
- `ui/pages`: neue Suchseite, Formular ohne Trefferliste
- Doku: `datenquellen.md` (10 pro Anfrage, `continuation`, Grenze), `architektur.md` (Route), `design.md` (Seite), `plan.md`

## Prüfen

- Tests gegen gespeicherte Antworten, nie gegen die echte API: zwei Teile, Grenze von 5, Fehler im zweiten Teil, zu lange `continuation`
- Tests der Seite: Weiterleitung, Sortieren öffnet das richtige Parfüm, „nur mit Noten“, abgelaufene Suche, fremdes Konto
- `make check` grün, im Browser bei 375 und 1280 px
