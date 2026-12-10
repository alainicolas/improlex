## Nouveautés de cette version
- **Installation USB des montres neuves** (page Installation USB) : branche une montre, StageWatch installe le firmware et les Wi-Fi tout seul. Mac et Windows, rien d'autre à installer.
- Le firmware ne contient plus aucun mot de passe Wi-Fi : ils sont saisis dans StageWatch et restent sur ton ordinateur.
- **Réglages des montres sans câble** (bouton ⚙ Réglages montres) : 3 réseaux Wi-Fi, luminosité, **mise à jour du firmware par le Wi-Fi**.
- Vibration plus marquée mais discrète (3 impulsions, intensité 50 %).
- Montres : 1 s d'appui pour allumer, menu « numéro » qui se ferme seul, logo sur l'écran d'info.
- Écran public pensé pour le projecteur : plus contrasté, montres hors ligne masquées, révélation dont la durée s'adapte à la longueur du message.
- Admin épuré, raccourcis clavier (1–8, 0 = toutes, Échap, Entrée), envoi possible en tapant le message avant de choisir.

## Télécharger

| Ton ordinateur | Fichier |
|---|---|
| Mac récent (puce **Apple M1, M2, M3, M4…**) | **StageWatch-Mac-Apple-Silicon.zip** |
| Mac plus ancien (processeur **Intel**) | StageWatch-Mac-Intel.zip |
| **Windows** 10 / 11 | StageWatch-Windows.zip |

Pas sûr pour le Mac ? Menu  › *À propos de ce Mac* : si tu lis « Puce Apple », prends Apple Silicon. Si tu lis « Processeur Intel », prends Intel.

Rien à installer, pas besoin d'Internet.

## Lancer

### Mac
1. Double-clic sur le `.zip`, puis glisse **StageWatch** dans *Applications* (ou laisse-le où tu veux).
2. **La première fois seulement** : macOS bloque les apps téléchargées.
   - Double-clic sur StageWatch. Une alerte dit que l'app ne peut pas être vérifiée : clique sur **Terminé** (ou OK).
   - Ouvre **Réglages Système › Confidentialité et sécurité**, descends en bas, et clique sur **Ouvrir quand même** à côté de « StageWatch ».
   - Confirme. Les fois suivantes, un simple double-clic suffit.
3. Une fenêtre Terminal s'ouvre (c'est le serveur, **laisse-la ouverte**), puis le navigateur s'ouvre sur l'interface du dirigeant.
4. Si le Mac demande d'autoriser les connexions réseau, clique sur **Autoriser** (sinon les montres ne pourront pas se connecter).

Pour arrêter : ferme la fenêtre Terminal.

### Windows
1. Clic droit sur le `.zip` › **Extraire tout**, puis double-clic sur **StageWatch.exe**.
2. **La première fois seulement** : Windows affiche « Windows a protégé votre ordinateur ». Clique sur **Informations complémentaires**, puis **Exécuter quand même**.
3. Le pare-feu demande l'accès au réseau : coche **Réseaux privés** et clique sur **Autoriser**.
4. Une fenêtre noire s'ouvre (c'est le serveur, **laisse-la ouverte**), puis le navigateur s'ouvre.

Pour arrêter : ferme la fenêtre noire.

## Utiliser

| Page | À quoi ça sert |
|---|---|
| **Dirigeant** (s'ouvre tout seul) | Choisir un ou plusieurs participants, taper le message (il doit tenir sur l'écran de la montre ; le compteur le dit), Entrée pour envoyer. Raccourcis : **1–8** = choisir une montre, **0** = toutes, **Échap** = aucune. ✎ sur une case pour changer le nom ou la photo. |
| **Public** (lien en haut de la page Dirigeant) | À mettre sur l'écran ou le projecteur de la salle. **Double-clic = plein écran.** |
| **Simulateur** (lien en haut de la page Dirigeant) | Des montres virtuelles, **pour faire une démo sans les vraies montres**. |

### Démo rapide sans montres
1. Lance StageWatch.
2. Ouvre **Simulateur** dans un onglet (choisis le nombre de montres en haut), et **Public** dans un autre.
3. Depuis **Dirigeant**, envoie un message et regarde-le arriver sur l'écran public puis sur la montre simulée.

### Options (sous la zone de message)
- **Animation public** : le message apparaît en grand avec les photos des destinataires, puis vole vers leurs cases.
- **Révélation public** : la montre reçoit le message seulement quand il atterrit sur l'écran public.

Les noms, les photos et l'historique sont enregistrés automatiquement : dans `Documents/StageWatch` sur Mac, et à côté de `StageWatch.exe` sur Windows.

## Avec les vraies montres
Le laptop et les montres doivent être sur **le même Wi-Fi en 2,4 GHz**. Les montres trouvent le laptop toutes seules.

### Installer des montres neuves (câble USB)
1. Lance StageWatch et ouvre **Installation USB** (lien en haut de la page Dirigeant).
2. Saisis le ou les Wi-Fi (3 au maximum) et clique sur **Enregistrer**.
3. Branche une montre avec un câble USB-C de **données**, allume-la et touche l'écran. Elle est installée automatiquement (~30 s). Branche la suivante.
4. Donne son numéro à chaque montre avec la couronne : appui long, appuis courts jusqu'au bon numéro, appui long.

Sous Windows, si rien ne se passe au branchement, essaie un autre câble ou un autre port USB.

### Mettre à jour les montres (sans câble)
Pour des montres qui ont déjà le firmware 0.2.7 ou plus récent (avant : branche-les une fois sur Installation USB) :
1. Télécharge **StageWatch-firmware.bin** ci-dessous.
2. Dans la page Dirigeant : **⚙ Réglages montres** › **Déposer un firmware.bin…**, puis sélectionne les montres et clique sur **Mettre à jour**.
3. Chaque montre doit être branchée ou à 50 % de batterie minimum. Elle redémarre toute seule (~30 s).
