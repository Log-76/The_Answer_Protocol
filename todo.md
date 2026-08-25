# TODO List — TAP (The Answer Protocol)
 
## 0. Setup préliminaire
- [ ] Choisir le langage (C, C++, Rust, Go ou Zig)
- [ ] Constituer le groupe (2-3) et répartir les rôles (ex: perso A = serveur + CLI, perso B = GUI + world)
- [ ] Créer le repo Git + structure de dossiers (server/, client-cli/, client-gui/, world/, docs/)
- [ ] Mettre en place le build system (Makefile / Cargo / go modules...) avec cibles :
  - install deps
  - run-server
  - run-client
  - run-client-gui
  - lint
  - clean
- [ ] Récupérer et lire attentivement le RFC 42TAP (protocole complet, ABNF, commandes, events, codes d'erreur)
## 1. Conception (avant de coder)
- [ ] Lister toutes les commandes du protocole (CONNECT, LOOK, MOVE, CHAT, TAKE, DROP, INVENTORY, TALK, ATTACK, STATUS, QUEST, QUESTS, WHO, GROUP, QUIT)
- [ ] Définir le format des messages (JSON ? texte structuré ?) conforme au RFC
- [ ] Décider de l'architecture serveur (dispatcher/router vs handling inline)
- [ ] Décider du modèle de concurrence (threads / async / event loop)
- [ ] Concevoir le schéma de données du monde (rooms, exits, items, npcs)
## 2. Le monde (World Data)
- [ ] Créer le fichier YAML/JSON du monde
- [ ] Au moins **8 rooms interconnectées** formant une ou plusieurs boucles
- [ ] Au moins **1 branche optionnelle**
- [ ] Au moins **3 rôles de NPC distincts** (dialogue, quest-giver, ennemi)
- [ ] Au moins **4 items distincts**, dont **2 ramassables**
- [ ] Au moins **2 quêtes simples** (fetch, defeat NPC, deliver item)
- [ ] Vérifier qu'on peut faire un circuit complet (pas de map en ligne droite)
- [ ] Valider la cohérence des exits/références au chargement
## 3. Serveur — Core réseau
- [ ] Socket TCP, encodage UTF-8, un message par ligne (`\n`)
- [ ] Boucle d'acceptation de connexions multiples (multi-clients)
- [ ] Parsing des commandes entrantes conforme à l'ABNF du RFC
- [ ] Gestion des erreurs / commandes malformées (codes d'erreur conformes)
- [ ] Déconnexion propre : retirer le joueur de l'état avant de broadcaster son départ
- [ ] Ne pas interrompre un broadcast si un client se déconnecte en cours d'envoi
## 4. Serveur — Commandes de base
- [ ] CONNECT (création du joueur, réponse OK)
- [ ] LOOK (affichage room + joueurs + items + npcs)
- [ ] MOVE (déplacement + events PRESENCE LEAVE/ENTER)
- [ ] CHAT (global / room / group selon RFC)
- [ ] WHO (liste des joueurs room/serveur)
- [ ] QUIT (déconnexion propre)
## 5. Serveur — Gestion des items
- [ ] Items = instances uniques dans le monde (pas de duplication)
- [ ] TAKE (retire l'item de la room, l'ajoute à l'inventaire)
- [ ] DROP (remet l'item dans la room, dispo pour les autres joueurs)
- [ ] INVENTORY (liste des items du joueur)
- [ ] Référencement par ID **et** par nom affiché
- [ ] Support des noms d'items multi-mots
## 6. Serveur — NPCs & dialogue
- [ ] TALK (affiche le dialogue du NPC)
- [ ] Gestion des différents rôles de NPC (dialogue/quest-giver/enemy)
## 7. Serveur — Système de combat
- [ ] Joueurs démarrent à 100 HP
- [ ] NPCs ennemis avec HP variables selon type/difficulté
- [ ] ATTACK (dégâts + éventuelle contre-attaque)
- [ ] STATUS (affiche HP + état de combat)
- [ ] Respawn à 0 HP (lieu sûr, HP réduits)
- [ ] Concevoir et documenter : formule de dégâts, ordre d'initiative, tour par tour
- [ ] Ajouter commandes de combat supplémentaires (DEFEND, FLEE...)
- [ ] Logger et broadcaster les résultats de combat
## 8. Serveur — Système de quêtes
- [ ] QUEST (accepter/avancer une quête)
- [ ] QUESTS (lister les quêtes dispo/en cours)
- [ ] Concevoir la logique de progression (étapes, validation de complétion)
- [ ] Système de récompenses
- [ ] GROUP (mécanique de groupe, si liée aux quêtes ou combat)
## 9. Serveur — Logging
- [ ] Logger connexions/déconnexions (timestamp + IP)
- [ ] Logger chaque commande reçue (joueur + paramètres)
- [ ] Logger toutes les réponses/erreurs envoyées
- [ ] Logger les changements d'état du monde (items, NPCs, combats)
- [ ] Logger la progression/complétion des quêtes
- [ ] Format structuré (JSON recommandé)
- [ ] Niveaux de log (INFO / WARN / ERROR)
- [ ] Détection de patterns d'abus (flood de commandes, connexions rapides)
- [ ] Logs horodatés, écrits sur les bons flux de sortie
- [ ] S'assurer que le logging n'impacte pas les perfs
## 10. Client CLI
- [ ] Connexion au serveur + affichage temps réel des events
- [ ] Choisir : commandes brutes RFC **ou** interface conviviale traduite en RFC (à documenter)
- [ ] Boucle non bloquante (réception d'events pendant la saisie utilisateur)
## 11. Client GUI
- [ ] Choisir le toolkit (Qt, GTK+, web-based... **pas curses**, ce n'est pas une vraie GUI)
- [ ] Affichage room (description, items, NPCs, exits) en temps réel
- [ ] Affichage inventaire + boutons TAKE/DROP
- [ ] Support ID et nom affiché pour les items
- [ ] Rafraîchissement auto de la room après TAKE/DROP
- [ ] Séparer vue chat (Global/Room/Group) et vue logs
- [ ] Boutons pour toutes les actions (LOOK, MOVE, TAKE, DROP, TALK, ATTACK, STATUS, QUEST, QUESTS, WHO, GROUP, QUIT)
- [ ] Compteurs joueurs (room / serveur)
- [ ] Interaction NPC via TALK avec affichage du dialogue
- [ ] Rester responsive pendant réception d'events asynchrones
## 12. Tests
- [ ] Tester la connexion multi-clients simultanée
- [ ] Tester chaque commande individuellement (cas valides + invalides)
- [ ] Tester le cycle complet TAKE/DROP entre plusieurs joueurs
- [ ] Tester le combat (dégâts, mort, respawn, contre-attaques)
- [ ] Tester la progression complète d'une quête
- [ ] Tester la déconnexion brutale d'un client (pendant un broadcast, en combat, etc.)
- [ ] Tester la compatibilité CLI/GUI avec un autre groupe si possible (interopérabilité du protocole)
## 13. README.md (obligatoire)
- [ ] Première ligne en italique : *This project has been created as part of the 42 curriculum by <login1>[, <login2>[, <login3>]]*
- [ ] Section **Description**
- [ ] Section **Instructions** (compilation/install/exécution)
- [ ] Section **Resources** (doc/tutos + usage de l'IA détaillé)
- [ ] Section **Architecture**
- [ ] Section **Protocol Implementation** (écarts au RFC justifiés)
- [ ] Section **Combat System**
- [ ] Section **Quest System**
- [ ] Section **World Design**
- [ ] Section **Server Logging**
- [ ] Section **Group Contributions**
- [ ] Section **Building and Running**
- [ ] Section **Testing**
- [ ] Vérifier que tout est écrit en anglais
## 14. Avant soumission
- [ ] Relire le RFC 42TAP une dernière fois, vérifier 100% de conformité
- [ ] Vérifier que chaque membre a des commits significatifs dans le repo
- [ ] Vérifier `lint` et `clean` fonctionnent
- [ ] Se préparer à une modification live pendant l'évaluation (comprendre chaque partie du code, pas juste du code IA copié-collé)
- [ ] Relecture croisée entre membres du groupe (peer check avant la vraie peer-evaluation)
 

