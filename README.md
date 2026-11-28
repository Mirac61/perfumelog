# PerfumeLog

Eine private Webseite für die eigene Parfüm-Sammlung. Sie läuft auf einem Raspberry Pi, ist nur über das VPN erreichbar und für das Handy gebaut. Ab 1024 px Breite hat sie ein eigenes Laptop-Layout.

Die App beantwortet vor allem zwei Fragen: Was habe ich, und was trage ich heute? Zu jedem Duft gehören Noten mit Bild, Sillage und Haltbarkeit (angegeben und selbst erlebt), der Bestand, eigene Fotos und, falls vorhanden, das Original eines Dupes. Dazu kommen Layering-Kombis und ein Kaufcheck, der eine neue Idee mit der eigenen Sammlung vergleicht.

<p align="center">
  <img src="docs/screenshots/detail-notes-375.png" width="240" alt="Duftverlauf mit Notenfotos am Handy">
  <img src="docs/screenshots/layering-1280.png" width="380" alt="Layering am Laptop">
  <img src="docs/screenshots/purchase-1280.png" width="380" alt="Kaufcheck am Laptop">
</p>

## Inhalt

- [Installation](#installation)
- [Verwendung](#verwendung)
- [Auf dem Pi](#auf-dem-pi)
- [Fragella (optional)](#fragella-optional)
- [Entwicklung](#entwicklung)
- [Konfiguration](#konfiguration)
- [Bildnachweis](#bildnachweis)
- [Lizenz](#lizenz)

## Installation

Fertige Programme für Linux (amd64, arm64 und armv7) und macOS (Apple Silicon) liegen unter [Releases](https://github.com/Mirac61/perfumelog/releases/latest). Go ist dafür nicht nötig.

1. Die Datei für dein System herunterladen.
2. Ausführbar machen, zum Beispiel `chmod +x perfumelog-macos-arm64`.
3. Ein Token erzeugen und merken:

   ```sh
   TOKEN="$(openssl rand -hex 16)"
   echo "$TOKEN"
   ```

4. Starten: `SETUP_TOKEN="$TOKEN" ./perfumelog-macos-arm64 serve`
5. `http://127.0.0.1:8090/register` öffnen und mit dem Token das Konto anlegen.

Auf dem Mac blockiert Gatekeeper die nicht signierte Datei. Einmalig `xattr -d com.apple.quarantine perfumelog-macos-arm64` ausführen oder die Datei mit Rechtsklick und „Öffnen“ starten.

Aus dem Quellcode bauen: siehe [Entwicklung](#entwicklung).

## Verwendung

Nach dem Login schlägt die Startseite einen Duft für heute vor. Die Inventur zeigt die Sammlung mit Suche, Filtern und Bestand, die Detailseite alles zu einem Duft. Der Kaufcheck vergleicht eine neue Idee mit dem, was schon da ist, und das Layering zeigt, welche zwei Düfte zusammenpassen.

Die Daten liegen in `./data`. Für einen Probelauf mit einem eigenen Ordner:

```sh
DATA_DIR="$(mktemp -d)" SETUP_TOKEN="$TOKEN" ./perfumelog-macos-arm64 serve
```

**Nicht ungeschützt ins Internet stellen.** Die App hat Login und Rate Limits, ist aber für den Betrieb hinter einem VPN gedacht. Für den Zugriff von unterwegs gehört ein VPN davor, siehe [deploy/README.md](deploy/README.md).

## Auf dem Pi

Die Anleitung für Dienst, VPN und Backup steht in [deploy/README.md](deploy/README.md).

## Fragella (optional)

Ohne API-Schlüssel sucht die App bei Scento. Wer zusätzlich Fragella nutzen will, legt dort selbst einen Schlüssel an und trägt ihn unter `/settings` ein. Alternativ steht er als `FRAGELLA_API_KEY` in der Umgebung; dann hat er Vorrang. Der Schlüssel wird mit `SETTINGS_ENCRYPTION_KEY` verschlüsselt in der Datenbank abgelegt.

## Entwicklung

Benötigt werden Go 1.27.4 oder neuer, das Tailwind-Standalone-Binary (v4.1 oder neuer), `golangci-lint` v2 und `govulncheck`. Node ist nicht nötig.

```sh
make dev
```

`make dev` baut CSS und Vorlagen bei jeder Änderung neu, legt Testdaten an und schaltet den Login ab. Die Adresse für den Browser steht in der Ausgabe von templ. Der Server lauscht nur auf dem eigenen Rechner.

Die Daten liegen in `./data`. Zum Ausprobieren eignet sich ein eigener Ordner:

```sh
DATA_DIR="$(mktemp -d)" make dev
```

| Befehl | Zweck |
|---|---|
| `make check` | Formatieren, Linten, Tests und Schwachstellenprüfung |
| `make build` | Programm nach `bin/perfumelog` bauen |
| `make release` | fertige Programme für Pi, Linux und Mac nach `dist/`, dazu `SHA256SUMS` |

## Konfiguration

Der Server wird über Umgebungsvariablen konfiguriert. [.env.example](.env.example) listet sie mit Erklärung auf. Die Datei ist eine Vorlage und wird nicht automatisch geladen. Persönliche Einstellungen wie das Theme liegen dagegen pro Konto in der Datenbank.

| Variable | Pflicht | Bedeutung |
|---|---|---|
| `ALLOWED_HOSTS` | nur außerhalb von Loopback | erlaubte Host-Namen, durch Kommas getrennt; Standard `localhost,127.0.0.1` |
| `DATA_DIR` | nur außerhalb von Loopback | Ordner für Datenbank und Fotos; Standard `./data` |
| `SETUP_TOKEN` | ja | Token für die Registrierung des ersten Kontos |
| `LISTEN_ADDR` | nein | Adresse, auf der der Server lauscht; Standard `127.0.0.1:8090` |
| `COOKIE_SECURE` | nein | `true`, sobald die App über HTTPS läuft |
| `FRAGELLA_API_KEY` | nein | schaltet Fragella als zweite Datenquelle ein und hat Vorrang vor `/settings` |
| `SETTINGS_ENCRYPTION_KEY` | mit gespeichertem Fragella-Schlüssel | 32 Bytes als Base64, verschlüsselt API-Schlüssel aus `/settings` |
| `DEV_NO_LOGIN` | nein | Login abschalten, nur für die Entwicklung |

Für einen Probelauf reicht `SETUP_TOKEN=<eigenes langes Token> ./perfumelog serve`. Die App lauscht dann nur auf `127.0.0.1:8090` und legt `./data` an. Für jede andere Adresse bleiben `ALLOWED_HOSTS` und `DATA_DIR` Pflicht.

Unter `/settings` wählt jedes Konto System, Hell oder Dunkel und kann seinen Fragella-Schlüssel eintragen. Dafür wird `SETTINGS_ENCRYPTION_KEY` benötigt. Der Schlüssel liegt verschlüsselt in der Datenbank, der gespeicherte Wert wird nicht wieder angezeigt.

Es gibt genau ein Konto. Es wird unter `/register` mit dem `SETUP_TOKEN` angelegt. Ein vergessenes Passwort setzt `perfumelog set-password` auf dem Server neu.

## Bildnachweis

Die Fotos der Duftnoten stammen von Wikimedia Commons und stehen unter CC0, CC BY, CC BY-SA oder sind gemeinfrei. Sie wurden zugeschnitten und verkleinert. Titel, Urheber, Lizenz und Quelle jedes Fotos stehen in [ui/assets/notes/credits.json](ui/assets/notes/credits.json). In der App zeigt sie die Seite „Bildnachweis“. Die bearbeiteten Fassungen stehen unter der jeweils genannten Lizenz.

Wer ein Foto austauscht, muss auch seinen Eintrag ändern. Ein Test prüft, dass jedes Foto genau einen Eintrag mit freier Lizenz hat.

Die Schriften Bricolage Grotesque und Atkinson Hyperlegible Next stehen unter der Open Font License, die Lizenztexte liegen in [ui/assets/fonts/](ui/assets/fonts/).

## Lizenz

Der eigene Code steht unter der MIT-Lizenz, siehe [LICENSE](LICENSE). Notenfotos und Schriften haben eigene Lizenzen. Für den übernommenen UI-Code gilt [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Weitere Dokumentation

- [docs/plan.md](docs/plan.md): Funktionen und Bauphasen
- [docs/architektur.md](docs/architektur.md): Tech-Stack, Datenbank, Sicherheit
- [docs/datenquellen.md](docs/datenquellen.md): woher die Duftdaten kommen
- [docs/design.md](docs/design.md): Designsprache und Bausteine
