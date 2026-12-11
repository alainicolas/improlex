## Nouveautés de cette version (0.4.3)
- **Réglages plus légers** : explications raccourcies, une ligne par carte au plus. Les détails restent dans les infobulles et les messages de confirmation.
- **Réglages › Régie** : Mini régie, Message en haut et Thème clair sont regroupés sous « Sur ce navigateur ».
- **Régie** : l'aide du clavier est alignée avec le bouton Envoyer.
- **Téléphone** : dans les Réglages, l'explication d'une option passe sous l'option au lieu de l'écraser.

Pas de nouveau firmware : des montres déjà en 0.4.2 n'ont rien à faire.

## Dans la 0.4.2
- **Réglages** : le nombre de **montres affichées** est en haut de la carte Montres, et les **setups** ont leur propre carte, juste en dessous. L'en-tête de la Régie ne garde que Page public, Réglages et Show.
- **Régie plus fiable** : plus de clic perdu sur une montre quand beaucoup de montres sont connectées.
- **Page public** : « Effacer l'écran » annule aussi un message en cours d'animation ; une case ne peut plus rester figée.
- **Deux montres sur le même numéro** : elles ne se chassent plus en boucle. La seconde affiche « Numéro déjà pris » (appui long sur la couronne pour changer), et la Régie signale « numéro en double ».
- **Setups** : importer un setup qui existe déjà demande confirmation.
- **Réglages illisibles** (fichier modifié à la main) : une copie est gardée au lieu de tout remettre par défaut.
- **Installation USB** : une page d'installation oubliée en arrière-plan n'installe plus les montres branchées juste pour charger.
- **Sécurité** : la Régie ne peut plus être pilotée par une autre page web ouverte sur le laptop.

**Montres** : nouveau **firmware 0.4.2** (plus de blocage quand le laptop ne répond plus, pas de double vibration, « Numéro déjà pris »). Mets-les à jour sans câble (voir plus bas) ; l'installation USB installe directement la 0.4.2.

## Dans la 0.4.1
- **La Régie sur téléphone** : ouvre-la sur ton téléphone, sur le même Wi-Fi que l'ordinateur (l'adresse s'affiche au lancement, par exemple `http://192.168.0.12:47800/admin`). Les montres passent sur 2 colonnes, faites pour le doigt, et toucher une montre n'ouvre plus le clavier. Sur ordinateur, rien ne change.
- **Trois options dans Réglages › Régie**, propres à chaque navigateur (le téléphone et l'ordinateur peuvent être réglés différemment) :
  - **Mini régie** : cases compactes avec la photo, le nom, l'état et un petit aperçu de ce qu'affiche la montre. Sur un téléphone, 12 montres tiennent à l'écran sans défiler.
  - **Message en haut** : la zone de message passe au-dessus des montres.
  - **Thème clair** : fond clair pour la Régie et les Réglages. La page public et le simulateur restent sombres.

Pas de nouveau firmware : des montres déjà en 0.4.0 n'ont rien à faire.

## Dans la 0.4.0
- **Émoticônes** : envoie une image en couleur, en plein écran sur la montre, à la place du texte. Bouton **Émoticônes** à côté du message, choisis l'image (clic, ou flèches + Entrée), puis **Entrée** pour envoyer. Elle apparaît aussi sur l'écran public, avec la même animation que les messages.
- **36 émoticônes de base** livrées avec l'app (Retours, Émotions, Télécommande : oui / non, émotions, pause, accélère, ralenti, plus fort, chanté…). Tu peux **importer tes propres images** (Réglages › Bibliothèque d'émoticônes, ou glisser un fichier).
- **Banques** : choisis les émoticônes de la grille (36 au maximum, dans l'ordre que tu veux). La banque « Base » (24) est prête à l'emploi ; duplique-la pour faire la tienne. Un **setup** enregistre la banque utilisée.
- Les images sont **gardées dans les montres** : pendant le spectacle, l'envoi est instantané. Une montre qui n'a pas l'image n'affiche rien, et la Régie l'indique (« ✗ absente »).
- **Réglages** réorganisés : Montres en premier (avec l'état des émoticônes de chaque montre), banques et bibliothèque repliables, mise à jour et installation USB des montres en bas.

**Montres** : il faut le **firmware 0.4.0** (ou plus récent) pour les émoticônes (voir « Mettre à jour les montres » plus bas). Après la mise à jour, chaque montre charge les 36 émoticônes de base en une minute environ (Réglages › Montres, colonne Émoticônes : « Base 24/24 ✓ »).

## Télécharger

| Ton ordinateur | Fichier |
|---|---|
| Mac récent (puce **Apple M1, M2, M3, M4…**) | **Improlex-Mac-Apple-Silicon.zip** |
| Mac plus ancien (processeur **Intel**) | Improlex-Mac-Intel.zip |
| **Windows** 10 / 11 | Improlex-Windows.zip |

Pas sûr pour le Mac ? Menu  › *À propos de ce Mac* : si tu lis « Puce Apple », prends Apple Silicon. Si tu lis « Processeur Intel », prends Intel.

Rien à installer, pas besoin d'Internet.

## Lancer

### Mac
1. Double-clic sur le `.zip`, puis glisse **Improlex** dans *Applications* (ou laisse-le où tu veux).
2. **La première fois seulement** : macOS bloque les apps téléchargées.
   - Double-clic sur Improlex. Une alerte dit que l'app ne peut pas être vérifiée : clique sur **Terminé** (ou OK).
   - Ouvre **Réglages Système › Confidentialité et sécurité**, descends en bas, et clique sur **Ouvrir quand même** à côté de « Improlex ».
   - Confirme. Les fois suivantes, un simple double-clic suffit.
3. Une fenêtre Terminal « Improlex » s'ouvre (c'est le serveur, **laisse-la ouverte**), puis le navigateur s'ouvre sur la Régie.
4. Si le Mac demande d'autoriser les connexions réseau, clique sur **Autoriser** (sinon les montres ne pourront pas se connecter).

Pour arrêter : ferme la fenêtre Terminal.

### Windows
1. Clic droit sur le `.zip` › **Extraire tout**, puis double-clic sur **Improlex.exe**.
2. **La première fois seulement** : Windows affiche « Windows a protégé votre ordinateur ». Clique sur **Informations complémentaires**, puis **Exécuter quand même**.
3. Le pare-feu demande l'accès au réseau : coche **Réseaux privés** et clique sur **Autoriser**.
4. Une fenêtre noire « Improlex » s'ouvre (c'est le serveur, **laisse-la ouverte**), puis le navigateur s'ouvre.

Pour arrêter : ferme la fenêtre noire.

Mot de passe demandé à l'ouverture : **improlex** (à changer dans la Régie, Réglages › Accès).

## Utiliser

| Page | À quoi ça sert |
|---|---|
| **Régie** (s'ouvre toute seule) | Choisir un ou plusieurs participants, taper le message (il doit tenir sur l'écran de la montre ; le compteur le dit), Entrée pour envoyer. Bouton **Émoticônes** à côté du message : une image à la place du texte. Raccourcis : **1–9** = choisir une montre (**10–14** : taper les deux chiffres), **0** = toutes, **Échap** = aucune. ✎ sur une case : nom, photo, musicien. |
| **Public** (lien en haut de la Régie) | À mettre sur l'écran ou le projecteur de la salle. **Double-clic = plein écran.** |
| **Simulateur** (Réglages › Simulateur) | Des montres virtuelles, **pour faire une démo sans les vraies montres**. |

### Préparer un spectacle
1. **Réglages › Montres** › **Montres affichées** : le nombre de participants, musicien compris.
2. ✎ sur chaque case : nom, photo, et « Musicien » pour les musiciens.
3. **Réglages › Banque d'émoticônes** : la banque à utiliser (et ses émoticônes, dans « Gérer les banques »).
4. **Réglages › Setups** › **Enregistrer l'actuel** sous un nom (la banque d'émoticônes est enregistrée avec). Le jour du spectacle : **Charger**. **Exporter** / **Importer** pour passer d'un ordinateur à l'autre.
5. Pendant le spectacle : **Show**. Pour en sortir : **Quitter le Show**.

### Démo rapide sans montres
1. Lance Improlex.
2. Ouvre **Simulateur** dans un onglet (choisis le nombre de montres en haut), et **Public** dans un autre.
3. Depuis la **Régie**, envoie un message et regarde-le arriver sur l'écran public puis sur la montre simulée.

### Options
- **Animation public** (sous le message) : le message apparaît en grand avec les photos des destinataires, puis vole vers leurs cases.
- **Révélation public** (sous le message) : la montre reçoit le message seulement quand il atterrit sur l'écran public.
- **Réglages › Page public** : marges (si la TV coupe les bords) et titre en haut de l'écran.
- **Réglages › Régie** (pour ce navigateur) : **Mini régie**, **Message en haut**, **Thème clair**.

Les noms, les photos, les setups et l'historique sont enregistrés automatiquement : dans `Documents/Improlex` sur Mac, et à côté de `Improlex.exe` sur Windows.

## Avec les vraies montres
Le laptop et les montres doivent être sur **le même Wi-Fi en 2,4 GHz**. Les montres trouvent le laptop toutes seules.

### Installer des montres neuves (câble USB)
1. Lance Improlex et ouvre **Installation USB** (lien en haut de la Régie).
2. Saisis le ou les Wi-Fi (3 au maximum) et clique sur **Enregistrer**.
3. Branche une montre avec un câble USB-C de **données**, allume-la et touche l'écran. Elle est installée automatiquement (~30 s). Branche la suivante.
4. Donne son numéro à chaque montre avec la couronne : appui long, appuis courts jusqu'au bon numéro, appui long.

Sous Windows, si rien ne se passe au branchement, essaie un autre câble ou un autre port USB.

### Mettre à jour les montres (sans câble)
Pour des montres qui ont déjà le firmware 0.2.7 ou plus récent (avant : branche-les une fois sur Installation USB) :
1. Télécharge **Improlex-firmware.bin** ci-dessous.
2. Dans la Régie : **Réglages**, coche les montres dans **Montres**, puis en bas, **Mise à jour des montres** › **Déposer un firmware.bin…** et **Mettre à jour**.
3. Chaque montre doit être branchée ou à 50 % de batterie minimum. Elle redémarre toute seule (~30 s), puis charge les émoticônes (~1 min).
