# TAP – The Answer Protocol : documentation des fonctions

Dépôt : https://github.com/Log-76/The\_Answer\_Protocol (Go 1.25, dépendances : `gopkg.in/yaml.v3`, `gorilla/websocket`)

TAP est un petit MUD multijoueur (thème Resident Evil) : un serveur TCP, un client CLI et un client web (GUI). Tous parlent le protocole texte **RFC 42TAP** : un message UTF-8 par ligne, le client envoie des commandes, le serveur répond par une ligne `OK ...` ou `ERR <code> <NOM>`, et peut pousser à tout moment des lignes `EVT ...`.

## 1. Vue d'ensemble du code

| Chemin | Rôle |
| --- | --- |
| `src/server/` | Serveur de jeu (package `main`) : Hub, clients, commandes, combats, groupes, quêtes, chat |
| `src/server/parsing/` | Lecture brute d'un fichier YAML |
| `src/world/` | Structures du monde et chargement de `world.yaml` |
| `src/cli/main.go` | Client terminal minimal |
| `src/gui/main.go` | Passerelle WebSocket ↔ TCP et serveur de fichiers statiques |
| `src/gui/web/script.js` | Logique du client web |

**Concurrence.** Le `Hub` possède un unique `sync.Mutex` (`mu`) qui protège toutes les données partagées (clients, salles, groupes, PNJ, inventaires). Les fonctions dont le nom finit par `Locked` supposent que ce verrou est **déjà pris** par l'appelant. Chaque connexion a deux goroutines : `readPump` (lecture/commandes) et `writePump` (écriture via le canal `send`).

## 2. Types principaux

| Type | Fichier | Description |
| --- | --- | --- |
| `Hub` | `Hub.go` | État global : `rooms`, `npcs`, `items`, `clients` (par pseudo), `quests`, `groups`, `startRoom`, compteur `nextGroup`, mutex `mu` |
| `Room` | `Hub.go` | Salle vivante : `Id`, `Name`, `Description`, `Exits`, `Players`, `Items` (ids), `Npcs` (`[]*NPCInstance`) |
| `NPCInstance` | `Hub.go` | Instance d'un PNJ dans une salle : `ID` (type), `HP`, `Dead`, `RespawnAt` |
| `Client` | `commands.go` | Un joueur connecté : connexion, pseudo, `hp`, `inventory`, `quest` (`Log`), `group`, `room`, limiteur de chat, canaux `send`/`done` |
| `Progress` / `Log` | `commands.go` | Progression d'une quête (`Status`, `Kills`) ; `Log` = `map[questID]*Progress` |
| `Group` | `handle_group.go` | Groupe : `id`, `leader`, `members`, `invited` |
| `chatLimiter` | `handle_chat.go` | Fenêtre glissante des horodatages de messages |
| `Def` | `handle_quests.go` | Structure de définition de quête (actuellement non utilisée) |
| `world.World`, `world.Room`, `world.NPC`, `world.Item`, `world.Quest`, `world.Stats`, `world.Spawn` | `world/world.go` | Modèle de données du YAML |

Constantes utiles : `npcRespawnDelay = 30s`, `playerDamage = 15`, `playerRespawnHP = 50`, `playerMaxHP = 100`, `maxChatLen = 500`, `chatBurst = 5` messages par `chatWindow = 10s`.

## 3. Point d'entrée du serveur (`server.go`)

### `main()`

Initialise le logger JSON (`slog`), lit les options `-addr` (défaut `:8080`), `-world` (défaut `data/world.yaml`) et `-start` (défaut `main_hall`), charge le monde avec `world.LoadWorld`, ouvre l'écoute TCP, construit le `Hub` avec `NewHub`, puis accepte les connexions en boucle et lance `hub.serveConn(conn)` dans une goroutine par client. Quitte avec le code 1 si le monde, l'écoute ou le Hub échouent.

## 4. Hub et cycle de vie (`Hub.go`)

### `NewHub(defs, npcDefs, startID, itemDefs, questDefs) (*Hub, error)`

Construit le Hub à partir des définitions du monde et **valide** sa cohérence :

- crée chaque `Room` et fait apparaître les PNJ des `spawns` (au moins 1 par spawn, HP initiaux tirés de la définition du PNJ) ;
- erreur si un `npc_type` de spawn est inconnu ;
- erreur si une sortie pointe vers une salle inexistante ;
- erreur si la salle de départ est introuvable ;
- appelle `validateQuests()`.

### `(h *Hub) serveConn(conn net.Conn)`

Gère une connexion de bout en bout : crée le `Client` (100 PV, canal `send` de 64 messages), démarre `writePump`, envoie `OK hello proto=1`, exécute `readPump` (bloquant), puis `removeClient` et attend (max 2 s) que l'écriture se termine avant de journaliser la déconnexion.

### `(h *Hub) enterRoomLocked(c, r)`

Prévient les joueurs déjà présents (`EVT ROOM PRESENCE ENTER <pseudo>`), ajoute le joueur à la salle et met à jour `c.room`.

### `(h *Hub) leaveRoomLocked(c)`

Retire le joueur de sa salle, prévient les autres (`EVT ROOM PRESENCE LEAVE <pseudo>`) et met `c.room` à `nil`. Sans effet si le joueur n'est dans aucune salle.

### `(h *Hub) removeClient(c)`

Nettoyage à la déconnexion (prend le verrou) : retire le client de `clients`, quitte sa salle, diffuse les stats, quitte son groupe, supprime ses invitations en attente dans tous les groupes, puis ferme le canal `send`.

### `(h *Hub) refreshNPC(n)`

Ressuscite un PNJ mort dont le délai de réapparition est écoulé (`Dead=false`, PV restaurés).

### `(h *Hub) findNPC(query, r) *NPCInstance`

Cherche un PNJ de la salle par id ou par nom (insensible à la casse). Renvoie en priorité une instance vivante, sinon une instance morte, sinon `nil`. Appelle `refreshNPC` au passage.

## 5. Réseau par client (`pump_handler.go`)

### `(c *Client) readPump()`

Lit la connexion ligne par ligne (tampon limité à 1024 octets), ignore les lignes vides, sépare commande et arguments, passe la commande en majuscules à `handleCommand` et s'arrête si celle-ci demande la fermeture. En cas d'erreur de lecture (ligne trop longue) : `ERR 104 LINE_TOO_LONG`.

### `(c *Client) writePump()`

Consomme le canal `send` et écrit chaque message suivi de `\n`. Ferme la connexion en cas d'erreur d'écriture et signale la fin via `done`.

### `(c *Client) push(msg string)`

Envoi non bloquant dans le canal `send` : si le tampon est plein, le message est **abandonné** (un client lent ne bloque jamais le serveur).

## 6. Routage des commandes (`commands.go`)

### `(c *Client) handleCommand(cmd, args) (shouldClose bool)`

Répartiteur central. Avant connexion, seules `CONNECT` et `QUIT` sont autorisées (sinon `ERR 101 NOT_CONNECTED`). Commandes gérées : `CONNECT, QUIT, LOOK, ATTACK, MOVE, WHO, INVENTORY, TAKE, DROP, TALK, STATUS, GROUP, QUEST, QUESTS, CHAT` ; sinon `ERR 102 UNKNOWN_COMMAND`. Renvoie `true` uniquement pour `QUIT`.

## 7. Connexion, regard, présence (`handle_commands.go`)

| Fonction | Commande | Comportement |
| --- | --- | --- |
| `handleConnection(username)` | `CONNECT <pseudo>` | `ERR 202 ALREADY_CONNECTED` si déjà connecté ; `ERR 203 INVALID_USERNAME` si vide ou contenant un espace/tabulation ; `ERR 201 NAME_IN_USE` si pris. Sinon enregistre le joueur, l'envoie dans la salle de départ, répond `OK connected` et diffuse `EVT STATS players=N` |
| `handleQuit()` | `QUIT` | Répond `OK bye` (la fermeture est faite par `readPump`) |
| `handleLook()` | `LOOK` | Répond `OK {json}` : salle (`id`, `name`, `description`, `exits`), `items`, `players` (triés), `npcs` vivants (après `refreshNPC`). `ERR 500` si pas de salle ou erreur de sérialisation |
| `handleWho()` | `WHO` | Répond `OK players=N` |

## 8. Déplacement, PNJ et combat (`handle_combats.go`)

### `handleStatus()` – `STATUS`

Répond `OK {"hp":…,"max_hp":100,"status":"healthy|dead"}`.

### `handleAttack(query)` – `ATTACK <pnj>`

- `ERR 103` si l'argument est vide ; `ERR 404 NPC_NOT_FOUND` ; `ERR 405 NPC_NOT_HOSTILE` si le rôle n'est pas `enemy` ; `ERR 410 ENEMY_ALREADY_DEAD`.
- Le joueur inflige 15 dégâts. Si le PNJ tombe à 0 : il meurt, planifie sa réapparition (+30 s), statut `finished`, et `questOnKillLocked` crédite la quête de kill (joueur et membres du groupe présents dans la salle).
- Sinon le PNJ riposte (dégâts définis dans `stats.damage`). Si le joueur tombe à 0 PV : statut `defeated`, il est renvoyé dans la salle de départ avec 50 PV.
- Les autres joueurs de la salle reçoivent `EVT ROOM COMBAT <joueur> <pnj> <dégâts> <pv_pnj> <statut>`.
- Réponse : `OK {"attacker_hp","target_hp","damage","status"}` avec `status` ∈ `combat`, `finished`, `defeated`.

### `(h *Hub) resolveNPC(query, candidates) (string, bool)`

Résout un PNJ par id ou nom dans une liste d'ids (insensible à la casse). Actuellement non appelée.

### `handleTalk(query)` – `TALK <pnj>`

`ERR 103` si vide, `ERR 404 NPC_NOT_FOUND` si absent ou mort, `ERR 409 NPC_CANNOT_TALK` s'il n'a pas de dialogue. Sinon répond `OK <réplique aléatoire>` (espaces normalisés).

### `handleMove(direction)` – `MOVE <direction>`

Passe la direction en minuscules, `ERR 301 NO_EXIT` si la sortie n'existe pas ; sinon quitte la salle, entre dans la salle cible, journalise et répond `OK room=<id>`.

## 9. Inventaire (`handle_inventory.go`)

| Fonction | Description |
| --- | --- |
| `handleInventory()` | `INVENTORY` → `OK ["id1","id2",…]` (liste JSON des ids) |
| `removeOne(list, id) ([]string, bool)` | Retire **une** occurrence de `id` ; renvoie la nouvelle liste et un booléen de succès |
| `(h *Hub) resolveItem(query, candidates) (string, bool)` | Retrouve un objet par id ou nom (insensible à la casse) dans une liste d'ids |
| `handleTake(query)` | `TAKE <objet>` : l'objet doit être dans la salle et `obtainable`, sinon `ERR 404 ITEM_NOT_FOUND`. Le déplace de la salle vers l'inventaire, répond `OK taken=<id>` |
| `handleDrop(item)` | `DROP <objet>` : `ERR 404 ITEM_NOT_IN_INVENTORY` si absent ; sinon le dépose dans la salle, répond `OK dropped=<id>` |

## 10. Chat (`handle_chat.go`)

### `(l *chatLimiter) allow() bool`

Limiteur à fenêtre glissante : conserve les envois des 10 dernières secondes et refuse s'il y en a déjà 5.

### `chatError(msg) string`

Valide un message : `ERR 103 INVALID_ARGUMENTS` (vide, UTF-8 invalide ou caractère de contrôle), `ERR 106 MESSAGE_TOO_LONG` (> 500 octets), ou chaîne vide si valide.

### `handleChat(args)` – `CHAT <GLOBAL|ROOM|GROUP> <message>`

Valide la portée et le message, applique le limiteur (`ERR 105 RATE_LIMITED`, journalisé comme abus), choisit les destinataires (tous les clients, la salle, ou le groupe – `ERR 401 NOT_IN_GROUP` sinon), répond `OK` à l'émetteur et diffuse `EVT <PORTÉE> CHAT <pseudo> <message>` à tous les destinataires (émetteur inclus).

## 11. Groupes (`handle_group.go`)

### `handleGroup(args)` – `GROUP <CREATE|INVITE|JOIN|LEAVE> [arg]`

Prend le verrou et délègue ; sous-commande inconnue : `ERR 103`.

| Fonction | Sous-commande | Comportement |
| --- | --- | --- |
| `groupCreateLocked()` | `CREATE` | `ERR 402 ALREADY_IN_GROUP` si déjà en groupe ; sinon crée `grp.N`, le joueur en est chef, réponse `OK group=<id>` |
| `groupInviteLocked(target)` | `INVITE <joueur>` | Erreurs : 103 (vide), 401 (pas de groupe), 407 `PLAYER_NOT_FOUND`, 402 (cible déjà en groupe). Marque la cible comme invitée, lui envoie `EVT GROUP INVITE <chef>`, répond `OK` |
| `groupJoinLocked(leaderName)` | `JOIN <chef>` | Erreurs : 103, 402, 408 `GROUP_NOT_FOUND` (chef absent, sans groupe ou pas d'invitation). Prévient les membres (`EVT GROUP JOIN`), ajoute le joueur, répond `OK group=<id>` |
| `groupLeaveLocked()` | `LEAVE` | `ERR 401` si pas de groupe ; sinon `leaveGroupLocked` puis `OK` |
| `(h *Hub) leaveGroupLocked(c)` | (interne) | Retire le joueur ; supprime le groupe s'il devient vide ; si le chef part, le premier pseudo dans l'ordre alphabétique devient chef ; prévient les autres (`EVT GROUP LEAVE`). Aussi utilisée à la déconnexion |

## 12. Quêtes (`quests.go`, `handle_quests.go`)

Types de quête normalisés par `questKind` : `fetch` (collecter), `kill` (tuer), `talk` (parler/explorer). Une quête est `active` puis `completed`.

| Fonction | Description |
| --- | --- |
| `questKind(t) string` | Normalise le champ `type` du YAML : `fetch/collect/gather` → `fetch` ; `kill/defeat/hunt/slay` → `kill` ; `talk/find/visit/explore/multi_stage` → `talk` ; sinon `""` |
| `questCount(q) int` | Nombre requis : `count`, sinon `goal` converti en entier, sinon 1 |
| `countItem(list, id) int` | Compte les occurrences d'un objet dans une liste |
| `(h *Hub) validateQuests() error` | Au démarrage : cibles (objet ou PNJ) et `reward_item` existants, type valide, et chaque quête citée par un PNJ existe |
| `(c *Client) pushOK(v any)` | Sérialise `v` en JSON et envoie `OK <json>` (`ERR 500 INTERNAL` en cas d'échec) |
| `(c *Client) questProgressLocked(q, p) (have, need)` | Progression plafonnée : objets en inventaire pour `fetch`, compteur `Kills` pour `kill`/`talk` |
| `(c *Client) pickQuestLocked(npc) (string, bool)` | Choisit la quête à traiter pour ce PNJ : d'abord une quête déjà active, sinon la première nouvelle |
| `(c *Client) completeQuestLocked(id, q)` | Retire les objets consommés (`fetch`), donne la récompense (objet), soigne si `reward_heal`, marque la quête `completed` |
| `handleQuest(query)` | `QUEST <pnj>` : accepte ou rend la quête du PNJ. Erreurs : 103, 404 `NPC_NOT_FOUND`, 406 `NO_QUEST_AVAILABLE`. Répond `OK {quest_id,name,description,reward,status,progress:"x/y"}` ; complète automatiquement si l'objectif est atteint |
| `handleQuests()` | `QUESTS` : `OK [ {quest_id,status,progress?}, … ]` trié par id |
| `questOnKillLocked(npcID)` | Crédite la progression « kill » du tueur et des membres de son groupe présents dans la même salle |
| `questOnTalkLocked(npcID)` | Crédite la progression « talk » (voir remarques) |
| `addProgressLocked(kind, targetID)` | Incrémente `Kills` de chaque quête active correspondant au type et à la cible, sans dépasser l'objectif |

## 13. Statistiques (`stats.go`)

### `(h *Hub) broadcastStatsLocked()`

Diffuse `EVT STATS players=<N>` à tous les clients connectés.

## 14. Monde et parsing

### `parsing.LoadYAML(file) ([]byte, error)`

Lit simplement le fichier et renvoie son contenu brut.

### `world.LoadWorld(file) (*World, error)`

Lit le fichier via `parsing.LoadYAML` puis le décode avec `yaml.v3` dans la structure `World` (`locations`, `items`, `npcs`, `quests` sous la clé racine `world`).

## 15. Client CLI (`src/cli/main.go`)

### `main()`

Option `-addr` (défaut `127.0.0.1:8080`). Se connecte en TCP, puis lance deux goroutines : l'une affiche tout ce que le serveur envoie, l'autre envoie chaque ligne tapée. À la fin de l'entrée standard, envoie `QUIT` et ferme la connexion après 2 s.

## 16. Client GUI – partie Go (`src/gui/main.go`)

| Fonction | Description |
| --- | --- |
| `main()` | Options `-http` (défaut `:8081`) et `-addr` (serveur de jeu, défaut `localhost:8080`). Sert `src/gui/web` sur `/`, expose `/ws` et ouvre le navigateur |
| `handleWS(w, r)` | Fait le pont entre un WebSocket et **une** connexion TCP vers le serveur de jeu, en relayant les lignes dans les deux sens sans les interpréter. Renvoie `ERR 900 CONNECTION_FAILED` si le serveur est injoignable |
| `noCache(next)` | Middleware qui ajoute `Cache-Control: no-store` |
| `openBrowser(url)` | Ouvre le navigateur par défaut (`open`, `rundll32` ou `xdg-open`) ; message d'aide si ça échoue |

## 17. Client GUI – JavaScript (`src/gui/web/script.js`)

| Fonction | Description |
| --- | --- |
| `sendWho(silent)` | Empile le mode (silencieux ou non) dans `whoQueue` puis envoie `WHO` |
| `openConnection(username)` | Ouvre le WebSocket `/ws`, gère `onerror`, `onclose` (retour à l'écran de connexion, arrêt du sondage) et `onmessage` → `handleLine` |
| `send(cmd)` | Point de sortie unique : envoie la commande si le WebSocket est ouvert |
| `handleLine(line, username)` | « Cerveau » du client : analyse chaque ligne reçue. Répond au `hello` par `CONNECT`, affiche l'écran de jeu à `OK connected`, distingue les réponses JSON (salle, statut, quête, combat), les listes (inventaire, quêtes), `taken/dropped/room=/players=/group=/bye`, et les événements `EVT` (chat → onglet chat, le reste → journal ; une présence déclenche un `LOOK`) |
| `showGameView()` | Bascule vers l'écran de jeu, demande l'état initial (`STATUS`, `INVENTORY`, `QUESTS`, `WHO`) et lance un `WHO` toutes les 5 s |
| `renderInventory(items)` | Reconstruit la liste d'inventaire, avec un bouton `DROP` par objet |
| `renderQuests(quests)` | Reconstruit la liste des quêtes |
| `renderRoom(data)` | Affiche nom, description, joueurs, objets (bouton `TAKE`), sorties (bouton `MOVE`) et PNJ (boutons `TALK`, `ATTACK`, `QUEST`) |
| `appendChat(line)` / `appendLog(line)` | Ajoutent une ligne au journal de chat / d'événements et font défiler vers le bas |

Les formulaires (chat, groupe : créer, quitter, inviter, rejoindre) et les boutons `STATUS`, `INVENTORY`, `QUESTS`, `LOOK`, `WHO`, `QUIT` sont de simples écouteurs d'événements qui appellent `send(...)`.

## 18. Codes d'erreur rencontrés dans le code

| Code | Nom | Contexte |
| --- | --- | --- |
| 101 | NOT\_CONNECTED | Commande avant `CONNECT` |
| 102 | UNKNOWN\_COMMAND | Commande inconnue |
| 103 | INVALID\_ARGUMENTS | Argument manquant ou invalide |
| 104 | LINE\_TOO\_LONG | Ligne > 1024 octets |
| 105 | RATE\_LIMITED | Trop de messages de chat |
| 106 | MESSAGE\_TOO\_LONG | Message > 500 octets |
| 201 | NAME\_IN\_USE | Pseudo déjà pris |
| 202 | ALREADY\_CONNECTED | Déjà connecté |
| 203 | INVALID\_USERNAME | Pseudo invalide |
| 301 | NO\_EXIT | Sortie inexistante |
| 401 | NOT\_IN\_GROUP | Pas de groupe |
| 402 | ALREADY\_IN\_GROUP | Déjà dans un groupe |
| 404 | ITEM\_NOT\_FOUND / ITEM\_NOT\_IN\_INVENTORY / NPC\_NOT\_FOUND | Objet ou PNJ introuvable |
| 405 | NPC\_NOT\_HOSTILE | Attaque d'un PNJ non hostile |
| 406 | NO\_QUEST\_AVAILABLE | Aucune quête disponible |
| 407 | PLAYER\_NOT\_FOUND | Joueur invité introuvable |
| 408 | GROUP\_NOT\_FOUND | Groupe ou invitation introuvable |
| 409 | NPC\_CANNOT\_TALK | PNJ sans dialogue |
| 410 | ENEMY\_ALREADY\_DEAD | Ennemi déjà mort |
| 500 | INTERNAL / NOT\_IN\_ROOM | Erreur interne |
| 900 | CONNECTION\_FAILED | Côté GUI : serveur injoignable |

## 19. Points d'attention relevés pendant la lecture

Ces remarques viennent de la lecture du code (je n'ai pas pu compiler : Go n'est pas installé dans mon environnement). À vérifier de votre côté.

1. **`Hub.go`, `removeClient`** : la ligne `h.broadcastStatsLocked(` est suivie directement de `}` sans parenthèse fermante. Telle quelle, elle ne devrait pas compiler.
2. **`questOnTalkLocked` n'est jamais appelée** : `handleTalk` ne crédite donc pas les quêtes de type `talk`, qui ne peuvent pas progresser.
3. **Fonctions et types inutilisés** : `resolveNPC` (Hub) et la structure `Def`.
4. **Statut de victoire** : le serveur renvoie `finished` quand un PNJ meurt, alors que le client web teste `victory` pour rafraîchir la salle, les quêtes et l'inventaire.
5. **Chemin du monde par défaut** : le serveur utilise `data/world.yaml`, alors que le fichier du dépôt est `world.yaml` à la racine (le `Makefile` passe `-world world.yaml`, donc `make run-server` fonctionne).
6. **Valeurs par défaut incohérentes** entre le serveur (`:8080`), le CLI (`127.0.0.1:8080`) et le `Makefile` (`127.0.0.1:8081` pour le jeu, `8080` pour le GUI) : utilisez bien les variables `ADDR` et `HTTP` du `Makefile`.
7. **Cibles `Makefile`** : `fmt` vise `tap/src/cmd tap/src/internal` (chemins inexistants) et `test` référence un dossier `scripts/` absent du dépôt.
8. **Robustesse** : `handleMove`, `handleTake`, `handleDrop`, `handleTalk` et `handleAttack` lisent `c.room` sans test de `nil`, ce qui est sans risque tant que `c.room` n'est jamais `nil` pour un joueur connecté.
9. **Inventaire** : `handleInventory` lit `c.inventory` sans prendre le verrou du Hub, alors que `handleTake`/`handleDrop` le modifient sous verrou ; c'est une course de données possible si le même client est modifié par un autre acteur (par exemple une récompense de quête de groupe).
