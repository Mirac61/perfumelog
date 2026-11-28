# Security Audit: PerfumeLog – 26.11.2026

## Top 3 zuerst
1. Nr. 1 bis 14 sind behoben, je mit automatischem Test außer Nr. 5, 6, 11, 12 und 13
2. Offen: Fragella nur nach Doku gebaut, nie mit echtem Key
3. Offen: Scento und Fragella nie mit den Bedingungen der Anbieter abgeglichen

## Findings
| # | Schwere | Kategorie | Ort | Problem | Angriff | Fix |
|---|---------|-----------|-----|---------|---------|-----|
| 1 | Mittel | Open Redirect | `internal/auth/middleware.go` `SafeNext` | Tab in `?next=` erlaubt | `next=/%09/host`: Browser entfernt Tab, Ziel wird `//host` | behoben: Steuerzeichen abgelehnt |
| 2 | Mittel | Datenverlust | `deploy/backup.sh` | Fehler beim Foto-Kopieren verschluckt | Deploy läuft mit Backup ohne Fotos weiter | behoben: `\|\| true` entfernt |
| 3 | Niedrig | DoS | `internal/web/perfume_handlers.go` | Parfümformular ohne 64-KB-Grenze | angemeldet riesige Formulare senden | behoben: `parseForm` |
| 4 | Niedrig | DoS | `internal/web/ratelimit.go` | Einträge der Login-Sperre verfallen nie | Speicher wächst, alte Fehlversuche sperren später | behoben: verfallen nach 5 Minuten |
| 5 | Niedrig | Ressourcen | `internal/photo/photo.go` | mehrere Bilder gleichzeitig dekodiert | parallele Uploads füllen den Pi-Speicher | behoben: Mutex |
| 6 | Niedrig | Datenverlust | `perfumeDelete` | Fotodateien vor dem DB-Löschen entfernt | DB-Fehler: Parfüm bleibt, Fotos weg | behoben: Dateien zuletzt |
| 7 | Niedrig | Verfügbarkeit | `pageViewLimit` | `/photos` zählte als Seitenaufruf | große Sammlung: eigene Seiten liefern 429 | behoben |

Nr. 5 und 6 haben keinen eigenen Test.

## Offene Hinweise
| Schwere | Ort | Hinweis |
|---------|-----|---------|
| Niedrig | Login-Sperre | Prüfen und Zählen getrennt: gleichzeitige Versuche kommen über 5, Grenze bleibt 60 POST/Minute |
| Niedrig | Login-Sperre | wer im VPN die E-Mail kennt, kann das Konto 5 Minuten sperren (so entworfen) |
| Niedrig | `sessions` | abgelaufene Zeilen werden nicht gelöscht, sind aber ungültig |
| Niedrig | `SETUP_TOKEN` | keine Mindestlänge |

## Fehlende Security-Tests
| Bereich | Fehlt | Priorität |
|---------|-------|-----------|
| Registrierung | Limit 5 pro Stunde | Niedrig |
| Alle POST | Limit 60 pro Minute | Niedrig |

## Geprüft ohne Befund
Argon2id, Dummy-Hash, Sitzungs-Token (nur Hash gespeichert, Ablauf getestet), Cookie-Flags, Konto-Trennung aller Parfüm- und Foto-Routen, SQL mit Platzhaltern, XSS (templ), CSRF, Host-Prüfung, CSP, Upload-Grenzen, SSRF (Bild-Host, Scento-Slug, Weiterleitungen), API-Key nicht in Logs, `DEV_NO_LOGIN` nur auf Loopback, govulncheck

## Nicht geprüft
Pi (ufw, systemd, Rechte der Override-Datei; inzwischen geprüft, siehe Nachtrag Deploy), Fragella mit echtem Key

## Nachtrag 27.11.2026: Design v2

| # | Schwere | Kategorie | Ort | Problem | Angriff | Fix |
|---|---------|-----------|-----|---------|---------|-----|
| 8 | Niedrig | Informationsabfluss | `ui/assets/assets.go` | Go-Dateien des Asset-Ordners ohne Login unter `/assets` abrufbar (keine Geheimnisse darin) | `/assets/assets.go` aufrufen | behoben im gebauten Programm: nur `css`, `fonts`, `js`, `notes` eingebettet. Im Entwicklungsmodus kommt der Ordner weiter von der Platte (nur Loopback) |

Geprüft ohne Befund:

| Neu | Prüfung |
|---|---|
| `GET /credits` | hinter dem Login (Test), Inhalt fest im Programm, Links maskiert templ |
| `POST /perfumes/{id}/scales` | an `user_id` gebunden, fremdes Konto 404, nur 0 bis 5, fehlendes Feld 400 und löscht nichts (Tests), 64-KB-Grenze, CSRF und POST-Limit gelten |
| `main_direction` | nur Werte der Liste, sonst 400 (Test), ohne `CHECK` in der Datenbank wie die Richtungs-Tags |
| `dupe_of_name`, `dupe_of_brand` | auf 200 Zeichen gekürzt (Test für den Namen), SQL mit Platzhaltern, Ausgabe über templ |
| Dupe-Links und Vorschläge | nur aus der eigenen Sammlung, zweites Konto taucht nicht auf (Tests) |
| Notenfotos | neu kodiert ohne Metadaten, ohne Login abrufbar, enthalten nichts Persönliches |
| `level-slider.js` | schreibt nur über `textContent`, Wörter kommen aus dem Programm, CSP unverändert |

Nicht geprüft: unverändert Pi und Fragella.

## Nachtrag 27.11.2026: erster Deploy

| # | Schwere | Kategorie | Ort | Problem | Auswirkung | Fix |
|---|---------|-----------|-----|---------|------------|-----|
| 9 | Hoch | Verfügbarkeit | `securityHeaders` | `Referrer-Policy: no-referrer`: Browser senden `Origin: null`, über HTTP im VPN fehlt `Sec-Fetch-Site` | CSRF-Schutz blockt die eigenen Formulare | behoben: `same-origin` (Test, im Browser vorher und nachher nachgestellt) |
| 10 | Hoch | Verfügbarkeit | Sitzungs-Cookie | Name `session` wie in einer HTTPS-App auf demselben Host | Browser verwirft das Cookie, Login scheitert ohne Meldung | behoben: `perfumelog_session` (Test, Browser-Regel mit Testcookie nachgestellt) |
| 11 | Niedrig | Geheimnisse | Override-Datei | `systemctl edit` legt sie mit `644` an, die Anleitung behauptete `600` | lokale Benutzer lesen den `SETUP_TOKEN` | behoben auf dem Pi und in der Anleitung (`chmod 600`) |
| 12 | Niedrig | Netz | `LISTEN_ADDR` | Anleitung: nur Port, also alle Interfaces; Tailscale läuft an ufw vorbei | App auch außerhalb von WireGuard erreichbar | behoben: lauscht auf der WireGuard-Adresse (Anleitung und Pi) |
| 13 | Mittel | Datenverlust | Skripte und Anleitung | SSH-Fehler galt als erstes Deploy ohne Backup; Zurückspielen ließ die alte WAL-Datei liegen | Deploy ohne Sicherung; Wiederherstellung bringt unbemerkt den neueren Stand | behoben: Skript bricht ab; Anleitung ersetzt den ganzen Datenordner (WAL-Fall lokal nachgestellt) |
| 14 | Niedrig | Protokoll | `loginSubmit` | [docs/architektur.md](docs/architektur.md) verlangt ein Protokoll fehlgeschlagener Logins, es gibt keines | Angriffe und Login-Probleme sind nicht nachvollziehbar | behoben: `login failed` und `login blocked` mit E-Mail und Restzeit, ohne Passwort (Test) |

Offene Hinweise vom Pi:

| Schwere | Ort | Hinweis |
|---|---|---|
| Niedrig | `perfumelog.service` | `MemoryMax=256M` wirkt nicht, der Memory-cgroup-Controller ist nicht aktiviert |
| Niedrig | `Environment=` | Werte sind für lokale Benutzer über `systemctl show` lesbar |

Geprüft auf dem Pi: ufw ist aktiv, weist eingehende Verbindungen standardmäßig ab und gibt den Port nur auf `wg0` frei; die App lauscht nur auf der WireGuard-Adresse; über die Heimnetz-Adresse ist sie nicht erreichbar; Rechte der Override-Datei.

Nicht geprüft: Zugriff von einem anderen VPN-Gerät oder über Tailscale, Verhalten nach einem Neustart des Pi, Zurückspielen auf dem Pi selbst, Fragella mit echtem Key.

