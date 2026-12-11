# Firmware T-Watch S3

## Installer des montres neuves (Mac ou Windows, rien à installer)
Dans Improlex, page **Installation USB** (lien en haut de la Régie, ou `http://localhost:47800/install`) :
1. Vérifier les **Wi-Fi** (3 au maximum, en 2,4 GHz). Ils sont écrits dans chaque montre installée. Les mots de passe restent sur le laptop
   (`improlex-config.json`) : ils ne sont **ni dans le firmware ni sur GitHub**.
2. Brancher une montre (câble USB-C de **données**), l'allumer (couronne 2 s) et toucher l'écran pour la réveiller.
   Tant que la page est ouverte, chaque montre branchée est installée automatiquement (~30 s) puis redémarre. On peut enchaîner les montres.
3. Lui donner son numéro avec la couronne (voir plus bas). Une montre neuve démarre avec le numéro 1.

Ensuite, tout passe par le Wi-Fi : mises à jour du firmware, réseaux, luminosité (**Réglages** dans la Régie).
Aucune IP à configurer : la montre trouve le laptop toute seule (annonce réseau envoyée par Improlex chaque seconde).

Le firmware installé est celui de `install/`, embarqué dans l'app. Pas besoin de le changer à chaque version, puisque les montres se mettent
ensuite à jour sans fil. Pour le remplacer : `./firmware/make-install.sh`, puis `./build.sh`.

**Montres installées avant la 0.2.7** : leur Wi-Fi n°1 venait du firmware lui-même. Branche-les une fois sur la page d'installation avant
toute mise à jour sans fil (l'admin la refuse sinon : elles perdraient leur Wi-Fi).

## Flasher à la main (développement)
1. Installer PlatformIO une fois : `python3 -m venv ~/.pio-venv && ~/.pio-venv/bin/pip install platformio`
2. Brancher la montre (câble de **données**). Elle doit être **allumée et réveillée** (couronne 2 s, toucher l'écran) : en veille, le flash échoue avec « No serial data received ».
3. `cd firmware && ~/.pio-venv/bin/pio run -e twatch -t upload`. La montre garde ses Wi-Fi et son numéro.
   Une montre jamais installée n'a aucun Wi-Fi (l'écran d'info affiche « aucun ») : passe-la par la page d'installation.

Normalement, **pas besoin d'ouvrir la montre** (testé sur la 1re montre, deux fois de suite).
En dernier recours seulement (le port USB apparaît/disparaît en boucle, ou le flash échoue toujours), suivre la
[procédure officielle LilyGO](https://github.com/Xinyuan-LilyGO/LilyGoLib/blob/master/docs/lilygo-t-watch-s3.md#entering-download-mode-on-the-t-watch-s3) :
ouvrir le capot, **soulever la batterie sans tirer sur ses fils**, maintenir BOOT ([photo](https://github.com/Xinyuan-LilyGO/LilyGoLib/blob/master/docs/images/twatchs3-bootbutton.jpg)),
appuyer 1 s sur la couronne, relâcher BOOT, flasher, puis **éteindre et rallumer** la montre (il n'y a pas de bouton reset).

Firmware d'usine LilyGO (pour tester le matériel en cas de doute) : `twatchs3-sx1262-factory-*.bin` dans
[LilyGoLib/firmware](https://github.com/Xinyuan-LilyGO/LilyGoLib/tree/master/firmware), à écrire à l'adresse **0x0**.

Logs pour diagnostiquer (câble branché) : `pio run -e twatch-debug -t upload && pio device monitor`.
**Ne pas laisser le firmware debug** : il peut empêcher la montre de démarrer sur batterie.

## Utilisation de la couronne
| Geste | Effet |
|---|---|
| appui court | écran éteint : le rallume. Sinon : écran d’info 5 s (numéro, Wi-Fi, serveur, batterie, version) ; un 2e appui court revient tout de suite à l’accueil |
| appui long (~1,5 s) | menu « Numéro de montre » : appuis courts = 1→14, appui long = valider. Sans appui pendant 8 s : on quitte sans rien changer |
| appui 6 s | extinction (rallumer : 2 s) |

## À l'écran
- Au repos : le numéro de la montre en gris. En haut : numéro, pastille verte/rouge (serveur), batterie.
- Message : **3 vibrations** (0,4 s chacune, intensité 50 % : bien senties, peu audibles ; réglables dans `config.h`), puis le texte sur une grille fixe de 12 × 8 caractères (police à chasse fixe, accents OK), la même que sur la page public.
  Pleine luminosité 30 s, puis réduite. **Écran éteint après 2 min** sans message ni appui (économie de batterie) : il se rallume à l’arrivée d’un message ou avec la couronne, sur le dernier message.
- Un message renvoyé par le serveur après une coupure (accusé de réception perdu) n'est pas revibré s'il est déjà affiché.
- **Numéro déjà pris** (firmware 0.4.2) : une autre montre est déjà connectée avec ce numéro ; appui long pour en choisir un autre.
- Émoticône : mêmes vibrations, puis l'image en **plein écran** (sans la barre du haut). Si la montre n'a pas l'image : rien ne se passe (la Régie affiche « ✗ absente »).
- Écran d'info : la ligne **Banque** donne la banque active et les images présentes (ex. « Base 24/24 », « ... » pendant un téléchargement).

## Émoticônes dans la montre (firmware 0.4.0)
Zone `ffat` de la flash (9,9 Mo), séparée du firmware et des réglages : 64 Ko réservés (Wi-Fi de l'installation USB), puis 86 emplacements de 116 Ko
(36 pour les images de base, 50 pour les importées). L'en-tête d'un emplacement est écrit en dernier, après vérification de l'empreinte :
une coupure pendant un téléchargement laisse un emplacement vide, jamais une image abîmée. Le téléchargement avance par morceaux de 4 Ko dans `loop()`,
les messages restent prioritaires. Premier remplissage des 36 images de base : environ 1 minute par montre.

## À valider sur la vraie montre
Orientation de l'écran (`setRotation`), force/forme de la vibration (`buzzMessage`), lisibilité, autonomie.
Émoticônes (0.4.0) : couleurs justes (ordre des octets RGB565, inversion de l'écran), durée du premier téléchargement, message reçu pendant un téléchargement.
