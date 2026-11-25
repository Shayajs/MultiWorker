# Catalogue

Le monde tourne sur MultiPaper 1.20.1. Chaque joueur a le jeu sur son propre PC. Le VPS garde la carte et dit quel PC possède quel chunk. Un plugin se charge sur ces PC. Un mod Forge ou Fabric ne se charge pas : il faudrait un autre serveur, et le même mod chez tout le monde.

Trois sorts pour ce qui suit.

- **Installé.** Déjà dans la liste, téléchargé par MultiWorker.
- **Plugin.** Peut tourner ici. S’il range ses données dans un fichier à lui, ce fichier reste sur le PC qui l’a écrit. Le chunk, lui, passe d’un PC à l’autre. Une machine, une maison, une quête ou un coffre d’argent notés seulement dans ce fichier ne suivent pas le chunk.
- **Mod ou datapack.** Change la partie pour de vrai, et ne se pose pas sur ce serveur.

## Déjà installés

| Nom | Effet |
| --- | --- |
| ViaVersion | Les clients plus récents que 1.20.1 entrent |
| ViaBackwards | Les clients plus anciens entrent, jusqu’à la 1.9 |
| Chunky | Prépare les chunks à l’avance |
| Harbor | La nuit passe quand des joueurs dorment |
| Simple Voice Chat | Voix de proximité. Un seul protocole : un client d’une autre version n’entend pas |
| AuraSkills | Compétences de combat, minage, ferme et pêche. `/skills` |
| LevelledMobs | Les monstres ont un niveau |
| GravesX | À la mort, l’inventaire reste dans une tombe |
| EvenMoreFish | La pêche sort des poissons rares |
| TreeFella | Accroupi, la hache coupe l’arbre et la pioche vide le filon |
| VeinMiner | Accroupi, la pioche vide le filon. Il double TreeFella sur les minerais |
| Elevator | Deux blocs de fer : saut pour monter, accroupi pour descendre |
| GSit | `/gsit`, `/glay`, `/gcrawl` |
| ChestSort | Double-clic dans un coffre vide, `/sort`, `/invsort` |
| DoubleDoors | Doubles portes, trappes et portillons s’ouvrent ensemble |

TimberFall et Aeternum Seasons sont dans la liste seulement pour être retirés. Ils demandent Minecraft 1.21.

## Versions de client

Ces plugins ne changent pas les règles du jeu. Ils élargissent qui peut entrer.

| Nom | Effet |
| --- | --- |
| ViaRewind | Ajoute les clients 1.7 et 1.8, avec ViaVersion et ViaBackwards |
| AxSmithing | La table de forge marche pour un client d’avant la 1.19.4 |
| ViaBackwards, limite connue | Avant la 1.17, les blocs sous y=0 et au-dessus de y=255 sont invisibles |

Geyser et Floodgate ouvriraient Bedrock. Geyser-Spigot ne tourne pas sur ce MultiPaper 1.20.1.

## Miner, couper, creuser

| Nom | Effet | Sort |
| --- | --- | --- |
| VeinMiner | Filon entier | Installé |
| TreeFella | Arbre entier et filon | Installé |
| UltimateTimber, Timber | D’autres coupe-arbres | Plugin |
| FastLeafDecay | Les feuilles tombent tout de suite après le tronc | Plugin |
| Orebfuscator | Cache les minerais aux rayons X. Paper a déjà un anti-xray dans sa config | Plugin |
| SilkSpawners, MineableSpawners | Casser un spawner et le reposer | Plugin |
| CustomOre, RealisticOreVeins | D’autres formes de filons à la génération | Plugin, seulement sur les chunks pas encore créés |

## Coffres, sacs, tri

| Nom | Effet | Sort |
| --- | --- | --- |
| ChestSort | Tri des coffres et de l’inventaire | Installé |
| InventoryRollbackPlus | Rend un inventaire perdu | Plugin, fichier local |
| AxVaults, PlayerVaults, EnderContainers | Coffres virtuels en plus de l’ender chest | Plugin, fichier local |
| Minepacks, ZIP Backpacks | Sac à dos | Plugin. Si le contenu est dans l’objet, il suit le joueur. S’il est dans un fichier, il reste sur le PC |
| ShulkerPacks | Ouvrir un shulker sans le poser | Plugin |
| ItemEdit | Renommer et modifier un objet en main | Plugin |

Côté mods, le même besoin s’appelle Sophisticated Backpacks, Sophisticated Storage, Tom’s Simple Storage, Functional Storage, Storage Drawers.

## Mort et combat entre joueurs

| Nom | Effet | Sort |
| --- | --- | --- |
| GravesX | Tombe | Installé |
| AngelChest | Tombe, autre auteur, souvent payant en version plus complète | Plugin |
| CombatLogX | Punir la déconnexion en combat | Plugin |
| DeathMessages | Message de mort plus clair | Plugin |
| PlayerHeads | Une tête tombe | Plugin |
| PvPManager | Zones et règles de PvP | Plugin, fichier local |
| OldCombatMechanics | Ramène le combat d’avant la 1.9 | Plugin. Violent pour les clients récents, puisque le serveur resterait en 1.20.1 |

## Compétences et niveaux

| Nom | Effet | Sort |
| --- | --- | --- |
| AuraSkills | Compétences, mana, métiers de survie | Installé. L’expérience reste sur le PC du joueur |
| mcMMO | L’ancêtre : épées, pioches, haches, pêche, et une capacité spéciale par métier | Plugin payant sur Spigot. La 2.2 couvre 1.18 à 1.20.4. Inutile en plus d’AuraSkills |
| MMOCore | Classes, niveaux, sorts, quêtes | Plugin, gros, fichier local |
| EcoSkills | Autre arbre de compétences | Plugin |
| Jobs Reborn | Un métier paie le joueur | Plugin. L’argent ne serait pas le même sur chaque PC |
| SkillAPI | Compétences à écrire soi-même | Plugin, vide tant qu’on n’écrit rien |

## Enchantements, armes, objets

| Nom | Effet | Sort |
| --- | --- | --- |
| ExcellentEnchants | Une huitantaine d’enchantements façon vanilla | Pas de version officielle 1.20.1. Les builds actuelles partent de 1.21.4 |
| EcoEnchants | Enchantements custom, très nombreux | Plugin, souvent plus récent que 1.20.1 |
| AdvancedEnchantments, CrazyEnchantments | Enchantements de serveur, plus tape-à-l’œil | Plugin |
| ExecutableItems, EcoItems | Objets avec un effet au clic | Plugin. L’objet suit le joueur s’il tient dans ses données d’objet |
| MMOItems | Toute une forge d’objets rares, niveaux, gems | Plugin, lourd |
| QualityArmory, CrackShot, WeaponMechanics | Armes à feu | Plugin. Les modèles demandent souvent un pack de ressources, donc la même version chez tout le monde |
| Magic, MagicSpells | Sorts, baguettes, zones | Plugin |
| ItemsAdder, Oraxen, Nexo | Objets, blocs et mobs dessinés par un pack | Plugin plus pack. Les vieux clients ne montrent pas le pack |

Côté mods : Apotheosis (raretés, gems, enchantements au-delà de la table), Tetra (outils modulaires), Tinkers’ Construct (fonderie d’outils, surtout avant 1.20), Silent Gear, Simply Swords, Better Combat (animations d’armes), Relics, Artifacts, Curios ou Accessories (emplacements de bijoux).

## Monstres et boss

| Nom | Effet | Sort |
| --- | --- | --- |
| LevelledMobs | Niveau sur les monstres vanilla | Installé. Le niveau est décidé par le PC qui fait apparaître le monstre |
| MythicMobs | Boss, compétences, loots | Plugin. Les entités voyagent déjà mal entre les PC |
| EliteMobs | Donjons et boss façon RPG | Plugin, même limite |
| InfernalMobs | Monstres rares avec des pouvoirs | Plugin |
| Bloodmoon | Une nuit sur X, les monstres deviennent une horde | Plugin |
| ModelEngine | Modèles 3D sur un MythicMob | Plugin plus pack |
| Citizens | PNJ | Plugin. Un PNJ créé sur un PC n’existe pas dans la mémoire de l’autre |
| LibsDisguises | Se déguiser en monstre | Plugin |
| RoseStacker, WildStacker, StackMob | Empiler les monstres d’un élevage | Plugin. L’empilement est une entité, fragile entre deux PC |
| MythicDungeons, DungeonsPlus | Donjons instanciés | Plugin, fichier local |

Côté mods : Alex’s Mobs, Alex’s Caves, Mowzie’s Mobs, Cataclysm, Ice and Fire, Mutant Monsters, Untamed Wilds, Guard Villagers, Friends and Foes, Rats, Aquamirae, The Twilight Forest, The Undergarden, The Aether, Deeper and Darker, When Dungeons Arise, Dungeon Crawl, YUNG’s Better Dungeons, Mineshafts, Strongholds, Nether Fortresses, Integrated Dungeons, Moog’s Voyager Structures, Towns and Towers, Structory, Repurposed Structures, Explorify.

## Pêche, ferme, cuisine, alcool

| Nom | Effet | Sort |
| --- | --- | --- |
| EvenMoreFish | Poissons rares et concours | Installé. Un concours ne voit que les pêcheurs de ce PC |
| CustomFishing, PyroFishingPro | Autres pêches custom | Plugin |
| Brewery, BreweryX | Alcools brassés dans un chaudron, vieillis dans un tonneau | Plugin. Le tonneau est noté sur un PC |
| CustomCrops | Cultures nouvelles | Plugin ou pack |
| CustomRecipes, CraftEnhance | Recettes | Plugin. Une recette est du code, elle marche sur chaque PC qui a le plugin |
| RealisticSeasons | Saisons, couleurs, cultures qui dépendent du mois | Plugin. Deux PC peuvent ne pas afficher le même mois |
| Aeternum Seasons | Saisons | Retiré, demande 1.21 |

Côté mods : Farmer’s Delight et sa famille (Alex’s Delight, Aquaculture Delight, Twilight Delight, Ender’s Delight, Corn Delight, Ocean’s Delight), Let’s Do (Bakery, Brewery, Beachparty, Meadow, Vinery, Candlelight, Herbal Brews, Furniture, Blooming Nature), Croptopia, Pam’s HarvestCraft, Aquaculture 2, Cooking for Blockheads, Spice of Life, Diet, Farmer’s Delight plus Create Central Kitchen et Slice and Dice, Mystical Agriculture, Mystical Agradditions.

## Construire, s’asseoir, se déplacer dans la base

| Nom | Effet | Sort |
| --- | --- | --- |
| Elevator | Blocs de fer | Installé |
| GSit | S’asseoir, se coucher, ramper | Installé. Les autres PC ne voient pas forcément la pose |
| DoubleDoors | Doubles portes | Installé |
| DecentHolograms, FancyHolograms | Texte flottant | Plugin. L’hologramme est une entité ou un fichier |
| ArmorStandTools, ArmorStandEditor | Poser une armure comme un mannequin | Plugin |
| HeadDatabase | Des milliers de têtes décoratives | Plugin |
| ImageFrame, ImageMaps | Une image sur une carte | Plugin |
| FurnitureLib, ItemsAdder | Meubles | Plugin plus pack |
| WorldEdit, FastAsyncWorldEdit | Pinceau de construction pour les opérateurs | Plugin |
| goPaint | Peindre des blocs | Plugin |
| PlotSquared | Parcelles égales | Plugin, fichier local. Inadapté à une survie libre |
| AxTrade | Échange face à face | Plugin |

Côté mods : Macaw’s Doors, Bridges, Windows, Roofs, Lights, Fences, Furniture, Paths, Chipped, Rechiseled, Handcrafted, Another Furniture, Decorative Blocks, Chisels and Bits, Copycats, Framed Blocks, McwFurnitures, Domum Ornamentum, Structurize, Builder’s Gadgets, Building Gadgets, Create Schematicannon, Litematica et WorldEdit client (le plan reste sur le PC du joueur), Axiom.

## Maisons, téléportation, exploration

| Nom | Effet | Sort |
| --- | --- | --- |
| EssentialsX | `/home`, `/spawn`, `/back`, `/tpa`, kits | Plugin. La maison est sur le PC. `/tpa` ne voit pas le joueur de l’autre machine. La 2.20.1 vise 1.20.1 |
| HuskHomes | Maisons, plus moderne | Plugin, fichier local |
| BetterRTP, Wild | Téléportation aléatoire | Plugin |
| PlayerWarps, WarpSystem | Points publics | Plugin, fichier local |
| AdvancedPortals | Portails vers un autre point | Plugin, fichier local |
| SunLight, CMI | Grosses suites qui refont Essentials | Plugin |

Côté mods : Waystones, Nature’s Compass, Explorer’s Compass, Xaero’s Minimap, Xaero’s World Map, JourneyMap. Une carte client ne voit que ce que ce joueur a chargé.

## Argent, métiers, boutiques

Tout l’argent et les boutiques vivent dans un fichier. Deux PC n’auraient pas le même solde.

| Nom | Effet |
| --- | --- |
| Vault | Bibliothèque. Toute seule, elle ne fait rien. Les autres s’y branchent |
| EssentialsX Economy | Solde simple |
| CoinsEngine, Eco | Autres monnaies |
| Jobs Reborn | Être payé pour miner, tuer, pêcher |
| ChestShop | Boutique sur un panneau |
| QuickShop-Hikari, ExcellentShop | Boutiques |
| Shopkeepers | Villageois marchand |
| zAuctionHouse, PlayerAuctions | Hôtel des ventes |
| VotingPlugin | Récompense de vote, inutile sans site de vote |

## Terrains protégés

La protection est un fichier. Le PC qui n’a pas le fichier laisse casser.

| Nom | Effet |
| --- | --- |
| GriefPrevention | Claims à la pelle en or |
| Lands | Terres, rôles, guerres |
| WorldGuard | Régions posées par un opérateur |
| GriefDefender | Autre claims |
| Towny | Villes et nations |
| SuperiorSkyblock | Îles. Autre mode de jeu que cette carte |
| CoreProtect | Journal et retour arrière des blocs. Le journal de l’autre PC lui échappe |
| Prism, LogBlock | Autres journaux |

## Quêtes

| Nom | Effet | Sort |
| --- | --- | --- |
| Quests | Objectifs, PNJ, récompenses | Plugin, vide tant que personne n’écrit une quête. La progression reste sur le PC |
| BetonQuest | Quêtes en conversation | Plugin, à écrire |
| BeautyQuests | Quêtes avec un menu | Plugin, à écrire |
| NotQuests | Autre système | Plugin, à écrire |

## Technologie et magie façon modpack, en plugin

| Nom | Effet | Sort |
| --- | --- | --- |
| Slimefun | Plus de 500 objets, électricité, réacteurs, autels, jetpack, sacs liés à l’âme | Plugin. C’est le plus proche d’un modpack sans mod. Les machines sont dans son fichier, pas dans la carte. Slimefun4 s’est arrêté, Slimefun5 continue |
| LiteXpansion | Addon Slimefun, plus industriel | Plugin, même limite |
| Denizen, Skript | Programmer ses propres mécaniques | Plugin, vide tant qu’on n’écrit rien |

Côté mods, la même envie se sépare en plusieurs familles.

Énergie et usines : Create, Create Crafts and Additions, Create Deco, Create Big Cannons, Create Steam ’n’ Rails, Create Connected, Mekanism, Mekanism Generators, Mekanism Tools, Applied Energistics 2, ExtendedAE, Refined Storage, Integrated Dynamics, Integrated Tunnels, XNet, LaserIO, Modular Routers, Pipez, Pretty Pipes, Powah, Flux Networks, Bigger Reactors, Draconic Evolution, EnderIO, Industrial Foregoing, Thermal Foundation / Expansion / Dynamics, Immersive Engineering.

Ordinateurs : CC:Tweaked, Advanced Peripherals.

Véhicules et physique : Valkyrien Skies, Clockwork, Eureka, Trackwork, Aeronautics, Ad Astra, Immersive Aircraft.

Magie : Botania, MythicBotany, Ars Nouveau, Ars Elemental, Ars Creo, Iron’s Spells ’n Spellbooks, Mahou Tsukai, Eidolon, Forbidden and Arcanus, Mana and Artifice, Origins, Pehkui.

Create est le mod qui change le plus la façon de construire une usine. Il ne tourne pas ici.

## Monde, biomes, structures

Ces contenus ne s’appliquent qu’aux chunks qui n’existent pas encore. Le terrain déjà exploré reste. La frontière se voit.

| Nom | Effet | Sort |
| --- | --- | --- |
| Chunky | Pré-génération | Installé |
| Terralith | Biomes vanilla réécrits, le plus beau datapack de terrain | Datapack. Tous les PC doivent l’avoir, sinon un PC génère une colline et l’autre une forêt au même endroit |
| Nullscape | Fin réécrite | Datapack, même règle |
| Incendium | Nether réécrit | Datapack, même règle |
| Terra, Iris, Stratos | Générateurs de monde | Plugin ou mod. Trop tard pour cette graine : ils remplacent le générateur |
| EpicStructures, Ruins, BetterStructures | Structures en plus | Plugin ou datapack, chunks neufs seulement |

Côté mods : Oh The Biomes You’ll Go, Biomes O’ Plenty, Terralith (aussi en mod), Nullscape, Incendium, BetterEnd, BetterNether, Atmospheric, Environmental, Autumnity, Upgrade Aquatic, Blue Skies, Regions Unexplored.

## Sommeil, météo, corps

| Nom | Effet | Sort |
| --- | --- | --- |
| Harbor | Un dormeur suffit, en gros | Installé |
| OnePlayerSleep | Variante plus simple | Plugin |
| Tough As Nails, Cold Sweat | Soif, température | Mods |
| Serene Seasons | Saisons | Mod |
| Presence Footsteps, Sound Physics Remastered, AmbientSounds | Le monde sonne autrement | Mods client |
| ParCool | Roulades, glissades, sauts de mur | Mod client. Les autres ne voient pas le mouvement |
| AppleSkin | Faim et saturation dans la barre | Mod client |
| Jade | Ce qu’on regarde : bloc, monstre, ruche | Mod client |
| Inventory Profiles Next, Mouse Tweaks | Ranger et déplacer vite dans les coffres | Mods client. ChestSort couvre une partie de ça pour tout le monde |

## Vie du serveur, sans changer la survie

Utiles, et ce n’est pas une nouvelle façon de jouer.

| Nom | Effet |
| --- | --- |
| LuckPerms | Rangs et permissions |
| PlaceholderAPI | Textes dynamiques pour les autres plugins |
| TAB | Liste des joueurs |
| Vault | Bibliothèque d’économie |
| DiscordSRV | Le chat du jeu dans Discord |
| VentureChat, LPC | Chat |
| SkinsRestorer | Skins. Inutile ici : le mode en ligne est déjà actif |
| spark | Profiler. MultiPaper en embarque déjà un |
| Plan | Statistiques de jeu |
| ProtocolLib, PacketEvents | Bibliothèques. Toutes seules, elles ne font rien |

## Mods client qui rendent le jeu beau, pas différent

Sodium, Lithium, Iris, Sodium Extra, Entity Culling, FerriteCore, ModernFix, ImmediatelyFast, Distant Horizons, Continuity, Entity Texture Features, Fresh Animations, Not Enough Animations, 3D Skin Layers, First-person Model, Complementary, BSL, Photon. Chacun les met chez soi. Le serveur n’a rien à en savoir. Distant Horizons montre loin, y compris des chunks que le serveur n’a pas encore envoyés : le décor lointain peut être faux.

## Ce que ce catalogue ne propose pas

Les clients qui voient les minerais à travers la pierre, les bots qui jouent à la place du joueur, et les packs qui exigent que chaque ami installe cinquante mods alors que la règle ici est qu’un client vanilla, ou presque, suffit.

Un mod de cette liste devient jouable le jour où le serveur n’est plus MultiPaper 1.20.1, et où tout le monde lance le même pack. D’ici là, la colonne Plugin est la seule qui se pose sur les PC.
