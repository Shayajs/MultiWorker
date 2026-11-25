# Compte rendu — worker local, master léger

24 novembre 2026. Note de départ. L’état du projet est dans [README.md](../README.md). Plusieurs choix décrits ici ont changé : les clients récents passent par ViaVersion, et les PC se rejoignent par le relais du VPS.

Ce document fige les idées du premier jour. Il ne contient aucun déploiement.

## Modèle retenu

Le client Minecraft et le worker sont deux processus en parallèle sur la machine du joueur. Ils ne partagent pas la même instance Java.

Le joueur se connecte à son serveur local. Ce serveur est le worker : il calcule les chunks de ce joueur et parle au master. Le master ne reçoit aucun joueur. Il tient le registre de propriété des chunks et stocke les fichiers du monde. La cible du master est un Raspberry Pi.

```mermaid
flowchart LR
  client[Client_Minecraft]
  worker[Worker_local]
  master[Master_Pi]
  client --> worker
  worker --> master
```

Séparer les deux processus est le point observé sur une machine à plusieurs cœurs : le client graphique et le serveur intégré du solo partagent un seul processus et un seul ramasse-miettes. Un serveur lancé à côté isole ce coût. Ici, ce serveur local reste celui du joueur. Personne n’est déplacé vers la machine d’un autre.

## Proxy de charge

Le proxy intégré de MultiPaper, ainsi que Velocity ou BungeeCord utilisés comme répartiteurs, envoient le joueur vers le worker le moins chargé. Ce comportement sert un cluster de machines d’hébergement. Il contredit le modèle : le joueur doit rester sur le worker de sa propre machine.

Ces proxys existent et fonctionnent pour un autre usage. Ils ne sont pas le point d’entrée de ce projet. Le master peut tourner sans port de proxy joueur. Les workers ouvrent eux-mêmes la connexion vers le master, par défaut sur le port `35353`.

## MultiPaper, ce qui est déjà là

Référence : [MultiPaper](https://github.com/MultiPaper/MultiPaper), site [multipaper.io](https://multipaper.io/). État lu le 24 novembre 2026 sur la branche `main`.

- Fork Purpur de **Minecraft 1.20.1**, décrit par le projet comme bêta publique. `gradle.properties` fixe `mcVersion = 1.20.1` et `masterVersion = 2.12.3`.
- Le client doit donc être en **1.20.1**. Les demandes de portage vers 1.20.4 et 1.21.x sont ouvertes et sans build correspondant. Le 11 mars 2025, l’auteur du projet a confirmé l’absence de version 1.20.4 ([issue 408](https://github.com/MultiPaper/MultiPaper/issues/408)).
- Licence : serveurs en GPLv3, **MultiPaper-Master en MIT**. Compilation annoncée avec un JDK 17.
- Le master ne fait pas de physique. Il lit et écrit les fichiers du monde (`region`, données joueurs) et décide qui a le droit de ticker un chunk. La règle livrée est le premier verrou obtenu.
- Un worker qui a besoin d’un chunk le demande au master. Si un autre worker le possède déjà, le master renvoie vers cet autre worker pour obtenir la copie à jour.
- Un chunk chargé hors distance de simulation peut rester en mémoire sans propriétaire, donc sans tick.
- Un worker abonné reçoit les changements de blocs des chunks qu’il voit.
- Les joueurs présents sur un autre worker apparaissent comme des joueurs externes. Les commandes de diagnostic sont `/servers`, `/slist`, `/mpdebug` et `/mpmap`.
- Les distances vanilla se règlent sans fork : `view-distance` pour ce que le serveur envoie, `simulation-distance` pour ce qu’il tick. Le rayon d’affichage plus loin reste un choix du client, dans la limite de ce que son worker lui a envoyé.
- Un usage proche du nôtre est déjà rapporté : une instance MultiPaper près de chaque joueur, la synchro se faisant entre serveurs plutôt qu’entre un serveur central et des clients lointains ([issue 415](https://github.com/MultiPaper/MultiPaper/issues/415), mars 2025, build cité `MultiPaper-1.20.1-56`).

## MultiPaper, ce qui n’est pas là

- Élection du worker selon le CPU ou le ping. Le master accorde le tick au premier demandeur.
- Quatre rayons distincts codés comme tels. On ne dispose que des réglages vanilla de vue, de simulation et de portée de suivi des entités.
- Vérification cryptographique des chunks générés, anti-triche sur les deltas, bascule automatique d’une zone dense vers une machine centrale.
- Worker fusionné dans le processus du client graphique.
- Version de jeu au-delà de 1.20.1.
- Plugins Bukkit qui gardent leur état uniquement en mémoire locale. L’API MultiPaper et une base externe sont le chemin prévu par le projet pour l’état partagé. Ce n’est pas le sujet de cette étape.

Le regroupement de joueurs au même endroit reste la limite structurelle : un seul worker tick les chunks de la zone, les autres ne font que s’abonner.

## Adresse annoncée par le worker

L’[issue 415](https://github.com/MultiPaper/MultiPaper/issues/415) établit un point absent de la documentation officielle : l’adresse et le port de `server.properties` sont aussi l’adresse à laquelle les autres workers cherchent ce pair.

Si deux workers annoncent `127.0.0.1`, chacun cherche l’autre sur sa propre machine, invalide la connexion et peut remplir le disque de logs. Les deux pairs doivent donc annoncer une adresse mutuellement joignable.

Conséquence pour ce modèle : le client local et les autres workers doivent viser la même adresse atteignable, par exemple l’adresse du réseau virtuel de la machine. Annoncer uniquement localhost suffit pour un essai sur une seule machine, et casse la synchro dès que les workers sont sur deux maisons.

## Images Docker, plus tard

Le dépôt [noevidenz/multipaper-docker](https://github.com/noevidenz/multipaper-docker) publie `noevidenz/multipaper-master` et `noevidenz/multipaper`. Le tag `1.20` contient des images `linux/amd64`, `linux/arm64` et `linux/arm/v7`. Le manifeste `1.20` du master a été poussé pour la dernière fois le **23 août 2024**. Le tag `edge` est plus ancien encore (octobre 2023). Ces images sont une base possible pour un essai ultérieur, y compris un master sur Pi 64 bits. Elles ne sont pas lancées dans cette étape.

Le Pi est dimensionné pour le master, qui ne tick pas le jeu. Chaque worker est une JVM Purpur complète : il reste sur le PC du joueur.

## Deux maisons

Les workers initient la connexion vers le master. Le Pi n’a pas à ouvrir de session entrante vers les box des joueurs. Le port `35353` du master doit être joignable par ces workers.

La synchro des chunks et des entités, elle, est directe entre workers. Deux box résidentielles ne s’acceptent en général pas de connexions entrantes. Un réseau virtuel du type Tailscale ou WireGuard donne à chaque worker une adresse stable que les autres peuvent joindre, et c’est cette adresse qui doit figurer dans `server.properties`. Velocity n’entre pas dans ce rôle.

## Autres bases, laissées de côté

Elles existent et sont plus récentes. Elles ne donnent pas un monde vanilla déjà distribué.

- **Gate** (Go, Minekube) est un proxy léger, encore publié en novembre 2026, du protocole 1.8 jusqu’aux versions récentes. C’est un aiguilleur de connexions, pas un maître de chunks.
- **Minestom** est une bibliothèque Java de serveur, sans code Mojang et sans gameplay vanilla fourni. La mécanique, la génération et les entités sont à écrire.
- **Pumpkin** (Rust) vise un serveur vanilla plus léger et suit les versions récentes, encore annoncé comme préversion, sans propriété de chunks entre machines.
- **Valence** (Rust) est un cadre de serveur incomplet pour ce besoin.

Repartir de l’une d’elles recode le jeu. MultiPaper 1.20.1 est la brique qui couvre déjà le master, le verrou de chunk et la synchro. Le gel de version est le prix de ce choix.

## Après ce document

Rien de ceci n’est à construire tant que ce compte rendu n’est pas le point de départ versionné.

1. Sur un seul PC, deux workers locaux et deux clients 1.20.1, chacun branché sur son worker, pour voir le partage de chunks avec `/mpdebug`.
2. Ensuite seulement, le master sur le Pi et un worker par PC de joueur, avec une adresse de pair joignable des deux côtés.
