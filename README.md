# Improlex

Régie d'un spectacle d'impro : envoyer des messages courts aux improvisateurs (montres LilyGO T-Watch S3) et les afficher au public.

## Télécharger (sans rien installer)
👉 **[Dernière version : Mac et Windows](https://github.com/alainicolas/improlex/releases/latest)**. Le mode d'emploi pas à pas est sur la page de téléchargement.

## Lancer
Double-clic sur `Improlex-mac-arm64` (Mac M1/M2/M3…), `Improlex-mac-intel` ou `Improlex.exe` (Windows).
Le navigateur s'ouvre sur la Régie. Mot de passe par défaut : **improlex** (à changer dans Réglages › Accès).

Le port est **47800** (ou le suivant libre, jusqu’à 47809, s’il est déjà pris : l’adresse exacte s’affiche au lancement). Forcer un port : `-port 9000`.

| Page | Rôle |
|---|---|
| `http://localhost:47800/admin` | Régie : choisir les destinataires, envoyer, voir l'état des montres ; mode Show ; Réglages (montres affichées, setups, émoticônes, montres…) |
| `http://localhost:47800/public` | Écran de la salle (double-clic = plein écran). Seule page sans mot de passe |
| `http://localhost:47800/sim` | Simulateur de montres, pour tester sans matériel |
| `http://localhost:47800/install` | Installation USB des montres neuves : firmware + Wi-Fi, automatiquement à chaque branchement |

Sur téléphone (même Wi-Fi, adresse du laptop affichée au lancement), la Régie passe en 2 colonnes de montres, faite pour le doigt ; sur ordinateur, rien ne change.
**Mini régie** (cases compactes : nom et état, 12 montres visibles sur un téléphone), **message en haut** (zone de message au-dessus des montres) et **thème clair** : Réglages › Régie, mémorisés dans chaque navigateur (thème : Régie, Réglages, connexion, installation USB ; la page public et le simulateur restent sombres).

Premier lancement : macOS → clic droit › Ouvrir (app non signée). Windows → « Informations complémentaires › Exécuter quand même ». Autoriser l'accès réseau quand le pare-feu le demande.

Jusqu’à 14 montres (IDs 1 à 14) ; Réglages › Montres choisit combien sont affichées. Disposition commune à la Régie et à la page public (`showLayout`
dans `web/common.js`) : nombre impair → la dernière case en demi-ligne à droite ; les montres marquées **musicien** (✎, une ou plusieurs)
sont toujours le plus à droite, avec une note de musique et un battement léger tant que leur message est affiché.
Deux montres sur le même numéro : la première garde sa place, la seconde affiche « Numéro déjà pris » (firmware 0.4.2) et la Régie
signale « numéro en double ». Le simulateur ne prend jamais la place d'une vraie montre.
Les noms, photos et le musicien sont enregistrés dans `improlex-config.json` et `photos/`, les **setups** (spectacles préparés, photos incluses) dans `setups/`,
l'historique dans `logs/`, à côté de l'exécutable (Mac : `Documents/Improlex`).

Mot de passe : demandé pour toutes les pages sauf `/public` (cookie de session), jamais pour les montres ; il est enregistré
dans `improlex-config.json` et reste valable après une relance. Oublié : lancer une fois avec `-reset-password` (remet « improlex »). Mode **Show** (Régie) : masque et verrouille
tout ce qui ne sert pas pendant le spectacle (Réglages, donc aussi les setups ; ✎, liens) ; l'historique se replie à part.

## Protocole (JSON sur WebSocket `/ws?role=watch|admin|public|install`)
- montre → serveur : `{type:"hello",id,battery,mv,chg,usb,fw,mac,wifi,slot,rssi,lum,emoCap}` (renvoyé sur la même connexion quand la luminosité ou un Wi-Fi change)
  · `{type:"hb",battery,mv,chg,usb,rssi}` · `{type:"ack",msgId}` · `{type:"nack",msgId}` (émoticône absente) · `{type:"emo-state",base,imp,done,total,err}`
  · `{type:"ota",state,pct,err}` · `{type:"wifi-refused"}`
- serveur → montre : `{type:"msg",msgId,text}` (96 caractères max, affichés sur une grille fixe de 12 × 8) · `{type:"img",msgId,key}` · `{type:"clear"}`
  · `{type:"emo-sync",bank,base,keys}` · `{type:"emo-wipe"}` · `{type:"wifi",slot,ssid,pass}` · `{type:"lum",value}` · `{type:"ota"}` (la montre télécharge `/firmware.bin`)
  · `{type:"taken",id}` (numéro déjà pris par une autre montre, ou simulateur refusé)
- admin → serveur : `{type:"send",targets:[1,3]|"all",text}` ou `{type:"send",targets,emo:id}` · `{type:"clear",targets}` · `{type:"rename",id,name,musician}`
  · `{type:"settings",animate,reveal}` · `{type:"display",count,title,margin,shortcuts,emoOn}` · `{type:"emo-wipe",targets}` · `{type:"wifi",targets,slot,ssid,pass}`
  · `{type:"lum",targets,value}` · `{type:"ota",targets}` ; photo : `POST|DELETE /api/photo?id=N` ; setups : `/api/setups` ; émoticônes : `/api/emo` ; firmware : `/api/firmware`
- serveur → admin/public : `state`, `send` (envoi à animer), `ack`, `cleared`
- installation → serveur : `{type:"install-wifi",nets}` · `{type:"install-retry",port}` ; serveur → installation : `install`, `install-error`

Un message non confirmé est renvoyé automatiquement quand la montre se reconnecte (la montre ne revibre pas pour un message déjà affiché).
La Régie et l'installation refusent les connexions venues d'une page d'un autre site.

## Émoticônes
Images 240 × 240 en couleur, envoyées à la place du texte : bouton **Émoticônes** à côté du message → grille de la banque active →
l'image prend la place du texte → Entrée ou Envoyer. Jamais d'image et de texte ensemble, pas d'animation.
- **Bibliothèque** : les 36 émoticônes de base, figées et embarquées dans l'app (`emoticones-base/`, dessins [Noto Emoji](https://github.com/googlefonts/noto-emoji),
  licence SIL OFL 1.1, voir `emoticones-base/LICENSE-noto-emoji.txt` ; liste et banque « Base » dans `base.json`, PNG régénérés par `make.py`),
  plus les images importées depuis Réglages › Émoticônes (recadrées en 240 × 240 par le navigateur, rangées dans `emoticones/` à côté de l'exécutable).
- **Banques** : groupes de 36 cases au plus (6 par rangée, cases vides permises), indépendants des setups. « Base » (24) est figée ; on la duplique.
  Une seule banque active, pour la Régie et toutes les montres. Option Réglages › Régie › Émoticônes : masque le bouton.
- **Montre** : 36 emplacements réservés aux images de base + 50 pour les images importées, dans la zone `ffat` de la flash (inutilisée par ailleurs).
  Chaque image y est repérée par sa clé (16 premiers caractères hexadécimaux du SHA-256 de l'image RGB565). À la connexion et à chaque changement, le serveur envoie
  `emo-sync` ; la montre télécharge ce qui lui manque (`GET /emo/<clé>.bin`, 115 200 octets, en tâche de fond) et vérifie l'empreinte avant de rendre l'image visible.
  Pendant le spectacle, seule la clé circule. **Une montre qui n'a pas l'image n'affiche rien** (ni vibration) : la Régie marque « ✗ absente ».
  La page public, elle, affiche toujours l'image.
- Réglages › Montres : colonne Émoticônes (banque, présentes/total, imports utilisés sur 50) et « Vider les imports ». Firmware 0.4.0 minimum.

## Animation de la page public (options dans l'admin, sous le message)
- **Animation public** (activée par défaut) : à chaque envoi, le message apparaît en grand au centre avec les photos des destinataires (durée selon la longueur : 2,5 s + 0,45 s par mot, de 3,5 à 12 s), puis vole vers leurs cases et s’y pose. Chaque message a sa couleur (palette de 8 qui tourne). La case est allumée à cette couleur pendant 20 s, puis en garde un contour atténué jusqu’à 1 min, puis repasse au gris (ou dès « Effacer l’écran »). Les envois rapprochés passent en file, et la révélation est raccourcie quand il y a du retard.
- **Révélation public** (désactivée par défaut) : la montre reçoit le message seulement quand il atterrit sur l'écran public. Dans l'admin, la case affiche « révélation… » en attendant. Sans page public ouverte, le message part tout de suite (personne ne verrait l'animation).
- « Effacer l'écran » annule aussi l'animation en attente ou en cours sur la page public (la salle ne voit pas le message effacé).
- Le serveur planifie la file et envoie à la page public `{type:"send",batch:{id,to,text,emo,delay,dur,show,reveal}}`. Réglages côté admin : `{type:"settings",animate,reveal}` (enregistrés dans `improlex-config.json`).

## Firmware des montres
Montres neuves : page **Installation USB** d'Improlex (Mac et Windows). Le firmware ne contient aucun mot de passe : les Wi-Fi saisis
dans la page sont écrits dans la montre pendant l'installation. Détails : `firmware/README.md`.

## Développer
`go run .` · build : `./build.sh` (Go 1.27.3 ou plus, voir `go.mod`). Avec `go run .`, les réglages (dont les mots de passe Wi-Fi) sont écrits à la racine du dépôt : ignorés par git.
Nouvelle release : `./release/make-release.sh 0.3.0` (mode d'emploi publié : `release/NOTES.md`).
