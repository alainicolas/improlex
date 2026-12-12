#!/bin/sh
# Crée une release GitHub : ./release/make-release.sh 0.3.0
# Produit 3 zips faciles à utiliser (app Mac Apple Silicon / Intel, exe Windows) et les publie avec release/NOTES.md.
set -e
V="$1"; [ -n "$V" ] || { echo "usage: $0 <version>  (ex: 1.0.1)"; exit 1; }
ROOT="$(cd "$(dirname "$0")/.." && pwd)"; cd "$ROOT"
# Version d'Improlex : celle de main.go (affichée dans la Régie). Le firmware a la sienne (FW_VERSION).
APPV="$(sed -n 's/^const appVersion = "\(.*\)"/\1/p' main.go)"
[ "$V" = "$APPV" ] || { echo "version $V différente de appVersion ($APPV) dans main.go"; exit 1; }
./build.sh >/dev/null
COPYRIGHT="$(sed -n 's/^COPYRIGHT="\(.*\)"$/\1/p' build.sh)"  # défini dans build.sh
OUT="$(mktemp -d)"
mk_app() { # $1 binaire dans dist/, $2 nom du zip
  A="$OUT/Improlex.app"; rm -rf "$A"; mkdir -p "$A/Contents/MacOS" "$A/Contents/Resources"
  cp "dist/$1" "$A/Contents/MacOS/improlex-bin"
  cat > "$A/Contents/MacOS/Improlex" <<'SH'
#!/bin/sh
# Ouvre Improlex dans une fenêtre Terminal (adresse visible, fermer = arrêter).
# Le programme est d'abord copié hors de l'app (macOS peut lancer l'app depuis un dossier temporaire),
# dans ~/Library/Application Support/Improlex. Ses données (~/Documents/Improlex) sont gérées par Improlex lui-même :
# ce lanceur n'écrit pas dans Documents, macOS peut le lui refuser.
DIR="$(cd "$(dirname "$0")" && pwd)"
B="$HOME/Library/Application Support/Improlex"
# Copie puis renommage : un Improlex déjà ouvert garde son fichier intact
if mkdir -p "$B" && cp -f "$DIR/improlex-bin" "$B/improlex-bin.tmp" && chmod +x "$B/improlex-bin.tmp" && mv -f "$B/improlex-bin.tmp" "$B/improlex-bin"; then
  open -a Terminal "$B/improlex-bin"
else
  osascript -e 'display alert "Improlex n’a pas pu démarrer" message "Impossible de copier le programme dans ~/Library/Application Support/Improlex."' >/dev/null
fi
SH
  chmod +x "$A/Contents/MacOS/Improlex" "$A/Contents/MacOS/improlex-bin"
  # Icône : la couronne (release/icone/)
  cp release/icone/Improlex.icns "$A/Contents/Resources/Improlex.icns"
  cat > "$A/Contents/Info.plist" <<PL
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>Improlex</string>
<key>CFBundleExecutable</key><string>Improlex</string>
<key>CFBundleIdentifier</key><string>com.alainicolas.improlex</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>$V</string>
<key>CFBundleVersion</key><string>$V</string>
<key>CFBundleIconFile</key><string>Improlex</string>
<key>NSHumanReadableCopyright</key><string>$COPYRIGHT</string>
</dict></plist>
PL
  (cd "$OUT" && ditto -c -k --keepParent Improlex.app "$2" && rm -rf Improlex.app)
}
mk_app Improlex-mac-arm64 Improlex-Mac-Apple-Silicon.zip
mk_app Improlex-mac-intel Improlex-Mac-Intel.zip
(cd dist && zip -q "$OUT/Improlex-Windows.zip" Improlex.exe)
# Firmware des montres (mise à jour sans fil depuis la Régie) : ne contient aucun mot de passe
(cd firmware && ~/.pio-venv/bin/pio run -e twatch -s) && cp firmware/.pio/build/twatch/firmware.bin "$OUT/Improlex-firmware.bin"
git tag -a "v$V" -m "Improlex v$V"
git push origin "v$V"
gh release create "v$V" "$OUT"/*.zip "$OUT"/Improlex-firmware.bin --title "Improlex v$V" --notes-file release/NOTES.md
