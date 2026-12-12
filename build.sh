#!/bin/sh
# Construit les exécutables Mac (Apple Silicon + Intel) et Windows dans dist/
set -e
cd "$(dirname "$0")"
mkdir -p dist
# Fiche de l'app (Finder › Lire les informations, Windows › Propriétés › Détails)
COPYRIGHT="© 2026 Alain Nicolas · improlex.nuage.is"
V="$(sed -n 's/^const appVersion = "\(.*\)"/\1/p' main.go)"
GOOS=darwin  GOARCH=arm64 go build -ldflags="-s -w" -o dist/Improlex-mac-arm64 .
GOOS=darwin  GOARCH=amd64 go build -ldflags="-s -w" -o dist/Improlex-mac-intel .
# Exe Windows : icône et fiche dans un fichier .syso, lu par « go build » puis supprimé
trap 'rm -f rsrc_windows_amd64.syso' EXIT
go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64 --out rsrc --manifest none \
  --icon release/icone/Improlex.ico --product-name Improlex --file-description Improlex \
  --product-version "$V" --file-version "$V" --copyright "$COPYRIGHT" --original-filename Improlex.exe \
  || echo "attention : go-winres indisponible, Improlex.exe sera sans icône"
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o dist/Improlex.exe .
ls -lh dist
