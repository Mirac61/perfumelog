# PerfumeLog

Verwalte deine Parfümsammlung und finde den Duft für heute.

[![CI](https://github.com/Mirac61/perfumelog/actions/workflows/check.yml/badge.svg?branch=main)](https://github.com/Mirac61/perfumelog/actions/workflows/check.yml)
[![Release](https://img.shields.io/github/v/release/Mirac61/perfumelog)](https://github.com/Mirac61/perfumelog/releases/latest)
[![Go-Version](https://img.shields.io/github/go-mod/go-version/Mirac61/perfumelog)](go.mod)
[![Lizenz](https://img.shields.io/github/license/Mirac61/perfumelog)](LICENSE)

<p align="center">
  <img src="docs/screenshots/home.png" alt="Startseite mit dem Vorschlag Dattelgold, seinem Flakon und den Duftnoten, darunter zwei weitere Vorschläge" width="100%">
</p>

<p align="center"><sub>Beispieldaten. Die Flakons sind selbst gezeichnet, Duftnamen und die Marke „Atelier Muster“ sind erfunden.</sub></p>

PerfumeLog ist eine Web-App, die du selbst betreibst. Sie funktioniert auf Handy und Laptop, und deine Sammlung bleibt auf deinem eigenen Rechner oder Server. Die Oberfläche ist auf Deutsch. Gedacht ist die App für eine Person, es gibt genau ein Konto.

[Funktionen](#funktionen) · [Ausprobieren](#ausprobieren) · [Dauerhaft betreiben](#dauerhaft-betreiben) · [Konfiguration](#konfiguration) · [Entwicklung](#entwicklung)

## Funktionen

- **Was trage ich?** Vorschläge für heute, passend zu Anlass, Tageszeit und Duftrichtung.
- **Inventur:** Parfüms, Proben und Abfüllungen mit Bestand, Noten, Fotos und eigenen Bewertungen. Die Sammlung lässt sich durchsuchen und filtern.
- **Layering:** Zwei Düfte vergleichen und getestete Kombinationen mit Bewertung, Anlass und Notiz speichern.
- **Kaufcheck:** Vor dem Kauf sehen, wie sich ein Duft mit deiner Sammlung vergleicht.

<p align="center">
  <img src="docs/screenshots/inventory.png" alt="Inventur mit Farbbalken nach Duftrichtung und fünf Beispiel-Parfüms mit Flakonbildern" width="100%">
</p>

Duftdaten sucht die App bei Scento, das kostet nichts. [Fragella](#fragella-optional) lässt sich zusätzlich einrichten.

## Ausprobieren

Fertige Programme gibt es für Linux (amd64, arm64 und armv7) und für macOS mit Apple Silicon. Go oder Node brauchst du dafür nicht.

**1. Herunterladen.** Lade die passende Datei aus den [Releases](https://github.com/Mirac61/perfumelog/releases/latest) und mache sie im Download-Ordner ausführbar. In den Beispielen steht die Mac-Datei, setze bei Bedarf deinen Dateinamen ein.

```sh
chmod +x perfumelog-macos-arm64
```

**2. Starten.** Das Setup-Token schützt die Registrierung. Die folgenden Zeilen erzeugen eines, zeigen es an und starten den Server:

```sh
TOKEN="$(openssl rand -hex 32)"
printf 'Setup-Token: %s\n' "$TOKEN"
SETUP_TOKEN="$TOKEN" ./perfumelog-macos-arm64 serve
```

**3. Konto anlegen.** Öffne `http://127.0.0.1:8090/register` und registriere dich mit dem angezeigten Token.

Mit `Ctrl+C` beendest du den Server. Deine Daten bleiben im Ordner `./data`. Für den nächsten Start führst du die Zeilen aus Schritt 2 im selben Ordner erneut aus. Der Server verlangt immer ein `SETUP_TOKEN`, dein Konto bleibt bestehen.

<details>
<summary>macOS blockiert das Programm</summary>

Das Programm ist nicht signiert, deshalb blockiert Gatekeeper es möglicherweise. Versuche zuerst Rechtsklick → „Öffnen“. Hilft das nicht, kannst du nach eigener Prüfung die Quarantäne-Markierung entfernen:

```sh
xattr -d com.apple.quarantine perfumelog-macos-arm64
```

</details>

<details>
<summary>Passwort vergessen</summary>

Setze es auf dem Rechner neu, auf dem die App läuft. `DATA_DIR` muss auf den Datenordner zeigen:

```sh
DATA_DIR=./data ./perfumelog-macos-arm64 set-password
```

</details>

## Dauerhaft betreiben

**Stelle die App nicht ungeschützt ins Internet.** Für den Zugriff von unterwegs ist ein VPN vorgesehen. Ein Login allein ersetzt keine Netzwerksperre.

Die [Deploy-Anleitung](deploy/README.md) zeigt den Betrieb am Beispiel eines Raspberry Pi mit systemd und WireGuard, eingerichtet von einem Mac aus. Sie behandelt auch Backup und Wiederherstellung.

## Konfiguration

Die App wird über Umgebungsvariablen eingestellt. [.env.example](.env.example) ist eine Vorlage und wird nicht automatisch geladen.

| Variable | Wann erforderlich? | Zweck |
|---|---|---|
| `SETUP_TOKEN` | immer | Schützt die erste Registrierung; muss auch danach gesetzt sein, damit der Server startet |
| `LISTEN_ADDR` | optional | Bind-Adresse; Standard `127.0.0.1:8090` |
| `ALLOWED_HOSTS` | außerhalb von Loopback | Erlaubte Host-Namen, durch Kommas getrennt |
| `DATA_DIR` | außerhalb von Loopback | Ordner für Datenbank und Fotos; Standard `./data` |
| `COOKIE_SECURE` | bei HTTPS | Auf `true` setzen |
| `FRAGELLA_API_KEY` | optional | Fragella-Schlüssel; hat Vorrang vor dem Wert in den Einstellungen |
| `SETTINGS_ENCRYPTION_KEY` | bei Schlüssel in `/settings` | 32 zufällige Bytes als Base64, erzeugt mit `openssl rand -base64 32` |
| `DEV_NO_LOGIN` | nur Entwicklung | Schaltet den Login ab; nur auf Loopback-Adressen zulässig |

### Fragella (optional)

Dafür erstellst du selbst einen Schlüssel bei Fragella und trägst ihn unter `/settings` ein. Er wird verschlüsselt in der Datenbank gespeichert, wofür `SETTINGS_ENCRYPTION_KEY` gesetzt sein muss.

## Entwicklung

Gebaut ist PerfumeLog mit Go, templ, Tailwind und SQLite. Du brauchst Go 1.27.4 oder neuer und das Tailwind-Standalone-Binary ab v4.1, für `make check` außerdem `golangci-lint` v2 und `govulncheck`.

```sh
make dev
```

Der Entwicklungsserver ist nur auf dem eigenen Rechner erreichbar. Er schaltet den Login ab, legt Testdaten in `./data` an und baut CSS und Vorlagen bei Änderungen neu. Die Adresse erscheint im Terminal.

| Befehl | Zweck |
|---|---|
| `make check` | Formatierung, Lint, Tests und Schwachstellenprüfung |
| `make build` | Entwicklungs-Binary nach `bin/perfumelog` bauen |
| `make release` | Programme für Linux und macOS samt `SHA256SUMS` nach `dist/` bauen |

## Dokumentation

| Dokument | Inhalt |
|---|---|
| [Funktionsplan](docs/plan.md) | Funktionsumfang und Bauphasen |
| [Architektur](docs/architektur.md) | Aufbau, Datenbank, Betrieb und Sicherheit |
| [Datenquellen](docs/datenquellen.md) | Scento, Fragella und Umgang mit Duftdaten |
| [Design](docs/design.md) | Farben, Typografie und UI-Bausteine |
| [Ansicht am Handy](docs/handy.md) | Navigation und Detailansicht auf schmalen Displays |
| [Deploy-Anleitung](deploy/README.md) | Installation, Backup und Wiederherstellung |

## Bildnachweise und Lizenzen

Die Notenbilder, auch die in den Screenshots, stammen von Wikimedia Commons und wurden zugeschnitten und verkleinert. Urheber, Quelle und Lizenz jedes Bildes stehen in [credits.json](ui/assets/notes/credits.json). Die Schriften und ihre Lizenztexte liegen in [ui/assets/fonts/](ui/assets/fonts/). Notenbilder und Schriften haben jeweils eigene Lizenzen.

Der eigene Code und die [Flakon-Zeichnungen](docs/screenshots/flakons/) stehen unter MIT, siehe [LICENSE](LICENSE). Hinweise zu übernommenen UI-Komponenten stehen in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
