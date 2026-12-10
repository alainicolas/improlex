#!/bin/sh
# Met à jour le firmware de base installé par USB depuis StageWatch (page /install) :
# compile le firmware et copie les 4 fichiers à flasher dans firmware/install/.
# Ils sont embarqués dans l'app au prochain ./build.sh. Pas besoin de le refaire à chaque version :
# une fois installées, les montres se mettent à jour sans câble (⚙ Réglages montres).
set -e
cd "$(dirname "$0")"
PIO="${PIO:-$HOME/.pio-venv/bin/pio}"
"$PIO" run -e twatch -s
B=.pio/build/twatch
mkdir -p install
cp "$B/bootloader.bin" "$B/partitions.bin" "$B/firmware.bin" install/
cp "$HOME/.platformio/packages/framework-arduinoespressif32/tools/partitions/boot_app0.bin" install/
echo "Firmware d'installation : version $(grep -ao 'SWFW:[0-9.]*' install/firmware.bin | head -1 | cut -c6-)"
ls -l install
