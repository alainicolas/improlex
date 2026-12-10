## Nouveautés de cette version
- **StageWatch devient Improlex**, et la page Dirigeant devient la **Régie**. Tes noms, photos et réglages sont repris automatiquement.
- **Mot de passe** pour la Régie, le simulateur et l'installation USB (par défaut : **improlex**, à changer dans Réglages › Accès). La page public reste libre.
- **Musiciens** : coche « Musicien » (✎ sur la case), pour un ou plusieurs participants. Ils sont toujours le plus à droite, avec une note de musique et un battement léger tant que leur message est affiché.
- **Montres affichées** : choisis combien de montres apparaissent (Régie et page public), jusqu'à 14. La disposition se calcule toute seule, identique dans la Régie et sur la page public (nombre impair : la dernière case en demi-ligne à droite). Une montre hors ligne ne disparaît plus de l'écran public.
- **Setups** : prépare un spectacle à l'avance (noms, photos, musiciens, nombre de montres, titre), recharge-le en un clic, exporte-le pour un autre ordinateur. « Tout remettre à zéro » revient à 8 montres sans noms ni photos.
- **Réglages** sur une page à part : état de toutes les montres (batterie, firmware, Wi-Fi), page public, raccourcis clavier, simulateur, installation USB, mot de passe.
- **Mode Show** : un bouton qui masque et verrouille tout ce qui ne sert pas pendant le spectacle. L'historique se replie à part. Les raccourcis clavier (1–9…) se désactivent dans Réglages › Régie.
- **Page public** : marges réglables (TV qui coupe les bords) et titre en haut, en option.
- **Installation USB des montres neuves** : branche une montre, Improlex installe le firmware et les Wi-Fi tout seul. Mac et Windows, rien d'autre à installer.
- Le firmware ne contient plus aucun mot de passe Wi-Fi : ils sont saisis dans Improlex et restent sur ton ordinateur.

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
| **Régie** (s'ouvre toute seule) | Choisir un ou plusieurs participants, taper le message (il doit tenir sur l'écran de la montre ; le compteur le dit), Entrée pour envoyer. Raccourcis : **1–9** = choisir une montre (**10–14** : taper les deux chiffres), **0** = toutes, **Échap** = aucune. ✎ sur une case : nom, photo, musicien. |
| **Public** (lien en haut de la Régie) | À mettre sur l'écran ou le projecteur de la salle. **Double-clic = plein écran.** |
| **Simulateur** (lien en haut de la Régie) | Des montres virtuelles, **pour faire une démo sans les vraies montres**. |

### Préparer un spectacle
1. **Montres affichées** (en haut de la Régie) : le nombre de participants, musicien compris.
2. ✎ sur chaque case : nom, photo, et « Musicien » pour les musiciens.
3. **Setups** › **Enregistrer l'actuel** sous un nom. Le jour du spectacle : **Charger**. **Exporter** / **Importer** pour passer d'un ordinateur à l'autre.
4. Pendant le spectacle : **Show**. Pour en sortir : **Quitter le Show**.

### Démo rapide sans montres
1. Lance Improlex.
2. Ouvre **Simulateur** dans un onglet (choisis le nombre de montres en haut), et **Public** dans un autre.
3. Depuis la **Régie**, envoie un message et regarde-le arriver sur l'écran public puis sur la montre simulée.

### Options
- **Animation public** (sous le message) : le message apparaît en grand avec les photos des destinataires, puis vole vers leurs cases.
- **Révélation public** (sous le message) : la montre reçoit le message seulement quand il atterrit sur l'écran public.
- **Réglages › Page public** : marges (si la TV coupe les bords) et titre en haut de l'écran.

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
2. Dans la Régie : **Réglages** › **Déposer un firmware.bin…**, puis sélectionne les montres et clique sur **Mettre à jour**.
3. Chaque montre doit être branchée ou à 50 % de batterie minimum. Elle redémarre toute seule (~30 s).
