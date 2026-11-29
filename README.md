# MultiWorker

![Logo MultiWorker](apps/frontend/src/assets/images/logo.png)

MultiWorker fait jouer plusieurs PC sur le même monde Minecraft, chacun sur sa machine. Le jeu ne tourne pas sur le serveur distant. Il tourne à côté du client, sur le PC du joueur. Le serveur distant ne fait que garder la carte et dire quel PC possède quel chunk.

La version du programme est **0.8.5**. Le journal des versions est dans [CHANGELOG.md](CHANGELOG.md), et dans la fenêtre, derrière le livre en haut à droite. Le monde est **Minecraft 1.20.1**, via MultiPaper. Un client plus récent peut se connecter. L’affichage est alors parfois faux. Le client 1.20.1 enlève ces artefacts.

Le dépôt contient le secret partagé entre les PC et le serveur. Il reste privé.

## Les trois pièces

| Pièce | Où | Rôle |
| --- | --- | --- |
| Client | PC du joueur | Minecraft. Il se connecte à `localhost` et au port affiché dans la fenêtre. |
| MultiWorker | Même PC | Lance le worker Java, récupère la carte et les plugins, propose les mises à jour. |
| VPS `51.38.36.52` | Machine distante | Master, relais, liste des plugins, fichiers de la carte. Aucun joueur n’y entre. |

Le master écoute le port `35353`. Les workers ouvrent eux-mêmes cette connexion. Le VPS n’a pas besoin d’entrer dans la box du joueur pour le master.

Les chunks, eux, passent d’un PC à l’autre. Une box refuse en général cette entrée. Le relais du VPS, port `35354`, reçoit chaque worker et ouvre pour lui un port public. Les autres PC passent par ce port. Le calcul du port est stable : `26000` plus un nombre tiré du nom de la machine, entre 0 et 1999. La fenêtre affiche l’adresse locale, par exemple `localhost:27605`.

| Service | Port | Usage |
| --- | --- | --- |
| Master MultiPaper | `35353` | Propriété des chunks et fichiers du monde |
| Relais | `35354` | Les PC s’annoncent ici |
| Fichiers | `8090` | Plugins, régions, exécutable |
| API | `59971` | Version, seed, plugins, joueurs en ligne |

Le monde de cette partie est celui du master, dans `/home/ubuntu/multipaper-master/data` sur le VPS. Il est séparé de l’ancien serveur Paper. Cet ancien serveur reste éteint : son port `25565` est pris par le relais.

## Jouer

1. Lancer `MultiWorker.exe`. Le dossier habituel est `C:\Users\espin\MultiWorker`.
2. La ligne **En jeu** montre qui est déjà dans la partie. **Personne** veut dire qu’aucun worker n’a de joueur connecté.
3. **Demarrer** lance le serveur local. Au premier lancement, le programme télécharge Java 21 et le jar MultiPaper 1.20.1.
4. **Ouvrir** lance Minecraft. L’adresse à rejoindre est celle de la case **Jeu**.
5. **Eteindre** arrête le serveur local. **Fermer** quitte la fenêtre.

Le compte Minecraft doit être premium : le mode en ligne est actif. Le vol est autorisé, parce que le point d’apparition est en l’air. La personne qui joue sur ce PC devient administrateur de son serveur : `/tp`, `/setwarp`, `/warp`. Un warp posé ici reste sur ce PC.

Un ami garde son propre exe et son propre port. Les deux PC voient la même carte. Chacun joue sur sa machine.

## Fenêtre

| Case | Contenu |
| --- | --- |
| En jeu | Noms des joueurs déjà connectés, toutes machines confondues |
| Nom | Nom du PC |
| Jeu | Adresse locale à donner à Minecraft |
| Serveur | `en cours`, `bibliotheques` pendant un téléchargement, ou `arrêté` |
| Carte | Seed une fois la carte reçue |
| Plugin | Liste des plugins et la raison de chacun |

**Parametres** ouvre les réglages du PC : la RAM, la distance de rendu, la distance de simulation, ViaVersion, ViaBackwards et le relais. Ces distances sont prises en compte au prochain **Demarrer**. Le bloc Serveur rappelle le monde, le seed, le mode en ligne, le vol et le master. ViaVersion et ViaBackwards restent cochées.

## Carte

La carte ne part plus en un seul bloc pour la version actuelle. Le VPS publie la liste des fichiers `.mca` et des `level.dat`, avec la taille et la date. Le PC ne télécharge un fichier que s’il manque, ou si la taille ou la date a changé. Un fichier disparu du master est retiré du PC.

La première récupération d’une carte déjà grande prend le temps de ces fichiers. Ensuite, seule la région modifiée circule.

Un changement de seed arrête le serveur local, efface `world`, `world_nether` et `world_the_end`, puis ramène les fichiers du nouveau monde. La case **Carte** affiche le numéro du seed.

Les versions déjà installées continuent d’utiliser `/world.zip`. Ce zip reste disponible pour elles. La version 0.5.8 ne le télécharge plus.

## Mise à jour

Au démarrage, si le VPS a un exe plus récent, le bouton affiche **Installer**. Rien ne s’installe tout seul.

Le clic arrête le jeu, enregistre le nouvel exe sous `MWUpdate.exe`, vérifie son empreinte, puis lance un `cmd` caché. Ce cmd attend que le programme se ferme, renomme `MultiWorker.exe` en `MWOld.exe`, renomme `MWUpdate.exe` en `MultiWorker.exe`, et le relance. Windows refuse de renommer un programme encore ouvert : ce cmd est le programme externe qui le fait. Il n’y a pas d’exe d’installation séparé.

L’exe publié est `http://51.38.36.52:8090/files/MultiWorker.exe`. L’empreinte est dans l’API.

## Compiler

Depuis WSL, à la racine du dépôt :

```sh
bash compiler.sh
```

Le script attend Go, Wails, Node, et un MinGW dans `~/mingw-root`. Il produit `apps/build/bin/MultiWorker.exe`, le copie dans `PC/`, puis dans `C:\Users\espin\MultiWorker` si ce dossier existe. Si la fenêtre est ouverte, cette dernière copie échoue : le fichier est verrouillé. On publie alors l’exe sur le VPS, et le bouton **Installer** fait le remplacement.

Le relais Linux se construit à part :

```sh
cd relay
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o multipaper-relay .
```

Sur le VPS, le binaire actif est `/home/ubuntu/multipaper-relay/multipaper-relay`. On le remplace en déposant le fichier à côté, en arrêtant le conteneur, puis en le remettant en route. Le conteneur monte ce fichier : on n’écrase pas le binaire pendant qu’il tourne.

La liste des plugins est `base/plugins.json`. Le même fichier est lu en direct sur le VPS, dans `/home/ubuntu/multipaper-base/plugins.json`. Un jar obligatoire est téléchargé, vérifié, et forcé dans `plugins/`. S’il change, le PC remplace le fichier. Un jar qui n’est plus dans la base, ou marqué `remove`, est retiré de `plugins/` et de `plugins-off`. Si Java tourne encore, le nouveau jar attend le prochain **Demarrer**. Les maisons, les compétences et les métiers d’un joueur partent depuis le PC où il joue. MariaDB, sur le VPS, en garde chaque version. Un fichier de compétences plus pauvre est refusé. Les fichiers des monstres ne sont plus recopiés, pour éviter les doublons. La carte reste dans les fichiers du monde.

## Dossiers

```
apps/          Fenêtre Windows, Wails. Le code Go et l’interface.
apps/frontend  Écran : cases, boutons, logo, police pixel.
relay/         Relais, API, envoi des fichiers, et MariaDB des données joueur.
base/          plugins.json, la liste servie aux PC.
docs/          Note d’architecture du 24 novembre, et l’ancien essai Docker.
PC/            Copie locale de l’exe. Git l’ignore.
Server/        Données d’un ancien essai local. Git les ignore.
compiler.sh    Construction de l’exe Windows.
```

`docs/compte-rendu.md` fixe le choix de MultiPaper. Plusieurs phrases y sont dépassées : le client peut être plus récent que 1.20.1, et les PC se joignent par le relais du VPS. Ce README est l’état actuel.

`docs/compose-local.yaml` est l’essai Docker sur le PC de développement. Il est arrêté. La partie se joue avec l’exe Windows.

## Ce que Git laisse dehors

Les mondes, les jars, les logs, les exe, le runtime Java et `node_modules` restent sur la machine. Un clone récupère le code, le logo, la police et `plugins.json`. Le premier **Demarrer** sur un PC neuf retélécharge Java, MultiPaper et les plugins.

## Limites

- Le serveur de jeu est en 1.20.1. Un plugin prévu pour 1.21 ne se charge pas. TimberFall et Aeternum Seasons sont dans la liste seulement pour être retirés.
- Simple Voice Chat parle à une seule version de client. Deux PC ne s’entendent pas à travers le relais, qui ne transporte que le TCP de Minecraft.
- Le master ne doit pas lancer le proxy joueur intégré. Ce proxy enverrait les gens sur le PC le moins chargé, au lieu de les laisser sur le leur.
- Ouvrir le port `35353` au public permet à n’importe qui d’ajouter un worker. Le secret du relais limite l’annonce des ports, pas l’arrivée sur le master.
