# Plan: Mehr Duftrichtungen und Nutzung durch andere

Stand 27.11.2026. Baut auf [ideen.md](../../ideen.md) auf (Etappe 2 und 3, das Icon aus Etappe 1 ist gebaut). Alle Entscheidungen sind hier getroffen, beim Umsetzen nicht neu abwägen. Der Nutzer darf sie vorher ändern.

**Regeln:** [AGENTS.md](../../../AGENTS.md) gilt. Je Teil: erst Test (rot), dann Code, dann `make check` grün, dann im Browser bei 375 px prüfen. Commit, Push, Deploy nur nach Absprache. Teil A und Teil B sind unabhängig.

## Entscheidungen

| Frage | Entscheidung | Grund |
|---|---|---|
| Wie nutzen andere die App? | Jeder betreibt seine **eigene Kopie** | passt zu einem Konto und eigenem Fragella-Key, keine fremden Daten |
| Neue Richtungen | ledrig, rauchig, Oud, pudrig/Moschus | mehr Farben wären nicht mehr unterscheidbar |
| Reihenfolge | **hinten** an die Liste anhängen | die erste Richtung ist die Standard-Hauptrichtung, so ändert sich bei gespeicherten Parfüms nichts |
| Lizenz | MIT, `Copyright (c) 2026 mirac` | kurz und üblich |
| Oberfläche | bleibt Deutsch | Englisch ist ein eigenes, großes Vorhaben |

## Teil A: Vier neue Duftrichtungen

| Wert | Konstante | Anzeige | Farbe | CSS-Klasse |
|---|---|---|---|---|
| `leather` | `DirectionLeather` | ledrig | `#6E2B2B` | `bg-direction-leather` |
| `smoky` | `DirectionSmoky` | rauchig | `#5F6B73` | `bg-direction-smoky` |
| `oud` | `DirectionOud` | Oud | `#4B3A5C` | `bg-direction-oud` |
| `powdery_musk` | `DirectionPowderyMusk` | pudrig, Moschus | `#B8A9B5` | `bg-direction-powdery-musk` |

Keine Migration: `perfume_tags.value` und `main_direction` haben keine Prüfung auf Werte.

- [ ] **Tests zuerst** (table-driven): Label je neuem Wert, Wortzuordnung aus der Quelle, Notenzuordnung, `bg-direction-*` je Wert. In `internal/source/source_test.go` gilt „powdery“ heute als unbekannt, dieser Fall braucht ein anderes Wort
- [ ] `internal/perfume/perfume.go`: Konstanten, `internal/perfume/labels.go`: `Label` und `Directions()` (hinten)
- [ ] `ui/assets/css/app.css`: vier `--color-direction-*` im `@theme`-Block
- [ ] `ui/pages/direction_dot.templ`: vier `case`. Die Klassen ausgeschrieben lassen, Tailwind findet zusammengesetzte Namen nicht
- [ ] `internal/source/clean.go`, `directionWords`: `leather` → ledrig · `smoky`, `smoke`, `tobacco` → rauchig · `oud` → Oud (**ersetzt** holzig) · `powdery`, `musk`, `musky` → pudrig/Moschus
- [ ] `internal/perfume/direction_size.go`, `noteDirections`: `leather` → ledrig (bisher holzig) · `oud` → Oud (bisher holzig) · `incense`, `tobacco` → rauchig (bisher Amber) · `musk` → pudrig/Moschus (neu)
- [ ] Prüfen, ob `musk` über `NoteImageSlug` gefunden wird (Eintrag in `note_image.go`). Test mit den Noten „Musk“ und „Moschus“
- [ ] `docs/design.md` (Farbtabelle) und `docs/datenquellen.md` (Wortzuordnung) nachziehen
- [ ] Browser, hell und dunkel: Chip-Raster im Formular (13 Chips, keine Lücke in der letzten Zeile), Farbregal samt Legende in der Inventur, Auswahl auf „Was trage ich?“

**Bekannte Folge:** Gespeicherte Richtungen bleiben. Die Kreisgrößen werden aber aus den Noten berechnet: Ein „holziges“ Parfüm mit Oud-Note bekommt für holzig weniger Punkte, bis man Oud als Richtung ergänzt. Dem Nutzer sagen.

**Fertig, wenn:** Ein Parfüm mit jeder neuen Richtung lässt sich speichern, filtern und wird empfohlen. Die vier Farben sind im Farbregal neben den alten unterscheidbar, sonst dem Nutzer einen Screenshot zeigen.

## Teil B: Andere können es nutzen

### B1. Einfach starten

Heute braucht schon ein Probelauf drei Pflicht-Variablen, und `LISTEN_ADDR` ist ohne Angabe `:8090`, also **alle** Netzwerke.

In `internal/web/config.go`:
- [ ] Standard für `LISTEN_ADDR`: `127.0.0.1:8090` (sicherer als heute)
- [ ] Nur wenn die Adresse Loopback ist: `ALLOWED_HOSTS` fehlt → `localhost,127.0.0.1`; `DATA_DIR` fehlt → `./data`
- [ ] Bei jeder anderen Adresse bleiben beide Pflicht
- [ ] `SETUP_TOKEN` **bleibt immer Pflicht**. Kein automatisch erzeugtes Token, es müsste ins Protokoll, und dort stehen nie Tokens
- [ ] Table-Test: Loopback ohne Angaben, offene Adresse ohne `ALLOWED_HOSTS` (Fehler), ohne `DATA_DIR` (Fehler), ohne Token (Fehler)
- [ ] `.env.example`, `README.md`, `docs/architektur.md` nachziehen

**Vor dem nächsten Deploy:** Die Override-Datei auf dem Pi muss `LISTEN_ADDR` setzen. Laut Protokoll vom 27.11.2026 tut sie das. In `deploy/README.md` steht es als Pflicht.

### B2. Fertige Programme

- [ ] `Makefile`, Ziel `release`: Schritte wie in `make build`, dann mit `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"` nach `dist/` bauen:

| Datei | GOOS / GOARCH |
|---|---|
| `perfumelog-linux-armv7` | linux / arm, `GOARM=7` (Pi, 32 Bit) |
| `perfumelog-linux-arm64` | linux / arm64 (Pi, 64 Bit) |
| `perfumelog-linux-amd64` | linux / amd64 |
| `perfumelog-macos-arm64` | darwin / arm64 |

- [ ] Zusätzlich `dist/SHA256SUMS`
- [ ] Prüfen: Die Mac-Datei startet in einem leeren Ordner, Seiten haben Stil, Schriften und Icon (alles muss eingebettet sein)

Keine GitHub Actions und kein Docker, solange niemand danach fragt.

### B3. Anleitung

- [ ] `README.md` neu ordnen: 1. Was ist das, mit 3 Bildschirmfotos · 2. Auf dem eigenen Rechner ausprobieren · 3. Auf dem Pi (Verweis auf `deploy/README.md`) · 4. Fragella-Key (freiwillig, selbst anlegen, ohne Key sucht die App bei Scento) · 5. Entwicklung
- [ ] Probelauf in der README: Datei herunterladen, `chmod +x`, `SETUP_TOKEN=<eigenes langes Token> ./perfumelog-… serve`, dann `http://127.0.0.1:8090/register`. Für den Mac erklären, wie man die nicht signierte Datei erlaubt
- [ ] Deutlich: **Nie ungeschützt ins Internet stellen.** Zugriff von unterwegs nur über ein VPN
- [ ] Bildschirmfotos mit erfundener oder harmloser Sammlung, nach `docs/screenshots/`. Keine Adressen, Namen oder Keys im Bild
- [ ] `deploy/README.md` für Fremde lesen: Wo wird WireGuard vorausgesetzt? Dort in einem Satz sagen, was man braucht

### B4. Vor dem Veröffentlichen

- [ ] `LICENSE` (MIT). In der README: Notenfotos und Schriften haben eigene Lizenzen
- [ ] Ganzen Verlauf auf Geheimnisse prüfen, am besten mit `gitleaks`. Bisher gab es nur eine Stichprobe (lokale IPs, E-Mail, Benutzername, ohne Fund)
- [ ] Waypoint-Aufgabe 18 erledigen: fehlgeschlagene Logins protokollieren (ohne Passwort). `SECURITY_AUDIT.md` durchsehen und entscheiden, ob sie mit ins Repo geht
- [ ] Testdaten und README auf Bedingungen von Fragella und Scento prüfen: keine echten API-Antworten im Repo
- [ ] **Macht der Nutzer selbst:** GitHub-Repo anlegen, pushen, Release mit den Dateien aus `dist/` hochladen. Dabei wird die E-Mail-Adresse der Commits öffentlich, das vorher entscheiden

**Fertig, wenn:** Eine zweite Person bringt die App nur mit der README zum Laufen.

## Nicht in diesem Plan

Mehrere Konten, öffentlicher Dienst, HTTPS, Englisch und alles unter „Später“ in [ideen.md](../../ideen.md). Dafür jeweils ein eigener Plan.
