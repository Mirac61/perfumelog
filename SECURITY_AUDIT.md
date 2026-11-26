# Security Audit: PerfumeLog – 26.11.2026

## Top 3 zuerst
1. Alle Befunde unten sind behoben, je mit Test außer Nr. 5 und 6
2. Offen: Deploy und Wiederherstellung auf dem Pi nie ausgeführt
3. Offen: Fragella nur nach Doku gebaut, nie mit echtem Key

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
Pi (ufw, systemd, Rechte der Override-Datei), Fragella mit echtem Key
