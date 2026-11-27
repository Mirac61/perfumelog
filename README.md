# PerfumeLog

Eine private Webseite für die eigene Parfüm-Sammlung. Sie läuft auf einem Raspberry Pi, ist nur über das VPN erreichbar und für das Handy gebaut. Ab 1024 px Breite hat sie ein eigenes Laptop-Layout.

Die App beantwortet vor allem zwei Fragen: Was habe ich, und was trage ich heute? Zu jedem Duft gehören Noten mit Bild, Sillage und Haltbarkeit (angegeben und selbst erlebt), der Bestand, eigene Fotos und, falls vorhanden, das Original eines Dupes.

## Entwicklung

Benötigt werden Go 1.27, das Tailwind-Standalone-Binary (v4.1 oder neuer), `golangci-lint` v2 und `govulncheck`. Node ist nicht nötig.

```sh
make dev
```

`make dev` baut CSS und Vorlagen bei jeder Änderung neu. Die Adresse für den Browser steht in der Ausgabe von templ. Der Login ist dabei abgeschaltet, deshalb ist die App nur auf dem eigenen Rechner erreichbar.

Die Daten liegen in `./data`. Zum Ausprobieren eignet sich ein eigener Ordner:

```sh
DATA_DIR="$(mktemp -d)" make dev
```

| Befehl | Zweck |
|---|---|
| `make check` | Formatieren, Linten, Tests und Schwachstellenprüfung |
| `make build` | Programm nach `bin/perfumelog` bauen |
| `make release` | fertige Programme für Pi und Mac nach `dist/`, dazu `SHA256SUMS` |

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

## Deploy und Backup

Die Anleitung steht in [deploy/README.md](deploy/README.md).

## Bildnachweis

Die Fotos der Duftnoten stammen von Wikimedia Commons und stehen unter CC0, CC BY, CC BY-SA oder sind gemeinfrei. Sie wurden zugeschnitten und verkleinert. Titel, Urheber, Lizenz und Quelle jedes Fotos stehen in [ui/assets/notes/credits.json](ui/assets/notes/credits.json). In der App zeigt sie die Seite „Bildnachweis“. Die bearbeiteten Fassungen stehen unter der jeweils genannten Lizenz.

Wer ein Foto austauscht, muss auch seinen Eintrag ändern. Ein Test prüft, dass jedes Foto genau einen Eintrag mit freier Lizenz hat.

Die Schriften Bricolage Grotesque und Atkinson Hyperlegible Next stehen unter der Open Font License, die Lizenztexte liegen in [ui/assets/fonts/](ui/assets/fonts/).

## Weitere Dokumentation

- [docs/plan.md](docs/plan.md): Funktionen und Bauphasen
- [docs/architektur.md](docs/architektur.md): Tech-Stack, Datenbank, Sicherheit
- [docs/datenquellen.md](docs/datenquellen.md): woher die Duftdaten kommen
- [docs/design.md](docs/design.md): Designsprache und Bausteine
