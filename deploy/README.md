# Deploy, Backup, Wiederherstellen

PerfumeLog läuft als systemd-Dienst auf dem Raspberry Pi, erreichbar nur über
WireGuard (`wg0`). Die Daten liegen ausschließlich auf dem Pi unter
`$ZIEL/daten` (Standard `/home/<benutzer>/perfumelog/daten`).

## Voraussetzungen (auf dem Mac)

- `go`, `tailwindcss` (Standalone-Binary) und `rsync`
- SSH-Zugang zum Pi (`PI=<benutzer>@<adresse>`)
- WireGuard läuft auch zu Hause (der Port ist nur auf `wg0` offen)

## Erste Bereitstellung

```sh
PI=<benutzer>@<adresse> ./deploy/deploy.sh
```

Das Skript baut für die Pi-Architektur (`uname -m`), legt den Dienst an und
startet ihn. Beim ersten Mal fehlt die Konfiguration, deshalb startet der
Dienst noch nicht — erst die Geheimnisse setzen:

```sh
ssh -t <benutzer>@<adresse> sudo systemctl edit perfumelog.service
```

In die Override-Datei (wird mit Rechten `600` angelegt):

```ini
[Service]
Environment=LISTEN_ADDR=:8090
Environment=ALLOWED_HOSTS=<vpn-adresse>
Environment=SETUP_TOKEN=<langes-zufaelliges-token>
# Environment=FRAGELLA_API_KEY=<key>   (optional, Phase 6)
```

Danach:

```sh
ssh -t <benutzer>@<adresse> sudo systemctl daemon-reload
ssh -t <benutzer>@<adresse> sudo systemctl restart perfumelog
```

Anschließend im Browser über die VPN-Adresse aufrufen und über
`/register` das erste Konto anlegen (braucht den `SETUP_TOKEN`).

## Port freigeben

Der Port ist in `ufw` nur auf dem WireGuard-Interface offen:

```sh
ssh -t <benutzer>@<adresse> sudo ufw allow in on wg0 to any port 8090 proto tcp comment 'PerfumeLog'
```

## Backup

```sh
PI=<benutzer>@<adresse> ./deploy/backup.sh
```

`backup.sh` schreibt auf dem Pi eine konsistente Kopie der Datenbank
(`VACUUM INTO`) und holt sie zusammen mit den Fotos in einen Ordner mit Datum
auf den Mac (`~/perfumelog-sicherungen/<datum>/`). `deploy.sh` macht das vor
jedem Deploy automatisch.

## Wiederherstellen

Zuerst einmal in einem Testordner durchspielen (siehe unten), damit der Ablauf
sitzt. Dann von Hand:

1. Dienst stoppen:
   ```sh
   ssh -t <benutzer>@<adresse> sudo systemctl stop perfumelog
   ```
2. Datenbank und Fotos zurückspielen:
   ```sh
   rsync -az <sicherung>/perfumelog.db <benutzer>@<adresse>:/home/<benutzer>/perfumelog/daten/perfumelog.db
   rsync -az <sicherung>/photos/ <benutzer>@<adresse>:/home/<benutzer>/perfumelog/daten/photos/
   ```
3. Dienst starten:
   ```sh
   ssh -t <benutzer>@<adresse> sudo systemctl start perfumelog
   ```

Vor dem Rückspielen die alte Datenbank am besten wegsichern (`mv perfumelog.db
perfumelog.db.alt`).

### Testordner

Die Wiederherstellung lässt sich gefahrlos in einem zweiten Ordner prüfen:

```sh
ssh -t <benutzer>@<adresse> "mkdir -p /home/<benutzer>/perfumelog-test/daten \
  && cp /home/<benutzer>/perfumelog/daten/perfumelog.db /home/<benutzer>/perfumelog-test/daten/"
```

Dann den Dienst einmal mit `DATA_DIR=/home/<benutzer>/perfumelog-test/daten`
starten und prüfen, dass Konto und Parfüms da sind.

## Passwort vergessen

Auf dem Pi: `perfumelog set-password` (beendet alle Sitzungen).
