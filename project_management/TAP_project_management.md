# Project Management — TAP (groupe de 2)

## 1. Répartition des rôles

Le sujet suggère une division "Serveur+CLI" / "GUI+World", adaptée ici à 2 personnes :

| | Personne A | Personne B |
|---|---|---|
| **Rôle principal** | Serveur (réseau, protocole, logique de jeu) + Client CLI | Client GUI + World design (données + narration) |
| **Responsabilités** | - Socket TCP & parsing protocole<br>- Implémentation des 14 commandes côté serveur<br>- Combat system + Quest system (logique serveur)<br>- Logging structuré<br>- Client CLI | - Toolkit GUI (choix + setup)<br>- Toutes les vues (room, inventaire, chat, NPC)<br>- Fichier YAML/JSON du monde (8+ rooms, NPCs, items, quêtes)<br>- Intégration client GUI ↔ protocole |
| **Partagé** | README, tests d'intégration, revue de code croisée | idem |

⚠️ Le sujet exige que **chaque membre contribue de façon significative au code** (visible dans les commits) — même si un rôle est "principal", il faut éviter qu'une seule personne touche 90% du code.

## 2. Budget horaire global : 150h à 2 (≈75h/personne)

Répartition indicative sur 5 jalons. Les heures sont **cumulées pour les 2 personnes** (ex : 20h au jalon 1 = ~10h chacun si le travail est symétrique, ou réparti différemment selon les tâches).

| Jalon | Contenu | Budget cumulé | % du total |
|---|---|---|---|
| 1 | Fondations (lecture RFC, archi, squelette, build system) | **15h** | 10% |
| 2 | Core réseau + commandes de base (CONNECT/LOOK/MOVE/CHAT/WHO/QUIT) + monde ébauché | **30h** | 20% |
| 3 | Items/NPC/inventaire + CLI + monde complet (8+ rooms, NPCs, items) | **30h** | 20% |
| 4 | Combat + Quêtes (les 2 systèmes les plus lourds à concevoir) | **35h** | ~23% |
| 5 | Logging + tests + README + finitions + prépa éval | **30h** | 20% |
| — | Marge (bugs imprévus, intégration, retouches) | **10h** | ~7% |
| **Total** | | **150h** | 100% |

⚠️ Le combat + les quêtes (jalon 4) sont volontairement les plus gros postes : ce sont les seules parties du sujet à "Design Choice" complet (formules de dégâts, initiative, progression, récompenses) — donc les plus chronophages en conception, pas juste en code.

### Jalon 1 — Fondations (~15h)
- [ ] Lecture du RFC 42TAP par les deux membres (chacun doit le comprendre en entier) — ~3h
- [ ] Décisions d'architecture communes : format des messages, modèle de concurrence, structure du monde — ~4h
- [ ] Squelette du repo + build system fonctionnel (compile "hello world" des 2 côtés) — ~4h
- [ ] Premier jet du fichier monde (structure, même minimal) — ~4h

### Jalon 2 — Core réseau + commandes de base (~30h)
- Personne A (~18h) : CONNECT, LOOK, MOVE, CHAT, WHO, QUIT + boucle TCP multi-clients
- Personne B (~12h) : squelette GUI qui se connecte et affiche LOOK/CHAT ; début du monde étoffé (8 rooms + boucle)
- [ ] Point de sync : tester A + B ensemble (le GUI parle bien au serveur) — ~2h partagées incluses

### Jalon 3 — Items, NPCs, inventaire (~30h)
- Personne A (~15h) : TAKE/DROP/INVENTORY/TALK côté serveur + client CLI
- Personne B (~15h) : boutons TAKE/DROP, affichage inventaire, dialogue NPC dans le GUI ; finaliser NPCs/items dans le monde

### Jalon 4 — Combat & Quêtes (~35h)
- Personne A (~20h) : ATTACK/STATUS, formules de dégâts, initiative, respawn, QUEST/QUESTS, progression/récompenses
- Personne B (~15h) : affichage combat + quêtes dans le GUI ; GROUP si lié aux quêtes
- [ ] Tester le cycle complet d'une quête (accepter → progresser → valider → récompense)

### Jalon 5 — Logging, finitions, README (~30h)
- [ ] Logging complet (les deux valident ensemble le format JSON) — ~8h
- [ ] Tests multi-clients, déconnexions, edge cases — ~8h
- [ ] README complet (toutes les sections obligatoires) — ~6h
- [ ] Répétition de la soutenance / préparation à la modification live demandée en éval — ~4h
- [ ] Marge finitions/bugs — ~4h

## 3. Pratiques Git

- **Branches** : `main` protégée, une branche par feature (`feat/server-combat`, `feat/gui-inventory`, etc.)
- **Commits** : messages clairs et atomiques (`feat:`, `fix:`, `docs:`, convention type Conventional Commits recommandée)
- **Pull Requests** : chaque PR relue par l'autre avant merge sur `main`, même en binôme — ça garantit que les deux comprennent tout le code (rappel du sujet : "je ne peux pas expliquer le code = échec à l'évaluation")
- **Fréquence** : commits réguliers, pas un seul gros commit en fin de projet — les deux doivent apparaître dans l'historique tout au long

## 4. Synchronisation

- Définir un point de sync court (15-20 min) après chaque jalon pour :
  - vérifier que les deux parties s'intègrent (serveur ↔ GUI/CLI)
  - se réexpliquer mutuellement ce qui a été codé (anti-silo, prépare l'évaluation)
- Utiliser une todo partagée (Trello/Notion/GitHub Projects/issues) pour visualiser qui fait quoi

## 5. Contenu à préparer pour le README — section "Group Contributions"

À tenir à jour au fil de l'eau plutôt qu'à la fin :
- Nom / login de chaque membre
- Liste des composants pris en charge par chacun
- Mention explicite des parties codées à deux (pair programming) s'il y en a

## 6. Risques à anticiper

- **Un membre bloqué sur le protocole réseau** pendant que l'autre attend → prévoir un mock serveur simple dès le jalon 1 pour que le GUI puisse avancer indépendamment
- **Divergence de format de message** entre ce que le serveur envoie et ce que le GUI attend → figer le format ensemble dès le jalon 1, avant de coder séparément
- **Un seul membre comprend le combat/quêtes** → prévoir une session de walkthrough avant l'évaluation
