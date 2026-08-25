# Project Management — TAP (groupe de 2)

## 1. Répartition des rôles

Le sujet suggère une division "Serveur+CLI" / "GUI+World", adaptée ici à 2 personnes :

| | Personne A | Personne B |
|---|---|---|
| **Rôle principal** | Serveur (réseau, protocole, logique de jeu) + Client CLI | Client GUI + World design (données + narration) |
| **Responsabilités** | - Socket TCP & parsing protocole<br>- Implémentation des 14 commandes côté serveur<br>- Combat system + Quest system (logique serveur)<br>- Logging structuré<br>- Client CLI | - Toolkit GUI (choix + setup)<br>- Toutes les vues (room, inventaire, chat, NPC)<br>- Fichier YAML/JSON du monde (8+ rooms, NPCs, items, quêtes)<br>- Intégration client GUI ↔ protocole |
| **Partagé** | README, tests d'intégration, revue de code croisée | idem |

⚠️ Le sujet exige que **chaque membre contribue de façon significative au code** (visible dans les commits) — même si un rôle est "principal", il faut éviter qu'une seule personne touche 90% du code.

## 2. Découpage en jalons (milestones)

Suggestion sur ~4-5 sprints, à adapter à ta deadline réelle.

### Jalon 1 — Fondations (conception + squelette)
- [ ] Lecture du RFC 42TAP par les deux membres (chacun doit le comprendre en entier)
- [ ] Décisions d'architecture communes : format des messages, modèle de concurrence, structure du monde
- [ ] Squelette du repo + build system fonctionnel (compile "hello world" des 2 côtés)
- [ ] Premier jet du fichier monde (structure, même minimal)

### Jalon 2 — Core réseau + commandes de base
- Personne A : CONNECT, LOOK, MOVE, CHAT, WHO, QUIT + boucle TCP multi-clients
- Personne B : squelette GUI qui se connecte et affiche LOOK/CHAT ; monde étoffé (8 rooms + boucle)
- [ ] Point de sync : tester A + B ensemble (le GUI parle bien au serveur)

### Jalon 3 — Items, NPCs, inventaire
- Personne A : TAKE/DROP/INVENTORY/TALK côté serveur
- Personne B : boutons TAKE/DROP, affichage inventaire, dialogue NPC dans le GUI ; finaliser NPCs/items dans le monde
- [ ] Client CLI (Personne A) implémenté en parallèle

### Jalon 4 — Combat & Quêtes
- Personne A : ATTACK/STATUS, formules de dégâts, respawn, QUEST/QUESTS, progression/récompenses
- Personne B : affichage combat + quêtes dans le GUI ; GROUP si lié aux quêtes
- [ ] Tester le cycle complet d'une quête (accepter → progresser → valider → récompense)

### Jalon 5 — Logging, finitions, README
- [ ] Logging complet (les deux valident ensemble le format JSON)
- [ ] Tests multi-clients, déconnexions, edge cases
- [ ] README complet (toutes les sections obligatoires)
- [ ] Répétition de la soutenance / préparation à la modification live demandée en éval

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
