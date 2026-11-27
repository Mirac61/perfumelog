# Ideen: Wie es weitergeht

Stand 27.11.2026. **Entwurf aus einem Brain-Dump.** Das Icon ist gebaut, für Etappe 2 und 3 gibt es einen [Plan](superpowers/plans/2026-11-27-richtungen-und-teilen.md). Gebaut wird erst, wenn eine Etappe einen eigenen Plan hat und [plan.md](plan.md) angepasst ist.

## Warum

PerfumeLog löst schon das eigene Problem: wissen, was da ist und wie man es einsetzt. Andere sollen es ohne großen Aufwand auch nutzen können. Beim Design gilt weiter: einheitlich ist wichtiger als perfekt.

## Offene Entscheidung: Wie sollen andere es nutzen?

| Weg | Dafür | Dagegen |
|---|---|---|
| **A: Jeder betreibt seine eigene Kopie** (Vorschlag) | passt zum heutigen Aufbau (ein Konto, eigene Daten, eigener Fragella-Key), keine Verantwortung für fremde Daten | andere müssen es selbst installieren |
| B: Du betreibst eine Instanz für Freunde | für sie am einfachsten | offene Registrierung, HTTPS, Zugang von außen, Backups und Sicherheit fremder Konten sind dein Job. Mit einem Key teilen sich alle die 20 Fragella-Suchen |
| C: Öffentlicher Dienst | jeder kann sofort loslegen | wie B in groß, dazu Rechtliches und die Bedingungen der Datenquellen. Nicht empfohlen |

Etappe 3 gilt für Weg A. Bei B sieht sie anders aus.

## Etappen

### 1. Icon

- Ein eigenes Zeichen für den Browser-Tab und den Home-Bildschirm (Favicon und `apple-touch-icon`), in den Farben aus [design.md](design.md)
- Dafür braucht es kein HTTPS. Offline-Nutzung bräuchte es, die ist nicht Teil dieser Etappe

**Fertig, wenn:** Tab und Home-Bildschirm am iPhone das Zeichen zeigen.

### 2. Mehr Duftrichtungen

Heute gibt es neun. Kandidaten für speziellere: **ledrig**, **rauchig** (Tabak, Weihrauch), **Oud**, **pudrig / Moschus**. Welche davon, ist offen.

- Zu ändern: Liste im Code, Farben in `app.css`, Zuordnung der Wörter aus den Datenquellen („oud“ zählt heute als holzig), Tabellen in [design.md](design.md) und [datenquellen.md](datenquellen.md)
- Die Datenbank prüft die Namen der Richtungen nicht, eine Migration ist voraussichtlich nicht nötig. Schon gespeicherte Parfüms behalten ihre Richtungen
- Risiko: Je mehr Farben, desto schwerer sind sie im Farbregal zu unterscheiden. Deshalb höchstens wenige neue, immer mit Namen daneben

**Fertig, wenn:** Die neuen Richtungen in Formular, Inventur, Farbregal und Empfehlung funktionieren, hell und dunkel.

### 3. Andere können es nutzen (Weg A)

- **Lizenz** wählen (Vorschlag: MIT). Ohne Lizenz darf niemand den Code nutzen. Notenfotos und Schriften behalten ihre eigenen Lizenzen
- **Vor dem Veröffentlichen prüfen:** Eine Stichprobe nach lokalen IP-Adressen, eigener E-Mail-Adresse und Benutzername fand in Dateien und Verlauf nichts. Sie ersetzt keine vollständige Suche nach Geheimnissen. Die Autorenadresse der Commits wird mit veröffentlicht. `SECURITY_AUDIT.md` durchsehen, Aufgabe 18 (fehlgeschlagene Logins protokollieren) ist offen
- **Einfach installieren:** fertige Programme für Raspberry Pi (32 und 64 Bit), Linux und Mac als GitHub-Release. Es ist eine einzige Datei, niemand braucht dafür Go
- **Einfach starten:** eine kurze Anleitung ohne VPN-Vorwissen, zuerst „auf dem eigenen Rechner ausprobieren“, danach „auf dem Pi“. Prüfen, welche Pflicht-Einstellungen sinnvolle Standardwerte bekommen können, ohne die Sicherheit zu schwächen
- **README** mit Bildschirmfotos und dem Hinweis: Fragella-Key legt jeder selbst an, ohne Key sucht die App bei Scento

**Fertig, wenn:** Eine zweite Person es nur mit der Anleitung zum Laufen bringt.

## Später (Extended)

Reihenfolge offen. Die ersten fünf Zeilen stehen auch in [architektur.md](architektur.md), Abschnitt 8.

| Idee | Nutzen |
|---|---|
| Trage-Tagebuch | sehen, was man wirklich trägt, und die Empfehlung verbessern |
| Wunschliste und Kaufprüfung | vor dem Kauf prüfen, ob man schon Ähnliches hat |
| Ähnliche Düfte | Alternativen und Dupes finden |
| Wetter | Empfehlung passend zum Tag |
| HTTPS und App-Gefühl | wie eine App auf dem Home-Bildschirm |
| Mehrere auf einmal erfassen | die Sammlung schneller eintragen |
| Englische Oberfläche | für Leute, die kein Deutsch lesen |
