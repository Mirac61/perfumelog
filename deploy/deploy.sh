#!/bin/sh
# PerfumeLog auf den Raspberry Pi bringen. Eigener Dienst neben den anderen.
#   PI=<benutzer>@<adresse> ./deploy.sh        (PI darf auch ein SSH-Alias sein)
#   PI=<benutzer>@<adresse> ZIEL=/home/<benutzer>/perfumelog ./deploy.sh
# Vorher läuft deploy/backup.sh (außer beim ersten Mal). Der Datenordner wird
# nie ersetzt. Geheimnisse stehen in der Override-Datei auf dem Pi, nicht hier.
set -e
cd "$(dirname "$0")/.."

PI="${PI:?Benutzer und Adresse angeben, z. B.: PI=<benutzer>@<adresse> ./deploy.sh}"
PI_USER=$(ssh "$PI" "id -un")
ZIEL="${ZIEL:-$(ssh "$PI" 'echo "$HOME"')/perfumelog}"

echo "[PerfumeLog] Ermittle Architektur ..."
ARCH=$(ssh "$PI" "uname -m")
echo "[PerfumeLog] Architektur: $ARCH"

echo "[PerfumeLog] Baue ..."
mkdir -p dist
tailwindcss -i ui/assets/css/app.css -o ui/assets/css/output.css --minify
go tool shadcn-templ bundle
go tool templ generate
go test ./...

export GOOS=linux CGO_ENABLED=0
case "$ARCH" in
  aarch64) export GOARCH=arm64 ;;
  armv7l)  export GOARCH=arm GOARM=7 ;;
  armv6l)  export GOARCH=arm GOARM=6 ;;
  *) echo "unbekannte Architektur: $ARCH" >&2; exit 1 ;;
esac
go build -trimpath -ldflags="-s -w" -o dist/perfumelog ./cmd/perfumelog

sed -e "s|^User=.*|User=$PI_USER|" -e "s|/home/pi/perfumelog|$ZIEL|g" deploy/perfumelog.service > dist/perfumelog.service

echo "[PerfumeLog] Sichere vor dem Deploy ..."
# Ein SSH-Fehler muss abbrechen und darf nicht wie "keine Datenbank" aussehen.
HAS_DATABASE=$(ssh "$PI" "if test -f '$ZIEL/daten/perfumelog.db'; then echo yes; else echo no; fi")
if [ "$HAS_DATABASE" = yes ]; then
  PI="$PI" ZIEL="$ZIEL" ./deploy/backup.sh
else
  echo "[PerfumeLog] Erste Bereitstellung, keine Sicherung nötig."
fi

echo "[PerfumeLog] Übertrage ..."
ssh "$PI" "mkdir -p '$ZIEL/daten'"
rsync -az dist/perfumelog "$PI:$ZIEL/perfumelog.neu"
rsync -az dist/perfumelog.service "$PI:/tmp/perfumelog.service"

echo "[PerfumeLog] Installiere Dienst und starte neu ..."
ssh -t "$PI" "mv '$ZIEL/perfumelog.neu' '$ZIEL/perfumelog' \
  && chmod +x '$ZIEL/perfumelog' \
  && sudo mv /tmp/perfumelog.service /etc/systemd/system/perfumelog.service \
  && sudo systemctl daemon-reload \
  && sudo systemctl enable perfumelog \
  && sudo systemctl restart perfumelog"

echo "[PerfumeLog] Fertig. Status: ssh $PI sudo systemctl status perfumelog"
