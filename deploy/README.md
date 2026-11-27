# Deploy, Backup, Wiederherstellen

PerfumeLog läuft als systemd-Dienst auf dem Raspberry Pi, erreichbar nur über
WireGuard (`wg0`). Die Daten liegen ausschließlich auf dem Pi unter
`$ZIEL/daten` (Standard: `perfumelog/daten` im Home-Ordner des SSH-Benutzers).

In den Befehlen steht `<pi>` für `<benutzer>@<adresse>` oder einen Alias aus
`~/.ssh/config`, `<vpn-adresse>` für die WireGuard-Adresse des Pi und `<port>`
für den gewählten, freien Port.

## Voraussetzungen

- Auf dem Mac: `go`, `tailwindcss` (Standalone-Binary) und `rsync`
- Auf dem Pi: `rsync` und `ufw`
- SSH-Zugang zum Pi
- WireGuard läuft auch zu Hause, am Handy wie am Laptop

`deploy.sh` fragt auf dem Pi nach dem sudo-Passwort und braucht deshalb ein
echtes Terminal.

## Erste Bereitstellung

### 1. Programm und Dienst

```sh
PI=<pi> ./deploy/deploy.sh
```

Das Skript baut für die Pi-Architektur (`uname -m`), legt den Dienst an und
startet ihn. Beim ersten Mal fehlt die Konfiguration. Der Dienst beendet sich
dann immer wieder, bis sie gesetzt ist. Das ist erwartet.

### 2. Konfiguration

Das Token für die erste Registrierung erzeugen. Der Befehl legt es in die
Zwischenablage, ohne es anzuzeigen. Danach gleich im Passwortmanager speichern:

```sh
openssl rand -hex 32 | tr -d '\n' | pbcopy
```

Für den Fragella-Schlüssel aus den Einstellungen wird ein zweiter Wert gebraucht. Ebenfalls erzeugen und im Passwortmanager aufbewahren:

```sh
openssl rand -base64 32 | tr -d '\n' | pbcopy
```

```sh
ssh -t <pi> sudo systemctl edit perfumelog.service
```

Der Eintrag gehört **zwischen die beiden Kommentarblöcke**. Alles unter
„Lines below this comment will be discarded“ wird verworfen.

```ini
[Service]
Environment=LISTEN_ADDR=<vpn-adresse>:<port>
Environment=ALLOWED_HOSTS=<vpn-adresse>
Environment=SETUP_TOKEN=<token>
Environment=SETTINGS_ENCRYPTION_KEY=<base64-key>
# Environment=FRAGELLA_API_KEY=<key>   (optional, Vorrang vor /settings)
```

`LISTEN_ADDR` braucht die VPN-Adresse. Nur mit `:<port>` lauscht die App auf
allen Interfaces, und neben ufw gibt es dann keine zweite Grenze. Das zählt
besonders, wenn auf dem Pi auch Tailscale läuft: Es lässt seinen Verkehr
normalerweise an den ufw-Regeln vorbei.

### 3. Datei schützen und neu starten

`systemctl edit` legt die Override-Datei für alle lesbar an (`644`):

```sh
ssh -t <pi> "sudo chmod 600 /etc/systemd/system/perfumelog.service.d/override.conf && sudo systemctl restart perfumelog && sleep 5 && systemctl is-active perfumelog"
```

Die Rechte schützen nur die Datei. Werte aus `Environment=` kann jeder lokale
Benutzer weiterhin über `systemctl show perfumelog` lesen.

### 4. Port freigeben

Nur auf dem WireGuard-Interface:

```sh
ssh -t <pi> "sudo ufw allow in on wg0 to any port <port> proto tcp comment 'PerfumeLog' && sudo ufw status verbose"
```

### 5. Konto anlegen

`http://<vpn-adresse>:<port>` aufrufen, mit `http://` und Port. Die Seite führt
zu `/register`. Dort E-Mail, Passwort und das Token eingeben. Danach ist die
Registrierung geschlossen. Das Token muss trotzdem gesetzt bleiben, sonst
startet der Dienst nicht.

## Neue Version einspielen

Derselbe Befehl wie bei der ersten Bereitstellung. Er sichert vorher, ersetzt
Programm und Dienstdatei und lässt Datenordner und Konfiguration stehen.
Gebaut wird aus dem Arbeitsverzeichnis, also auch mit Änderungen, die noch
nicht committet sind. Vorher `git status` ansehen.

```sh
PI=<pi> ./deploy/deploy.sh
```

## Backup

```sh
PI=<pi> ./deploy/backup.sh
```

`backup.sh` schreibt auf dem Pi eine konsistente Kopie der Datenbank
(`VACUUM INTO`) und holt sie zusammen mit den Fotos in einen Ordner mit Datum
auf den Mac (`~/perfumelog-sicherungen/<datum>/`). `deploy.sh` macht das vor
jedem Deploy automatisch.

## Wiederherstellen

Ein Backup-Ordner enthält `perfumelog.db` und `photos/` und ist damit ein
vollständiger Datenordner. In den Einstellungen gespeicherte API-Schlüssel
liegen darin verschlüsselt. Auf dem Ziel muss derselbe
`SETTINGS_ENCRYPTION_KEY` wie auf dem Quellserver gesetzt werden, sonst kann
die App sie nicht verwenden.

**Nie nur `perfumelog.db` über die vorhandene Datei kopieren.** Neben ihr liegen
`perfumelog.db-wal` und `perfumelog.db-shm`, auch nach dem Stoppen, weil die App
die Datenbank beim Beenden nicht schließt. SQLite wendet die alte WAL-Datei
dann auf die zurückgespielte Datenbank an, und der neuere Stand ist
unbemerkt wieder da. Deshalb wandert der ganze Ordner zur Seite.

1. Dienst stoppen:

   ```sh
   ssh -t <pi> sudo systemctl stop perfumelog
   ```

2. Alten Datenordner wegsichern und einen leeren anlegen:

   ```sh
   ssh <pi> 'cd perfumelog && mv daten "daten.alt-$(date +%F_%H-%M-%S)" && mkdir -m 700 daten'
   ```

3. Backup zurückspielen. Der Schrägstrich am Ende der Quelle gehört dazu:

   ```sh
   rsync -az <sicherung>/ <pi>:perfumelog/daten/
   ```

4. Dienst starten:

   ```sh
   ssh -t <pi> sudo systemctl start perfumelog
   ```

### In einem Testordner prüfen

So lässt sich ein Backup auf dem Mac prüfen, ohne den Pi anzufassen:

```sh
make build
test_dir=$(mktemp -d) && cp -R <sicherung>/. "$test_dir"/
DATA_DIR="$test_dir" LISTEN_ADDR=127.0.0.1:<port> ALLOWED_HOSTS=127.0.0.1 SETUP_TOKEN=test DEV_NO_LOGIN=true bin/perfumelog serve
```

Unter `http://127.0.0.1:<port>` müssen die Parfüms mit ihren Fotos erscheinen.
Der Login ist dabei abgeschaltet. Danach das Programm beenden und den
Testordner löschen, er enthält den Passwort-Hash:

```sh
rm -rf "$test_dir"
```

## Passwort vergessen

```sh
ssh -t <pi> 'DATA_DIR=$HOME/perfumelog/daten $HOME/perfumelog/perfumelog set-password'
```

Das beendet alle Sitzungen. Eine laufende Login-Sperre hebt es nicht auf. Sie
läuft nach spätestens 5 Minuten ab oder verschwindet mit einem Neustart des
Dienstes.

## Wenn etwas nicht geht

| Beobachtung | Ursache und Abhilfe |
|---|---|
| Seite lädt nicht | WireGuard am Gerät einschalten. Die Adresse braucht `http://` und den Port. Heimnetz-Adresse und Hostname funktionieren absichtlich nicht |
| Dienst startet nicht | `ssh <pi> journalctl -u perfumelog -n 20` nennt die fehlende Angabe |
| Nach dem Login ohne Meldung wieder die Anmeldung | Der Browser behält das Cookie nicht. Siehe [docs/architektur.md](../docs/architektur.md), Abschnitt 6 |
