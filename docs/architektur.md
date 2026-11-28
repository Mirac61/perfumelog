# Architektur

## 1. Tech-Stack und warum

Versionen vom 26.11.2026. Beim Start die aktuellen prüfen.

| Baustein | Wahl | Warum |
|---|---|---|
| Sprache | Go 1.27 | Ein statisches Programm, wenig RAM, einfach auf den Pi zu kopieren. Kennt der Nutzer |
| HTML | [templ](https://templ.guide) v0.3.x | Typsichere Seiten in Go, maskiert Texte automatisch |
| Router | `go-chi/chi/v5` | Wie in den anderen Pi-Projekten des Nutzers |
| UI-Komponenten | [shadcn-templ](https://shadcn-templ.com) v2 (Nachfolger von templUI) | Fertige, laut Anbieter barrierefreie Bausteine als Code im eigenen Projekt |
| CSS | Tailwind CSS v4 Standalone-Binary | Braucht kein Node |
| Interaktion | htmx 2.x, selbst gehostet | Teile der Seite nachladen ohne eigenes JavaScript-Gerüst |
| Datenbank | SQLite über `modernc.org/sqlite` | Kein Extra-Dienst, ohne CGO für ARM baubar, ein Nutzer |
| Passwörter | Argon2id aus `golang.org/x/crypto` | Gängige Empfehlung, schon in VentoryGo im Einsatz |
| Rate Limiting | `go-chi/httprate` plus eigene Login-Sperre | httprate zählt Anfragen, die Sperre zählt nur Fehlversuche |
| Bilder | `image/jpeg` und `golang.org/x/image/draw` | Prüfen, neu kodieren, Vorschaubild erzeugen |

**Verworfen:** React (braucht eine zusätzliche API und zweite Codebasis), Postgres (ein weiterer Dienst ohne Nutzen für eine Person, der Nutzer hat SQLite gewählt), ORM (die wenigen Abfragen sind als SQL klarer).

**Installation** nach dem Weg „Existing Project“ der [Installationsdoku](https://shadcn-templ.com/docs/installation):

1. `go mod init`
2. templ und die shadcn-templ-CLI mit `go get -tool` in `go.mod` festhalten und **nur** über `go tool templ` bzw. `go tool shadcn-templ` aufrufen, damit Generator und Version zusammenpassen
3. `go tool shadcn-templ init --css ui/assets/css/app.css`
4. In `components.json` die Aliasse und das Script-Bundle auf unsere Pfade setzen: `aliases.components` auf `<modul>/ui/components`, `scripts.dir` auf `ui/assets/js`, `scripts.path` auf `/assets/js`. Sonst schreibt `add` die Dateien zwar nach `ui/components`, die Imports zeigen aber weiter auf `<modul>/components`
5. Komponenten mit `go tool shadcn-templ add <name>` holen (kein `--path`, der Alias steuert den Ort)

**Nicht** `shadcn-templ init -t templ` verwenden: Das legt ein ganzes neues Projekt mit Taskfile und eigener Struktur an. Statt eines Taskfile gibt es ein Makefile. Zusätzlich nötig ist das Tailwind-Standalone-Binary (v4.1+, auf dem Mac noch nicht installiert). Der Ablauf wurde in Phase 0 mit templ v0.3.x und shadcn-templ v2.0.x verifiziert. Node ist nicht nötig: das Bundle baut esbuild (im Go-Werkzeug), das CSS das Tailwind-Binary.

## 2. Vorlagen aus eigenen Projekten

Übernehmen heißt: an die Regeln aus `AGENTS.md` anpassen, nicht blind kopieren.

| Was | Vorlage (unter `~/code/personal/web/`) |
|---|---|
| Argon2id mit Begrenzung paralleler Hashes, Sitzungs-Token, englische Namen, 12 Zeichen Mindestlänge | `ventorygo/backend/internal/auth/` |
| Login für templ und chi: Formular-Handler, Middleware, Cookie, `HX-Redirect` | `shukatsu/internal/auth/`, `shukatsu/internal/server/auth.go` |
| Login-Sperre `anmeldesperre` | `shukatsu/internal/server/auth.go` |
| SQLite öffnen mit Pragmas, eingebettete Migrationen | `shukatsu/internal/store/store.go` |
| Konsistentes Backup mit `VACUUM INTO` | `shukatsu/internal/store/sicherung.go` |
| Deploy und systemd | `shukatsu/deploy.sh`, `shukatsu/shukatsu.service` |
| Erkennen der Pi-Architektur im Deploy | `nodepulse/deploy.sh` |

**Nicht übernehmen:** die templUI-v1-Einbindung (`utils.SetupScriptRoutes`), den npm-CSS-Build, alles rund um typst, die deutschen Bezeichner.

## 3. Aufbau

```
cmd/perfumelog/        Start, Unterbefehle: serve, backup, set-password
internal/
  auth/                Konten, Passwörter, Sitzungen
  perfume/             Datentypen, Skalen, Prüfregeln (ohne Datenbank und HTTP)
  store/               SQL und migrations/
  source/              Duftdaten holen: source.go, fragella/, scento/
  recommend/           „Was trage ich?“ als reine Funktionen
  purchase/            Kaufcheck: Anlass-Lücken und Ähnlichkeit als reine Funktionen
  settings/            Theme-Werte und AES-GCM für API-Schlüssel
  photo/               Prüfen, neu kodieren, Vorschaubild, Dateien
  web/                 Router, Middleware, Rate Limits, Handler
ui/
  layouts/ pages/      templ-Dateien
  components/          von shadcn-templ erzeugt
  assets/              CSS, JS, Schriften (per go:embed im Programm)
deploy/                deploy.sh, backup.sh, perfumelog.service
```

Abhängigkeiten zeigen nach innen: `web` benutzt die anderen Pakete, `perfume` benutzt keines davon. `recommend` und `purchase` kennen nur `perfume`. Legt die shadcn-templ-CLI andere Pfade an, gelten ihre.

**Serverkonfiguration** über Umgebungsvariablen: `LISTEN_ADDR` (Standard `127.0.0.1:8090`), `DATA_DIR`, `ALLOWED_HOSTS`, `COOKIE_SECURE`, `SETUP_TOKEN`, `FRAGELLA_API_KEY` (optional), `SETTINGS_ENCRYPTION_KEY`, `DEV_NO_LOGIN` (nur Entwicklung). Auf Loopback-Adressen sind `DATA_DIR` (Standard `./data`) und `ALLOWED_HOSTS` (Standard `localhost,127.0.0.1`) freiwillig; für jede andere Adresse bleiben beide Pflicht. `SETUP_TOKEN` ist immer Pflicht. Fehlt eine Pflichtangabe, bricht der Start mit klarer Meldung ab. Eine `.env.example` mit Platzhaltern gehört ins Repo. Theme und Fragella-Schlüssel liegen pro Konto in `user_settings` und werden unter `/settings` gepflegt. `FRAGELLA_API_KEY` hat dabei Vorrang vor dem Datenbankwert.

## 4. Datenbank

Pragmas: `foreign_keys(1)`, `journal_mode(WAL)`, `busy_timeout(5000)`. Migrationen sind nummerierte SQL-Dateien, laufen beim Start in einer Transaktion und werden nachträglich nie geändert.

| Tabelle | Spalten |
|---|---|
| `users` | `id`, `email` (eindeutig, `COLLATE NOCASE`), `password_hash`, `created_at` |
| `sessions` | `token_hash` (Schlüssel), `user_id`, `created_at`, `expires_at` |
| `perfumes` | `id`, `user_id`, `name`, `brand`, `concentration`, `release_year`, `bottle_kind` (bottle, sample, decant), `size_ml`, `remaining_ml`, `fill_level` (full, half, low, empty), `listed_sillage`, `own_sillage`, `listed_longevity`, `own_longevity`, `liking`, `personal_note`, `reference_url`, `main_direction`, `dupe_of_name`, `dupe_of_brand`, `source` (manual, fragella, scento), `source_reference`, `source_fetched_at`, `created_at`, `updated_at` |
| `perfume_notes` | `perfume_id`, `layer` (top, heart, base, unsorted), `position`, `name` |
| `perfume_tags` | `perfume_id`, `kind` (direction, season, daytime, occasion), `value` |
| `photos` | `id`, `perfume_id`, `file_name`, `origin` (own, source), `position`, `created_at` |
| `combos` | `id`, `user_id`, `first_perfume_id`, `second_perfume_id`, `rating`, `note`, `created_at`, `updated_at` |
| `combo_tags` | `combo_id`, `kind` (occasion, season), `value` |
| `user_settings` | `user_id` (Schlüssel), `theme` (system, light, dark), `fragella_api_key` (verschlüsseltes BLOB oder `NULL`) |

- Sillage, Haltbarkeit und `liking`: Zahl von 1 bis 5 oder `NULL` für „noch offen“
- `remaining_ml`: Ganze Zahl `>= 0` oder `NULL` für „nicht angegeben“ (Migration 005, mit Phase 10 / Design v3). Aus dem ml-Rest folgt die Stufe `fill_level`
- `main_direction`, `dupe_of_name`, `dupe_of_brand`: Text, leer für „nicht gesetzt“ (Migrationen 003 und 004, mit Phase 9). Ob das Original eines Dupes in der Sammlung ist, wird beim Anzeigen über Name und Marke geprüft, es gibt bewusst keinen Fremdschlüssel
- Feste Wertelisten per `CHECK` in der Datenbank **und** als Typen in `internal/perfume`
- Alle Fremdschlüssel mit `ON DELETE CASCADE`. Beim Löschen auch die Bilddateien entfernen
- Jede Abfrage zu Parfüms, Noten, Tags und Fotos ist an `user_id` gebunden
- Bilder liegen als Dateien in `DATA_DIR/photos/`, nicht in der Datenbank

## 5. Routen

| Methode und Pfad | Zweck |
|---|---|
| `GET/POST /login`, `GET/POST /register`, `POST /logout` | Konto |
| `GET /` | Was trage ich? (`?occasion=&daytime=&direction=&season=&shuffle=`) |
| `GET /collection` | Inventur (`?q=&direction=&fill=&sort=`) |
| `GET /purchase`, `POST /purchase/lookup` | Kaufcheck mit Scento zuerst und freiwilligem Anlass |
| `GET /purchase/search`, `GET /purchase/check` | Gemerkte Kaufcheck-Treffer, bewusster Fragella-Rückfall und Vergleich (`?search=&q=&occasion=&result=`) |
| `GET /perfumes/new`, `POST /perfumes` | Anlegen (optional gleich mit eigenem Foto) |
| `POST /perfumes/lookup` | Duftdaten suchen, leitet auf die Suchseite weiter (bei zu kurzer Eingabe oder Ausfall zeigt es sie direkt) |
| `GET /perfumes/search` | Suchseite (`?search=&q=&sort=&details=&fallback=`), liest die gemerkten Treffer ohne neue Suche bei der Datenquelle |
| `GET /perfumes/new?result=…` | Formular mit gewähltem Treffer |
| `GET /perfumes/{id}`, `GET /perfumes/{id}/edit`, `POST /perfumes/{id}` | Ansehen, ändern |
| `POST /perfumes/{id}/delete` | Löschen nach Rückfrage |
| `POST /perfumes/{id}/fill-level` | Füllstand schnell ändern (nimmt `fill_level` oder `remaining_ml`) |
| `POST /perfumes/{id}/scales` | Sillage und Haltbarkeit auf der Detailseite ändern |
| `POST /perfumes/{id}/photos`, `GET /photos/{id}`, `POST /photos/{id}/cover`, `POST /photos/{id}/delete` | Fotos (`GET` auch als Vorschaubild, mit `Cache-Control: private, immutable`) |
| `GET /layering`, `GET /layering/new`, `POST /layering` | Layering: Übersicht, Partner-Vorschläge, Paar-Analyse (`?first=&second=`), Kombi speichern |
| `GET /layering/{id}/edit`, `POST /layering/{id}`, `POST /layering/{id}/delete` | Kombi bearbeiten und löschen |
| `GET /credits` | Bildnachweis der Notenbilder (Phase 9) |
| `GET /settings`, `POST /settings/theme` | Einstellungen und Farbmodus |
| `POST /settings/fragella-key`, `POST /settings/fragella-key/delete` | Fragella-Schlüssel verschlüsselt speichern oder löschen |
| `GET /health`, `GET /assets/*` | Betrieb |

Ohne Anmeldung erreichbar sind nur `/login`, `/register`, `/health` und `/assets/*`. **Kein `GET` ändert etwas.**

**Wenig übertragen, weil das Handy über das VPN lädt:** Textantworten gehen komprimiert raus (`middleware.Compress`). Eingebettete Dateien unter `/assets` bekommen im gebauten Programm einen `ETag`, denn sie haben kein Änderungsdatum. Das Script-Bundle (der Name enthält einen Hash seiner Quelldateien) und die Schriften behält der Browser ein Jahr (`immutable`). Alle anderen Dateien fragt er jedes Mal nach (`no-cache`) und bekommt unverändert `304`. So ist nach einem Deploy nichts veraltet. **Eine geänderte Schrift braucht einen neuen Dateinamen.**

## 6. Sicherheit

**Konten und Sitzungen**
- Registrierung nur für das **erste** Konto und nur mit `SETUP_TOKEN`. Prüfen und Anlegen in einer Transaktion (Shukatsu hat hier eine bekannte Lücke)
- Passwort 12 bis 128 Zeichen. Argon2id mit 19 MiB, 2 Durchläufen, Parallelität 1, höchstens 2 Hashes gleichzeitig
- Gleiche Fehlermeldung und ähnliche Antwortzeit bei falscher E-Mail und falschem Passwort (Dummy-Hash)
- Sitzungs-Token: 32 Zufallsbytes, in der Datenbank nur als SHA-256. 30 Tage, gleitend, höchstens alle 15 Minuten verlängert. Neu bei jedem Login (dabei werden abgelaufene Sitzungen gelöscht), gelöscht bei Logout
- Cookie `perfumelog_session`: `HttpOnly`, `SameSite=Lax`, `Secure` über `COOKIE_SECURE` (im VPN über HTTP auf `false`). Der eigene Name ist Pflicht: Cookies gelten für alle Ports eines Hosts, und ein `Secure`-Cookie gleichen Namens einer HTTPS-App auf dem Pi lässt der Browser über HTTP nicht überschreiben. Der Login schlägt dann ohne Meldung fehl
- Passwort vergessen: `perfumelog set-password` auf dem Pi. Das beendet alle Sitzungen
- Das Ziel nach dem Login (`?next=`) darf nur ein Pfad der eigenen Seite sein
- Nur in der Entwicklung schaltet `DEV_NO_LOGIN=true` den Login ab (`make dev` tut das). Jede Anfrage gilt dann als erstes Konto, ohne Konto wird eines angelegt. Der Server startet damit nur auf einer Loopback-Adresse, das Handy erreicht ihn dann nicht

**Rate Limits** (Startwerte, bei Überschreitung `429` mit `Retry-After`)

| Was | Grenze |
|---|---|
| Fehlgeschlagene Logins, je IP und je Konto | 5, dann 5 Minuten Sperre |
| Registrierung je IP | 5 pro Stunde |
| Alle `POST` je IP | 60 pro Minute |
| Seitenaufrufe je IP (ohne `/assets` und `/photos`) | 300 pro Minute |
| Duftdaten-Suche je Konto | 10 pro Minute |
| Foto-Upload je Konto | 30 pro 10 Minuten |

Die IP kommt nur aus `RemoteAddr`. `X-Forwarded-For` und `X-Real-IP` nicht vertrauen, es gibt keinen Proxy. Also weder `middleware.RealIP` noch `httprate.KeyByRealIP`. Fehlversuche verfallen nach 5 Minuten, dann werden auch ihre Einträge gelöscht. Zähler im Arbeitsspeicher reichen.

**Webschutz**
- CSRF: `http.NewCrossOriginProtection()` plus `SameSite=Lax`
- `Host`-Header gegen `ALLOWED_HOSTS` prüfen
- CSP: `default-src 'self'; img-src 'self' blob:; style-src-attr 'unsafe-inline'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'`. Kein `unsafe-inline` und `eval` für Skripte. htmx entsprechend einstellen, und zwar per `<meta name="htmx-config" content='{"allowEval":false,"includeIndicatorStyles":false}'>`, nicht per Inline-Skript (das würde die CSP blockieren). `style-src-attr 'unsafe-inline'` ist nötig und begründet: shadcn-templ v2 setzt in mehreren Komponenten Inline-`style`-Attribute (Toggle Group `--gap`, Radio Group `clip-path` fürs visuelle Verstecken der Eingabe, Dialog und Alert Dialog `user-select`). Ohne den Zusatz blockiert die CSP genau diese Attribute (in Phase 0 im Browser verifiziert); Skripte bleiben weiterhin ohne Inline und `eval`.
- `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin`. Nicht `no-referrer`: Dann senden Browser bei eigenen Formularen `Origin: null`, und weil über HTTP an eine VPN-Adresse `Sec-Fetch-Site` fehlt, blockt der CSRF-Schutz jedes Formular
- `reference_url` nur mit `http` oder `https`
- SQL nur mit Platzhaltern
- Server-Timeouts setzen (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`) und `MaxHeaderBytes`

**Uploads**
- `http.MaxBytesReader`: 5 MB für Fotos, 64 KB für normale Formulare
- Nur JPEG. Erst `image.DecodeConfig` und zu große Maße ablehnen (eigene Fotos: über 2000 px pro Seite), dann dekodieren. Sonst kann ein präpariertes Bild den Pi lahmlegen
- Immer nur ein Bild gleichzeitig verarbeiten. Neu kodieren (entfernt Metadaten wie den Standort), Dateiname vom Server, Vorschaubild mit 600 px
- Im Browser vorher auf höchstens 1200 px verkleinern (kleines eigenes Skript). Der Server prüft trotzdem alles selbst
- Ausliefern nur über die Route mit Login- und `user_id`-Prüfung. Fremde IDs ergeben `404`

**Betrieb**
- Protokoll mit `log/slog`: fehlgeschlagene Logins, Fehler und die Dauer jeder Suche bei einer Datenquelle (ohne Suchbegriff; Fehlermeldungen können ihn in der Adresse enthalten). Nie Passwörter, Tokens, Cookies oder API-Keys
- Fehlerseiten verraten keine Interna
- `SETUP_TOKEN`, `SETTINGS_ENCRYPTION_KEY` und ein optionaler `FRAGELLA_API_KEY` stehen nur in der systemd-Override-Datei auf dem Pi. `systemctl edit` legt sie mit `644` an, deshalb danach `chmod 600`. Über `systemctl show` bleiben die Werte für lokale Benutzer lesbar
- Unter `/settings` eingetragene API-Schlüssel werden mit AES-256-GCM und zufälligem Nonce verschlüsselt. Der 32-Byte-`SETTINGS_ENCRYPTION_KEY` ist Base64-kodiert und steht nicht in der Datenbank. Sobald ein verschlüsselter Schlüssel existiert, ist er zum Start Pflicht. Der Klartext erscheint nie im HTML oder Protokoll; jeder Fragella-Client und alle gemerkten Suchen bleiben kontobezogen
- Backups enthalten nur verschlüsselte API-Schlüssel. Zum Wiederherstellen ihrer Verwendung muss derselbe `SETTINGS_ENCRYPTION_KEY` gesetzt sein
- systemd: `MemoryMax=256M`, `NoNewPrivileges`, `PrivateTmp`, `ProtectSystem=strict`, `ProtectHome=read-only`, `ReadWritePaths` nur für den Datenordner. `MemoryMax` ist auf dem Pi derzeit **wirkungslos**, weil der Memory-cgroup-Controller nicht aktiviert ist. Den Speicher begrenzen praktisch die Upload-Grenzen und dass nur ein Bild gleichzeitig verarbeitet wird

**Mit Tests absichern:** Konto B sieht nichts von Konto A (auch keine Fotos), Login-Sperre, zweite Registrierung abgelehnt, fremder `Origin` abgelehnt, geschützte Route ohne Sitzung, zu großes oder falsches Bild.

## 7. Raspberry Pi, Deploy, Backup

Geprüft beim ersten Deploy (27.11.2026): 32-Bit-ARM (`armv7l`), Raspbian 13, reichlich freier RAM und Speicher, `rsync` und `ufw` vorhanden, ufw weist eingehende Verbindungen standardmäßig ab. Dort laufen schon andere eigene Dienste, teils über HTTPS auf derselben Adresse. Das VPN für PerfumeLog ist WireGuard (`wg0`). Tailscale läuft zusätzlich, wird aber nicht benutzt. Anleitung: [deploy/README.md](../deploy/README.md).

- `deploy.sh` fragt `uname -m` ab und baut passend (`armv7l`: `GOARCH=arm GOARM=7`, `armv6l`: `GOARM=6`, `aarch64`: `arm64`), immer mit `CGO_ENABLED=0`
- Die App lauscht nur auf der WireGuard-Adresse (`LISTEN_ADDR`), und der Port ist in `ufw` nur auf `wg0` offen. WireGuard muss deshalb auch zu Hause an sein. Die Adresse allein reicht nicht als Schutz und ufw allein auch nicht: Tailscale lässt seinen Verkehr normalerweise an ufw vorbei
- Deploy ersetzt Programm und Dienstdatei, **nie** den Datenordner. Vorher läuft `backup.sh` und bricht bei Fehlern ab (außer beim ersten Mal)
- `backup.sh`: `perfumelog backup <ziel>` schreibt per `VACUUM INTO` eine konsistente Kopie, dann holt `rsync` Kopie und Fotos in einen Ordner mit Datum auf den Mac
- Wiederherstellen steht in `deploy/README.md` und wurde mit einem Backup vom Pi in einem Testordner durchgespielt. Der Datenordner wird dabei als Ganzes ersetzt, weil eine liegengebliebene WAL-Datei sonst den neueren Stand zurückbringt
- HTTP reicht, weil WireGuard verschlüsselt. Einen Offline-Modus (Service Worker) gibt es ohne HTTPS nicht

## 8. Spätere Erweiterungen

Jetzt nicht bauen. Der Aufbau lässt sie zu:

| Erweiterung | Was dazukommt |
|---|---|
| Wunschliste | Migration: Spalte `ownership` (owned, wishlist), eigene Ansicht |
| Link einfügen | Marke und Name aus der Adresse lesen, dann normale Suche. Seite nicht abrufen |
| Trage-Tagebuch | Tabelle `wear_log`, kann in die Empfehlung einfließen |
| Mehrere Nutzer | Einstellung zum Öffnen der Registrierung. `user_id` ist schon überall |
| Ähnliche Düfte | Zusätzliche Methode der Datenquelle |
| Wetter | Wert für die Jahreszeit bzw. Temperatur in `recommend` |
| HTTPS und App-Gefühl | TLS davor, `COOKIE_SECURE=true`, Manifest und Service Worker |
