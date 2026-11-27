#!/bin/sh
# Sichert die PerfumeLog-Daten vom Pi auf den Mac: eine konsistente DB-Kopie
# (VACUUM INTO auf dem Pi) plus die Fotos, in einen Ordner mit Datum.
#   PI=<benutzer>@<adresse> ./backup.sh
set -e
cd "$(dirname "$0")/.."

PI="${PI:?Benutzer und Adresse angeben, z. B.: PI=<benutzer>@<adresse> ./backup.sh}"
ZIEL="${ZIEL:-$(ssh "$PI" 'echo "$HOME"')/perfumelog}"
LOKAL="${LOKAL:-$HOME/perfumelog-sicherungen}"

DATUM=$(date +%Y-%m-%d_%H-%M-%S)
ORDNER="$LOKAL/$DATUM"
PI_KOPIE="$ZIEL/daten/sicherung.db"

echo "[PerfumeLog] Konsistente Kopie auf dem Pi (VACUUM INTO) ..."
ssh "$PI" "mkdir -p '$ZIEL/daten/photos' && DATA_DIR='$ZIEL/daten' '$ZIEL/perfumelog' backup '$PI_KOPIE'"

echo "[PerfumeLog] Hole Kopie und Fotos nach $ORDNER ..."
mkdir -p "$ORDNER"
rsync -az "$PI:$PI_KOPIE" "$ORDNER/perfumelog.db"
rsync -az "$PI:$ZIEL/daten/photos/" "$ORDNER/photos/"
ssh "$PI" "rm -f '$PI_KOPIE'"

echo "[PerfumeLog] Sicherung fertig: $ORDNER"
