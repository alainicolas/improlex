# Guide de la Régie

Pour la personne à la régie, de la préparation au soir du spectacle. Pour installer le Wi-Fi et les montres, va voir [Matériel](materiel.md). En cas de problème : [Dépannage](depannage.md).

- [Les pages](#les-pages)
- [Préparer un spectacle](#préparer-un-spectacle)
- [Pendant le spectacle](#pendant-le-spectacle)
- [Page public](#page-public)
- [Régie sur téléphone](#régie-sur-téléphone)
- [Options d'affichage](#options-daffichage)
- [Mot de passe](#mot-de-passe)
- [Simulateur](#simulateur)
- [Où sont les données](#où-sont-les-données)

## Les pages

| Page | Adresse | À quoi elle sert | Mot de passe |
|---|---|---|---|
| Régie | `/admin` | Choisir les montres, envoyer, régler | oui |
| Page public | `/public` | Écran de la salle | non |
| Simulateur | `/sim` | Montres virtuelles, pour tester sans matériel | oui |
| Installation USB | `/install` | Installer des montres neuves ([Matériel](materiel.md#installer-une-montre-neuve)) | oui |

L'adresse complète est `http://localhost:47800/admin` sur l'ordinateur qui fait tourner Improlex. Si le port 47800 est pris, Improlex prend le suivant libre (jusqu'à 47809) : la fenêtre du serveur affiche l'adresse exacte.

## Préparer un spectacle

### Nombre de montres

**Réglages › Montres › Montres affichées** : de 1 à 14, musiciens compris. La Régie et la page public affichent les montres 1 à N.

Une montre allumée avec un numéro plus grand ne reçoit rien. La Régie l'indique sous les montres : « Connectée mais non affichée : 9 ».

### Noms, photos, musiciens

Clique sur ✎ en haut à droite d'une case :

1. **Choisir une photo…** : l'image est recadrée en carré. **Retirer la photo** l'enlève.
2. **Nom affiché** : visible dans la Régie et sur la page public (40 caractères au plus).
3. **Musicien** : coche pour un musicien. Il y en a autant que tu veux.
4. **Enregistrer**.

Sans photo, la case montre les initiales du nom.

### Disposition

La Régie et la page public ont la même disposition. Les montres sont rangées par numéro, et les musiciens toujours dans la colonne de droite.

Avec un nombre impair de montres (3 ou plus), la dernière occupe toute la hauteur à droite. C'est le dernier musicien s'il y en a un.

### Émoticônes

Une émoticône est une image en couleur envoyée à la place du texte. Elle s'affiche en plein écran sur la montre et sur la page public.

- **Bibliothèque** : **Réglages › Bibliothèque d'émoticônes › Voir la bibliothèque**. Elle contient les 36 émoticônes de base, qu'on ne peut pas modifier, et tes images.
- **Importer une image** : **Importer une image…**, ou glisse le fichier sur la carte. Choisis **Entière** (image complète sur fond noir) ou **Plein écran** (centre recadré), donne un nom, puis **Importer**.
- **Banque** : la grille qui s'ouvre dans la Régie. **Réglages › Banque d'émoticônes › Banque active** choisit celle du spectacle. Les montres chargent ses images par le Wi-Fi.
- **Créer une banque** : **Gérer les banques › Nouvelle banque**, ou **Dupliquer** une banque existante. La banque « Base » (24 émoticônes) ne se modifie pas : duplique-la.
- **Modifier une banque** : 36 cases au plus, 6 par rangée. Glisse pour réordonner, ✕ pour retirer, clic dans la bibliothèque pour ajouter. **Ajouter une case vide** commence une nouvelle rangée.

Une montre ne garde que 50 images importées en plus des 36 de base. Change de banque à l'avance, pas juste avant d'envoyer : les montres ont besoin de quelques secondes par image.

### Setups

Un setup est un spectacle préparé : noms, photos, musiciens, nombre de montres, titre de la page public et banque d'émoticônes active. Tout est dans **Réglages › Setups**.

| Action | Effet |
|---|---|
| **Enregistrer l'actuel** | Enregistre la situation sous un nom. Même nom : le setup est mis à jour. |
| **Charger** | Remplace la situation actuelle par celle du setup. |
| **Exporter** | Télécharge le setup dans un fichier, photos comprises, pour un autre ordinateur. |
| **Importer un fichier…** | Ajoute un setup exporté. S'il existe déjà, Improlex demande s'il faut le remplacer. |
| **Tout remettre à zéro** | 8 montres « Participant 1 » à « Participant 8 », sans photo, sans musicien, sans titre. Les setups sont gardés. |

Les images de la banque ne sont pas dans le fichier exporté. Sur l'autre ordinateur, une banque du même nom doit exister ; sinon la banque active ne change pas.

### Page public

**Réglages › Page public** :
- **Marges** (0 à 15 %) : si la TV ou le projecteur coupe les bords.
- **Titre** en haut de l'écran, puis **Appliquer**. Vide : pas de titre.

Les deux s'appliquent tout de suite sur la page public ouverte.

## Pendant le spectacle

### Envoyer un message

1. Clique sur les montres destinataires. **Tout sélectionner** les prend toutes.
2. Tape le message. Le compteur dit s'il tient sur l'écran de la montre (12 colonnes × 8 lignes) ; sinon il affiche « Trop long pour l'écran de la montre ».
3. Appuie sur **Entrée** ou **Envoyer**. **Maj + Entrée** va à la ligne.

Si tu tapes avant de choisir, le message est gardé. La Régie te demande d'abord les destinataires.

### Raccourcis clavier

| Touche | Effet |
|---|---|
| **1** à **9** | Sélectionne ou désélectionne la montre |
| **1** puis **0** à **4**, vite | Montres 10 à 14 |
| **0** | Toutes, ou aucune si elles le sont déjà |
| **Échap** | Tout désélectionner |
| Une lettre | Part directement dans le message |
| **Entrée** | Envoyer |
| **Maj + Entrée** | Retour à la ligne |

Dans le champ du message, les chiffres sélectionnent tant que le message est vide. Ensuite, ils s'écrivent. Pour désactiver les raccourcis : **Réglages › Régie › Raccourcis clavier**.

### Envoyer une émoticône

1. Clique sur **Émoticônes**, à côté du message.
2. Choisis l'image : clic, ou flèches puis **Entrée**. Elle remplace le texte.
3. Appuie sur **Entrée** ou **Envoyer**.

**Échap**, **Retour arrière** ou ✕ reviennent au texte, qui n'a pas été effacé. Un **!** sur une image : une montre sélectionnée ne l'a pas encore, elle n'affichera rien.

![Grille d'émoticônes ouverte dans la Régie](img/emoticones.png)

### État d'une montre

| Ce que tu vois | Ce que ça veut dire |
|---|---|
| Pastille verte | Connectée, dernier message reçu |
| « ✓ reçu » | La montre a affiché le message |
| « … envoi », pastille orange | Pas encore confirmé. Une montre hors ligne le recevra à sa reconnexion. |
| « révélation… » | Message retenu jusqu'à son arrivée sur la page public |
| « Hors ligne », pastille rouge | Montre éteinte, hors de portée ou sans Wi-Fi |
| « ✗ absente » | La montre n'a pas cette émoticône : elle n'a rien affiché |
| « numéro en double » | Deux montres ont le même numéro ([Dépannage](depannage.md#numéro-en-double)) |
| Batterie en rouge | Moins de 20 % |
| « · en charge » | Câble branché |
| « simulateur » | Montre virtuelle |

Survole la pastille pour lire l'explication.

### Effacer

**Effacer l'écran** efface les montres sélectionnées et leur case sur la page public. Un message en cours d'animation est annulé : la salle ne le voit pas.

### Mode Show

**Show** verrouille la Régie pour le spectacle. Restent : les montres, **Tout sélectionner**, **Effacer l'écran**, le message et **Envoyer**.

Disparaissent : **Page public**, **Réglages**, les ✎, les options d'animation et l'aide du clavier. L'historique se replie. **Quitter le Show** demande confirmation.

Le mode Show reste actif si tu recharges la page.

### Historique

**⟨ Historique**, à droite, montre les 50 derniers messages : heure, destinataire, et ✓ (reçu), … (en attente) ou ✗ absente. Il est replié au départ.

Le journal complet est dans le dossier `logs/` ([Où sont les données](#où-sont-les-données)).

## Page public

La page de la salle. Ouvre-la avec **Page public** en haut de la Régie, sur l'écran ou le projecteur. **Double-clic** : plein écran.

Sur un autre appareil du même Wi-Fi, ouvre l'adresse affichée en haut des **Réglages** (`http://192.168.….:47800/public`). Pas de mot de passe.

![Page public pendant une révélation](img/public-revelation.png)

- Chaque montre affichée a sa case, photo et nom. Les montres hors ligne restent affichées.
- Chaque message prend une couleur, parmi 8 qui tournent. La case s'allume 20 s, puis garde un contour coloré jusqu'à 1 min.
- Le pointeur de la souris est masqué.
- Si le serveur ne répond plus, « connexion au serveur… » apparaît en bas à droite au bout de 5 s.

### Animation et révélation

Deux cases sous le message, dans la Régie :

- **Animation public** (activée par défaut) : le message apparaît en grand avec les photos des destinataires, puis vole vers leurs cases. Plus il est long, plus il reste : de 3,5 à 12 s.
- **Révélation public** : la montre reçoit le message seulement quand il atterrit sur la page public. Le comédien le découvre en même temps que la salle.

Les envois rapprochés font la queue, et les suivants restent moins longtemps au centre. La case d'un musicien bat doucement à l'arrivée de son message.

Sans page public ouverte, la révélation est ignorée : les montres reçoivent tout de suite.

## Régie sur téléphone

1. Connecte le téléphone au même Wi-Fi que l'ordinateur.
2. Ouvre l'adresse affichée en haut des **Réglages**, en remplaçant `/public` par `/admin`.
3. Saisis le mot de passe.

Les montres passent sur 2 colonnes, faites pour le doigt. Toucher une montre n'ouvre pas le clavier. Avec **Mini régie**, 3 montres tiennent sur une ligne : tu en vois plus sans faire défiler.

![Régie sur téléphone](img/regie-telephone.png)

## Options d'affichage

| Option | Où | S'applique à |
|---|---|---|
| **Animation public**, **Révélation public** | Sous le message | Toutes les Régies |
| **Raccourcis clavier** | Réglages › Régie | Toutes les Régies |
| **Émoticônes** (bouton à côté du message) | Réglages › Régie | Toutes les Régies |
| **Mini régie** : cases compactes | Réglages › Régie › Sur ce navigateur | Ce navigateur |
| **Message en haut** : au-dessus des montres | Réglages › Régie › Sur ce navigateur | Ce navigateur |
| **Thème clair** (pas la page public ni le simulateur) | Réglages › Régie › Sur ce navigateur | Ce navigateur |
| **Show**, historique ouvert ou replié | Régie | Ce navigateur |
| **Marges**, **Titre** | Réglages › Page public | Page public |

## Mot de passe

Le mot de passe protège la Régie, le simulateur et l'installation USB. Jamais la page public ni les montres. Au départ, c'est **improlex**.

Dans **Réglages › Accès** :
- Tape un nouveau mot de passe (4 caractères au moins), puis **Enregistrer**. Les autres appareils connectés devront le saisir à nouveau.
- Décoche **Demander un mot de passe** pour le supprimer. Toute personne sur le Wi-Fi pourra alors ouvrir la Régie.
- **Se déconnecter** ferme la session de ce navigateur. Sinon, elle dure 90 jours.

Mot de passe oublié : [Dépannage](depannage.md#mot-de-passe-oublié).

## Simulateur

Des montres virtuelles dans le navigateur, pour répéter ou faire une démo sans matériel. **Réglages › Simulateur › Ouvrir le simulateur**.

![Simulateur avec trois montres](img/simulateur.png)

- **Montres** : combien de montres simulées (3 par défaut). Elles prennent les numéros 1, 2, 3…
- **Taille** : **Taille réelle (1,54")**, **240 px** ou **Grand**.
- **bip à la réception** : un son à chaque message.

Elles se comportent comme de vraies montres et ont toutes les émoticônes. Une vraie montre garde toujours son numéro : la montre simulée affiche alors « Numéro 2 pris par une vraie montre ».

Pour une démo : Régie, page public et simulateur dans trois fenêtres côte à côte.

## Où sont les données

Improlex enregistre tout, tout seul :
- Mac : dossier **Documents › Improlex** ;
- Windows : à côté de **Improlex.exe**.

| Fichier ou dossier | Contenu |
|---|---|
| `improlex-config.json` | Réglages, noms, mot de passe, Wi-Fi des montres |
| `photos/` | Photos des participants |
| `setups/` | Setups enregistrés |
| `emoticones/` | Images importées et banques |
| `logs/` | Journal de chaque soirée : envois, connexions, batteries |

Pour passer sur un autre ordinateur, utilise **Exporter** dans les setups. Ne partage pas `improlex-config.json` : il contient les mots de passe Wi-Fi.
