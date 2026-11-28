# PerfumeLog

Private Webseite für die eigene Parfüm-Sammlung. Läuft auf einem Raspberry Pi, nur über VPN erreichbar. Ein Nutzer. Eingetragen wird meist am Laptop, vor dem Rausgehen zählt das Handy; alles muss auf beiden gehen.

**Stand:** Phasen 0–14 gebaut (siehe `.waypoint.json`). Die App läuft seit dem 27.11.2026 auf dem Pi, Login am Handy und Wiederherstellen eines Backups sind geprüft. Kaufcheck und die 200 Notenbilder aus den Phasen 13 und 14 sind lokal geprüft und seit dem 28.11.2026 auf GitHub veröffentlicht ([Mirac61/perfumelog](https://github.com/Mirac61/perfumelog), Release v0.1.0), aber noch nicht auf dem Pi. Einspielen einer neuen Version: [deploy/README.md](deploy/README.md).

## Zuerst lesen

1. [docs/plan.md](docs/plan.md): Funktionen und Bauphasen
2. [docs/architektur.md](docs/architektur.md): Tech-Stack, Datenbank, Aufbau, Sicherheit, Deploy
3. [docs/datenquellen.md](docs/datenquellen.md): wie Duftdaten aus dem Netz kommen
4. [docs/design.md](docs/design.md): Designsprache und UI-Bausteine

Widerspricht die Wirklichkeit der Doku (API, Library, Pi), dem Nutzer sagen und die Doku mitändern.

## Code-Qualität

Der Nutzer will gut lesbaren Code, keinen AI-Slop. Vorbild für die Lesbarkeit: `~/code/personal/web/ventorygo` und `~/code/personal/apps/lifelog`. Wenig Umfang ja, aber nie auf Kosten der Lesbarkeit. Das gilt auch, wenn ein Plugin oder Skill dichte Einzeiler nahelegt.

- **Namen ausschreiben:** `response`, `matches`, `perfume`. Nicht `rsp`, `ms`, `p`. Erlaubt sind nur allgemein bekannte Kürzel (`w`, `r`, `i`, `id`, `db`, `tx`, `ok`, `err`, `ctx`)
- **Kaum Kommentare:** Der Code erklärt sich über Namen und Aufbau. Kommentiert wird nur ein Warum, das man nicht sehen kann, in einer Zeile. Keine Doc-Kommentare aus Gewohnheit
- Frühe Returns, eine Bedingung pro `if`. Zusammengesetzte Bedingungen bekommen einen Namen
- Kleine Dateien, eine Aufgabe pro Datei und Paket. Leerzeilen zwischen logischen Blöcken
- Fehler mit Kontext weitergeben (`fmt.Errorf("save perfume: %w", err)`), nie still verschlucken
- Interfaces nur, wenn es mindestens zwei Implementierungen gibt oder ein Test sie braucht
- Nichts bauen, was nicht in der Doku steht. Kein toter Code, keine „für später“-Hüllen
- Tests table-driven mit `t.Run`, Meldungen im Stil `got X, want Y`
- **Sprache im Code:** Bezeichner, Tabellen und Dateinamen auf Englisch. Texte in der Oberfläche auf Deutsch (du-Form)

## Werkzeuge

| Zweck | Werkzeug |
|---|---|
| Formatieren | `gofumpt` und `goimports` (über `golangci-lint fmt`), `templ fmt` |
| Linten | `golangci-lint` v2 mit der vorhandenen [.golangci.yml](.golangci.yml) |
| Schwachstellen | `govulncheck` |
| Language Server | `gopls` und `templ lsp`, für `app.css` der Tailwind-Language-Server. Mit dem LSP-Tool Diagnosen, Referenzen und Umbenennungen prüfen |
| Tasks | `Makefile` mit `make dev`, `make check`, `make build` |

`make check` führt in dieser Reihenfolge aus: `go tool templ generate`, `go tool templ fmt .`, `golangci-lint fmt`, `golangci-lint run`, `go test ./...`, `govulncheck ./...`.

Eine Lint-Regel nur abschalten, wenn sie nachweislich falsch liegt, und dann gezielt mit `//nolint:name // Grund`.

## Fertig heißt

- `make check` ist grün
- Die Fertig-Kriterien der Phase sind **wirklich ausprobiert**, UI-Änderungen im Browser bei 375 px Breite
- Was nicht getestet werden konnte, steht in der Antwort
- `.waypoint.json` ist aktualisiert

## Nicht tun

- Kein React, Node, npm oder pnpm. Dieses Projekt braucht keine JavaScript-Toolchain
- Parfumo und Fragrantica nicht automatisch auslesen
- Keine Passwörter, API-Keys, IP-Adressen, Ports oder Benutzernamen ins Repo
- Keine Konten anlegen und keine API-Keys besorgen. Das macht der Nutzer
- Auf den Pi deployen, committen oder pushen nur nach Absprache

## Hilfreiche Skills

`superpowers:test-driven-development`, `frontend-design`, `vectorlab-ux-skills:ux-audit` (vor Abschluss von UI-Arbeit), `security-audit:security-audit` (vor dem ersten echten Einsatz).
