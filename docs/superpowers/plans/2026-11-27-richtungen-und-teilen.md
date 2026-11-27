# Plan: Handy, mehr Duftrichtungen, Nutzung durch andere

Stand 27.11.2026. Baut auf [ideen.md](../../ideen.md) auf (Etappe 2 und 3, das Icon aus Etappe 1 ist gebaut). Alle Entscheidungen sind hier getroffen, beim Umsetzen nicht neu abwägen. Der Nutzer darf sie vorher ändern.

**Regeln:** [AGENTS.md](../../../AGENTS.md) gilt. Je Teil: erst Test (rot), dann Code, dann `make check` grün, dann im Browser bei 375 px prüfen. Commit, Push, Deploy nur nach Absprache. **Zuerst Teil C (Handy),** er steht deshalb oben. Teil A und B sind unabhängig und kommen danach.

## Entscheidungen

| Frage | Entscheidung | Grund |
|---|---|---|
| Wie nutzen andere die App? | Jeder betreibt seine **eigene Kopie** | passt zu einem Konto und eigenem Fragella-Key, keine fremden Daten |
| Neue Richtungen | ledrig, rauchig, Oud, pudrig/Moschus | mehr Farben wären nicht mehr unterscheidbar |
| Reihenfolge | **hinten** an die Liste anhängen | die erste Richtung ist die Standard-Hauptrichtung, so ändert sich bei gespeicherten Parfüms nichts |
| Lizenz | MIT, `Copyright (c) 2026 mirac` | kurz und üblich |
| Oberfläche | bleibt Deutsch | Englisch ist ein eigenes, großes Vorhaben |

## Teil C: Handy (zuerst umsetzen)

Rückmeldung des Nutzers vom 27.11.2026, nach dem Deploy mit Kompression und Cache: Am Laptop schnell, am Handy sehr träge, ein Tipp gibt keine Rückmeldung. Diese Reihenfolge einhalten: C1, C2, dann C3 und C4.

### C1. Herausfinden, warum es am Handy langsam ist

**Erst messen, dann ändern.** Am Handy wurde noch nie gemessen. Der Nutzer vermutet das Server-Rendering. Das ist nicht belegt: Lokal antworten die Seiten in wenigen Millisekunden, auf dem Pi ist es ungemessen.

- [ ] Server: Middleware, die je Anfrage Methode, Pfad **ohne Query**, Status und Dauer protokolliert (ohne `/assets`). Damit ist die Zeit auf dem Pi sichtbar
- [ ] Handy: iPhone per Kabel an den Mac, Web-Inspektor (iPhone: Einstellungen → Safari → Erweitert; Mac: Safari-Menü „Entwickler“). Für Startseite, Tipp auf einen Anlass und eine Detailseite notieren: Wartezeit bis zum ersten Byte, Download, Größe je Datei, Zeit bis zur fertigen Anzeige. Der Nutzer macht das mit oder schickt Bildschirmfotos
- [ ] Einmal im WLAN und einmal mit mobilen Daten, beide mit VPN. Dazu am Handy `/health` aufrufen: Ist schon das träge, liegt es an Netz oder VPN, nicht an den Seiten (dann die WireGuard-Einstellung am Handy ansehen, z. B. ob aller Verkehr durch den Tunnel läuft)
- [ ] Handy einmal neu starten (Vorschlag des Nutzers, kostet nichts)

Verdächtige, nach dem Code:

| Nr. | Befund im Code | Mögliche Abhilfe, nur wenn die Messung ihn bestätigt |
|---|---|---|
| 1 | Die Startseite lädt für **alle drei Slides das volle Foto** (bis 2000 px, `fullPhoto` in `home.templ`), nicht das Vorschaubild (600 px) | eine Zwischengröße um 1200 px für Slides und Detailseite (600 px sind auf dem iPhone sichtbar unscharf), nur der erste Slide mit hoher Priorität. Auch vorhandene Fotos brauchen die neue Größe |
| 2 | CSS und kleine Skripte stehen auf `no-cache`: Jeder Seitenwechsel fragt jede Datei nach. Bei langsamer Verbindung kostet das mindestens eine Wartezeit, bevor die Seite erscheint | Adressen mit Inhalts-Hash (`/assets/css/output.css?v=…`) und für diese `immutable`. Nur mit passender Version lange speichern. `architektur.md` und `asset_cache_test.go` mitändern |
| 3 | Jeder Tipp ist ein kompletter Seitenaufbau | erst nach 1 und 2 neu bewerten. htmx steht in `design.md` als Möglichkeit, nicht ohne Rücksprache einbauen |
| 4 | Pi mit 32-Bit-ARM: Abfragen und Rendern sind dort ungemessen | anhand der neuen Protokollzeile entscheiden |

**Fertig, wenn:** Vorher- und Nachher-Zahlen vom echten Handy dem Nutzer vorliegen und die Ursache benannt ist.

### C2. Jeder Tipp gibt sofort Rückmeldung

- [ ] Gedrückt-Zustand für Links, Knöpfe, Chips, Kacheln und die Navigation (`:active`, sofort, ohne Verzögerung). iOS Safari zeigt `:active` nur verlässlich, wenn ein `touchstart`-Listener existiert
- [ ] `loading.js` erweitern: Bei **jedem** Seitenwechsel (Link oder Formular) nach 100 ms ein schmaler Ladebalken oben, plus `aria-busy` am angetippten Element. Eine Ansage für Screenreader
- [ ] Nicht auslösen bei: Sprungmarken (`#suggestion-2`), neuem Tab, Zusatztasten, Downloads, fremden Adressen, `event.defaultPrevented`, ungültigem Formular
- [ ] Beim Zurückgehen (`pageshow`) alles zurücksetzen. Die Suche behält Platzhalter und die Sperre gegen doppeltes Absenden
- [ ] `docs/design.md` nachziehen. Bewegung nur ohne `prefers-reduced-motion`

**Fertig, wenn:** Mit einem künstlich verlangsamten Server zeigt jeder Tipp sofort etwas.

### C3. Startseite am Handy (unter 1024 px)

- [ ] **Noten eingeklappt:** Foto, Name, Marke und „Passt: …“ bleiben sichtbar, der Duftverlauf steckt in einem nativen `details` („Duftverlauf zeigen“), anfangs zu. Heute liegt er **innerhalb** des Links zur Detailseite, `details` muss aus dem Link heraus. Am Laptop bleibt er sichtbar
- [ ] **„Wofür?“ fest am unteren Bildschirmrand,** direkt über der Navigation, immer erreichbar: eine seitlich wischbare Zeile, Allrounder zuerst, Auswahl deutlich markiert, Ziele mindestens 44 px, `safe-area-inset-bottom` beachten. Der Inhalt braucht unten genug Abstand, damit nichts verdeckt wird
- [ ] **Tag oder Abend oben,** kompakt unter der Überschrift. Der Nutzer war unsicher (unten oder oben) und hält oben am Handy für wahrscheinlich besser: ihm als Bildschirmfoto zeigen
- [ ] Die Leiste und „Tag oder Abend“ schicken die übrige Auswahl mit. Ein Tipp wirkt sofort, ohne „Vorschläge aktualisieren“. Ohne Skript muss es weiter gehen
- [ ] „Richtung“ bleibt unter den Vorschlägen
- [ ] **Jahreszeit immer automatisch** (auch am Laptop): Auswahlfeld entfernen, `season` in `parseRequest` und `shuffleHref` nicht mehr lesen und setzen, immer `recommend.SeasonAt(now)`. Tests, `plan.md` und `design.md` mitändern

**Fertig, wenn:** Bei 375 px sieht man den ersten Vorschlag samt Anlass-Leiste ohne Scrollen, und der Nutzer hat es am Handy abgenommen.

### C4. Fotos ohne dicke Ränder

Der Nutzer sieht oben und unten breite Balken um die Bilder („wie iPhone-Balken“). Er will nur das Bild sehen, mit der Rundung am Bild, höchstens mit schmalem Rand. Ursache nach dem Code: `photoField` setzt `object-contain` in eine Fläche mit anderem Seitenverhältnis auf `--muted`.

- [ ] Zuerst mit denselben Bildern nachstellen (Startseite, Inventur, Detail, 375 px). Echte Fotos nur vom Nutzer, nichts vom Pi kopieren ohne Absprache
- [ ] Bilder aus der Datenquelle (`origin = source`, meist weißer Hintergrund; prüfen): Fläche **weiß**, auch dunkel, `object-contain`, wenig Innenabstand. So wirkt es wie ein Bild mit runden Ecken, nichts wird abgeschnitten
- [ ] Eigene Fotos: Fläche füllen (`object-cover`) nur, wo ihr Format zur Fläche passt (Kacheln 3:4). Flasche und Deckel dürfen nie abgeschnitten werden
- [ ] Slides am Handy: Höhe und Format der Fläche so wählen, dass möglichst wenig Rand bleibt (quadratisch ausprobieren)
- [ ] `docs/design.md` („Fotofläche“) ändern und dem Nutzer Vorher/Nachher zeigen, hell und dunkel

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
