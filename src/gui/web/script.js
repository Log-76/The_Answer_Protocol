// il recupere l element grace a sont id definie dans index.html
const loginView = document.getElementById("login-view")
const gameView = document.getElementById("game-view")
const usernameInput = document.getElementById("username")
// getElementById ne sait chercher que par id. querySelector est plus puissant :
// il accepte n'importe quel sélecteur CSS,
// la même syntaxe que dans un fichier .css
// #connect-form reconnu comme un id grace au #
// button est reconnue comme une balise
const connectButton = document.querySelector('#connect-form button')
const status = document.getElementById("status")

const roomName = document.getElementById('room-name');
const roomDesc = document.getElementById('room-desc');
const roomPlayers = document.getElementById('room-players');
const exitsBox = document.getElementById('exits');
const roomItems = document.getElementById('room-items');
const roomNpcs = document.getElementById('room-npcs');
const playerHp = document.getElementById('player-hp');
const statusBtn = document.getElementById('status-btn');
const inventoryList = document.getElementById('inventory-list');
const invBtn = document.getElementById('inv-btn');
const questsList = document.getElementById('quests-list');
const questsBtn = document.getElementById('quests-btn');

// statusBtn : l'élément sur lequel on écoute.
// addEventListener : « préviens-moi quand il se passe quelque chose ».
// 'click' : l'événement surveillé (clic de souris).
// () => send('STATUS') : la fonction à exécuter à chaque clic
if (statusBtn) statusBtn.addEventListener('click', () => send('STATUS'));
if (invBtn) invBtn.addEventListener('click', () => send('INVENTORY'));
if (questsBtn) questsBtn.addEventListener('click', () => send('QUESTS'));
const lookBtn = document.getElementById('look-btn');
if (lookBtn) lookBtn.addEventListener('click', () => send('LOOK'));
const whoCount = document.getElementById('who-count');
const groupStatus = document.getElementById('group-status');
const chatLog = document.getElementById('chat-log');
const eventLog = document.getElementById('event-log');

// ---- tab ----
// recupere tout les element avec tab-btn
document.querySelectorAll('.tab-btn').forEach((btn) => {
//   regarde si il y a une action ou pas
  btn.addEventListener('click', () => {
	// recuper tout les element d un fenetre et la non active pariel pour les boutton
    document.querySelectorAll('.tab-btn').forEach((b) => b.classList.remove('active'));
    document.querySelectorAll('.tab-panel').forEach((p) => p.classList.remove('active'));
	// active tout les btn
    btn.classList.add('active');
	// active tout les element sur la nouvelle fenetre
    document.getElementById(btn.dataset.tab + '-tab').classList.add('active');
  });
});

// ---- connection ----
// let sert à créer une variable dont la valeur pourra changer plus tard.
let ws= null // permet d avoir une variable websocket qui pourra etre modif plus tard
let myGroupId= ''
let whoPollInterval = null;
let whoQueue = [];

function sendWho(silent){
	whoQueue.push(silent)
	send("WHO")
}

// Par défaut, envoyer un formulaire recharge la page. Ça détruirait tout notre état (la connexion WebSocket n'existerait même plus)
// prenventdefault empeche se comportement et on le gere manuellement
document.getElementById('connect-form').addEventListener('submit', (event) => {
  event.preventDefault();

  const username = usernameInput.value.trim();
//   verif d erreur en cas usermane vide
  if (username === '') {
    status.textContent = 'Username is required.';
    status.classList.add('error');
    return;
  }
//   si tout ce passe bien on retire l erreur et on connecte
// le joueur et disactive le bouton connection car on est deja connecter
  status.classList.remove('error');
  status.textContent = 'connecting...';
  connectButton.disabled= true;
  openConnection(username)
})

function openConnection(username){
	// C'est quoi un WebSocket ?
	// Une requête web normale (HTTP) fonctionne ainsi : le navigateur demande, le serveur répond, fin.
	// Le serveur ne peut jamais parler le premier.
	// Un WebSocket est une connexion qui reste ouverte dans les deux sens
	// 'ws://' : le protocole WebSocket (comme http://).
	// location.host : l'adresse de la page actuelle, par exemple localhost:8080. Le navigateur la fournit.
	// '/ws' : le chemin sur le serveur où il écoute les WebSocket
	ws= new WebSocket('ws://'+ location.host + '/ws')


	// ws.onerror : on AFFECTE une fonction à la propriété "onerror" de la connexion.
	// Cette fonction ne s'exécute PAS maintenant : elle attend qu'une erreur de connexion se produise.
	ws.onerror = () => {

	// On écrit un message d'erreur dans le <p id="status"> de l'écran de connexion.
	status.textContent = 'ERR 900 CONNECTION_FAILED';

	// On ajoute la classe "error" : le CSS la met en rouge.
	status.classList.add('error');

	// On RÉACTIVE le bouton Connect (il avait été désactivé au clic),
	// sinon l'utilisateur ne pourrait plus réessayer.
	connectButton.disabled = false;

	// Fin de la fonction onerror.
	};


	// ws.onclose : fonction appelée quand la connexion se FERME
	// (le serveur coupe, tu cliques sur QUIT, la connexion échoue au départ...).
	ws.onclose = () => {

	// On arrête la minuterie qui envoie WHO toutes les 5 secondes.
	// Plus de connexion = inutile de continuer à envoyer.
	clearInterval(whoPollInterval);

	// On note qu'il n'y a plus de minuterie en cours.
	whoPollInterval = null;

	// classList.contains('hidden') = "l'écran de jeu a-t-il la classe hidden ?"
	// Le "!" inverse : donc "si l'écran de jeu N'EST PAS caché", c'est-à-dire
	// si on était en pleine partie quand la connexion s'est coupée.
	if (!gameView.classList.contains('hidden')) {

		// On cache l'écran de jeu...
		gameView.classList.add('hidden');

		// ...et on réaffiche l'écran de connexion.
		loginView.classList.remove('hidden');

		// On prévient l'utilisateur.
		status.textContent = 'Disconnected.';

		// On retire le rouge : ce n'est pas une erreur, juste une déconnexion normale.
		status.classList.remove('error');

	// Fin du if : tout ce bloc ne s'exécute que si on était en jeu.
	}

	// Dans TOUS les cas (en jeu ou non), on réactive le bouton Connect.
	connectButton.disabled = false;

	// Fin de la fonction onclose.
	};


	// ws.onmessage : fonction appelée à CHAQUE message reçu du serveur.
	// "event" est un objet fourni par le navigateur, le texte reçu est dans event.data.
	// On le passe à handleLine (le gros bloc suivant) avec le pseudo.
	// "username" vient de la fonction openConnection(username) qui entoure ce code :
	// la fonction fléchée s'en souvient (c'est une fermeture).
	ws.onmessage = (event) => handleLine(event.data, username);

	// Cette accolade ferme la fonction openConnection (elle ouvre plus haut, avant ws.onerror).
}


// send : la porte de sortie UNIQUE. Toutes les commandes du jeu passent par ici.
// "cmd" est le texte à envoyer, par exemple "LOOK" ou "MOVE nord".
function send(cmd) {

  // Deux conditions reliées par && ("et") :
  //  1. ws         → la variable n'est pas null (une connexion a été créée)
  //  2. ws.readyState === WebSocket.OPEN → la connexion est réellement ouverte
  // Si la 1re est fausse, JavaScript s'arrête là et ne lit pas la 2e
  // (ce qui évitera une erreur "null.readyState").
  if (ws && ws.readyState === WebSocket.OPEN) {

    // On envoie le texte au serveur par le WebSocket.
    ws.send(cmd);

  // Fin du if : si la connexion n'est pas ouverte, on ne fait rien (pas d'erreur).
  }

// Fin de la fonction send.
}


// =====================================================================
// A. handleLine : LE CERVEAU
// Appelée par ws.onmessage à CHAQUE ligne reçue du serveur.
// Principe : une suite de "if" qui testent le DÉBUT de la ligne.
// Dès qu'un "if" correspond : on agit, puis "return" pour sortir
// (sinon la ligne continuerait dans tous les tests suivants).
// =====================================================================
function handleLine(line, username) {
	  console.log('REÇU:', JSON.stringify(line));

 
  // --- Poignée de main : le serveur dit bonjour ---
  // "===" = égalité stricte : la ligne doit être EXACTEMENT ce texte.
  if (line === 'OK hello proto=1') {
    send('CONNECT ' + username); // on répond en donnant notre pseudo
    return;
  }
 
  // --- Le serveur accepte la connexion ---
  if (line === 'OK connected') {
    showGameView(); // cache le login, montre le jeu (définie plus bas)
    send('LOOK');   // demande la description de la salle
    return;
  }
 
  // --- Pseudo déjà pris ---
  // startsWith : "la ligne COMMENCE par ce texte ?" (la suite est ignorée)
  if (line.startsWith('ERR 201 NAME_IN_USE')) {
    status.textContent = 'Username already taken.'; // message à l'écran
    status.classList.add('error');                  // en rouge (via le CSS)
    connectButton.disabled = false;                 // on peut réessayer
    ws.close();                                     // on ferme la connexion
    return;
  }
 
  // --- Réponses JSON de type OBJET : OK {...} ---
  // Exemple : OK {"hp":18,"max_hp":20,"status":"alive"}
  if (line.startsWith('OK {')) {
    // try/catch : on ESSAIE ce bloc. Si une erreur survient (JSON invalide),
    // on saute dans "catch" au lieu de faire planter tout le script.
    try {
      // slice(3) enlève les 3 premiers caractères ("OK ").
      // JSON.parse transforme le TEXTE JSON en vrai OBJET JavaScript.
      const data = JSON.parse(line.slice(3));
 
      // La réponse n'a pas de "type" : on DEVINE de quoi il s'agit
      // en regardant quel champ existe dans l'objet.
      if (data.room) {
        // Il y a un champ "room" : description d'une salle
        renderRoom(data);
      } else if (data.hp !== undefined) {
        // Statut du joueur. On teste "!== undefined" et pas "if (data.hp)"
        // car hp peut valoir 0, et 0 est considéré comme "faux" en JS.
        // Les backticks ` ` permettent d'insérer des variables avec ${...}.
        playerHp.textContent = `HP: ${data.hp}/${data.max_hp} (${data.status})`;
      } else if (data.quest_id !== undefined) {
        // Une quête vient d'être acceptée
        appendLog(`[System] Quest: ${data.quest_id} - ${data.description}`);
        send('QUESTS'); // on redemande la liste pour la mettre à jour
      } else if (data.npc !== undefined) {
        // Un PNJ parle
        appendLog(`[${data.npc}]: ${data.dialogue}`);
      } else if (data.attacker_hp !== undefined) {
        // Résultat d'un combat
        appendLog(`[Combat] You hit for ${data.damage}. Target HP: ${data.target_hp}. Your HP: ${data.attacker_hp}. Status: ${data.status}`);
        send('STATUS'); // on rafraîchit nos PV
        if (data.status === 'victory') {
          // Victoire : le monstre a disparu, du butin est tombé,
          // une quête a pu avancer : on rafraîchit tout.
          send('LOOK');
          send('QUESTS');
          send('INVENTORY');
        }
      } else {
        // JSON valide mais non reconnu : affiché tel quel dans le log
        appendLog(line);
      }
    } catch(e) {
      // Le JSON était invalide : on affiche la ligne brute, sans planter
      appendLog(line);
    }
    return;
  }
 
  // --- Réponses JSON de type TABLEAU : OK [...] ---
  // Soit l'inventaire : OK ["épée","potion"]
  // Soit les quêtes   : OK [{"quest_id":"...","status":"..."}]
  if (line.startsWith('OK [')) {
    try {
      const data = JSON.parse(line.slice(3));
      // Comment les distinguer ?
      // - tableau vide, OU premier élément = texte (typeof ... === 'string') : inventaire
      // - sinon (éléments = objets) : quêtes
      if (data.length === 0 || typeof data[0] === 'string') {
        renderInventory(data);
      } else {
        renderQuests(data);
      }
    } catch(e) {
      appendLog(line);
    }
    return;
  }
 
  // --- Objet ramassé ---
  if (line.startsWith('OK taken=')) {
    appendLog(`[System] Item taken.`);
    send('LOOK');      // la salle a changé (l'objet n'y est plus)
    send('INVENTORY'); // l'inventaire a changé (il y est maintenant)
    return;
  }
 
  // --- Objet lâché (même logique) ---
  if (line.startsWith('OK dropped=')) {
    appendLog(`[System] Item dropped.`);
    send('LOOK');
    send('INVENTORY');
    return;
  }
 
  // --- Déplacement réussi : on redemande la nouvelle salle ---
  if (line.startsWith('OK room=')) {
    send('LOOK');
    return;
  }
 
  // --- Liste des joueurs : "OK players=3 alice bob carol" ---
  if (line.startsWith('OK players=')) {
    // 'OK players='.length = nombre de caractères du préfixe.
    // slice(...) garde ce qui vient APRÈS : text = "3 alice bob carol"
    const text = line.slice('OK players='.length);
 
    // split(' ') découpe aux espaces : ["3","alice","bob","carol"]
    // [0] = premier morceau = le nombre de joueurs
    whoCount.textContent = 'Players online: ' + text.split(' ')[0];
 
    // shift() retire le PLUS ANCIEN élément de la file whoQueue et le renvoie.
    // false = WHO explicite (bouton) : "!false" = true, on écrit dans le log.
    // true  = rafraîchissement auto : on n'écrit rien.
    if (!whoQueue.shift()) {
      appendLog(`[System] Players online: ${text}`);
    }
    return;
  }
 
  // --- Information de groupe : "OK group=group-0" ---
  if (line.startsWith('OK group=')) {
    myGroupID = line.slice('OK group='.length); // on retient l'id
    groupStatus.textContent = 'Group: ' + myGroupID; // on l'affiche
    appendLog(line);
    return;
  }
 
  // --- Le serveur confirme notre QUIT ---
  if (line === 'OK bye') {
    ws.close(); // déclenche ws.onclose : retour à l'écran de connexion
    return;
  }
 
  // --- ÉVÉNEMENTS (EVT) : le serveur parle sans qu'on ait demandé ---
  // Les "/.../" sont des expressions régulières (regex) :
  //   ^                    = début de la ligne
  //   (GLOBAL|ROOM|GROUP)  = l'un OU l'autre
  //   .test(line)          = renvoie true si la ligne correspond
 
  // Message de chat, quelle que soit la portée : va dans l'onglet Chat
  if (/^EVT (GLOBAL|ROOM|GROUP) CHAT /.test(line)) {
    appendChat(line);
    return;
  }
 
  // Combat ou réapparition dans la salle.
  // slice(9) enlève "EVT ROOM " (9 caractères) pour un affichage plus propre.
  if (/^EVT ROOM (COMBAT|RESPAWN) /.test(line)) {
    appendLog(`[System] ${line.slice(9)}`);
    return;
  }
 
  // Quelqu'un entre ou sort de TA salle
  if (/^EVT ROOM PRESENCE (ENTER|LEAVE) /.test(line)) {
    appendLog(`[System] ${line.slice(9)}`);
    send('LOOK');   // la liste "Players here" doit être mise à jour
    sendWho(true);  // et le compteur global, en silence
    return;
  }
 
  // Quelqu'un se connecte/déconnecte du jeu : on met juste le compteur à jour
  if (/^EVT GLOBAL PRESENCE (ENTER|LEAVE) /.test(line)) {
    sendWho(true);
    return;
  }
 
  // Quelqu'un quitte un groupe ET la ligne contient NOTRE pseudo : c'est nous.
  // includes : "la ligne CONTIENT ce texte quelque part ?"
  // "&&" = "et" : les deux conditions doivent être vraies.
  // Pas de return ici : la ligne continue vers appendLog juste en dessous.
  if (line.startsWith('EVT GROUP LEAVE') && line.includes(username)) {
    myGroupID = '';
    groupStatus.textContent = 'Not in a group.';
  }
 
  // --- Filet de sécurité ---
  // Toute ligne non reconnue arrive ici et va dans le log.
  // Utile pour déboguer : rien ne se perd silencieusement.
  appendLog(line);
}
 
 
// =====================================================================
// B. showGameView : passer de l'écran de connexion à l'écran de jeu
// Appelée une seule fois, quand le serveur confirme la connexion.
// =====================================================================
function showGameView() {
  loginView.classList.add('hidden');   // cache l'écran de connexion
  gameView.classList.remove('hidden'); // montre l'écran de jeu
 
  // On demande tout l'état initial. Les réponses arriveront plus tard
  // et passeront par handleLine.
  send('STATUS');
  send('INVENTORY');
  send('QUESTS');
  sendWho(true); // true = silencieux
 
  clearInterval(whoPollInterval); // sécurité : on arrête toute minuterie existante
  // setInterval exécute la fonction toutes les 5000 ms (5 s), sans fin.
  // Il renvoie un numéro qu'on garde pour pouvoir l'arrêter (clearInterval).
  whoPollInterval = setInterval(() => sendWho(true), 5000);
}
 
 
// =====================================================================
// C. FONCTIONS DE RENDU : transformer des données en éléments visibles
// Schéma : vider, boucler, créer, remplir, assembler.
// =====================================================================
 
// Reçoit un tableau de noms, par exemple ["épée","potion"]
function renderInventory(items) {
  // On VIDE la liste avant de la reconstruire, sinon les objets
  // s'empileraient (doublons) à chaque rafraîchissement.
  inventoryList.innerHTML = '';
 
  // Cas "inventaire vide" ("!items" protège contre null/undefined)
  if (!items || items.length === 0) {
    // innerHTML avec un texte fixe écrit par nous : sans danger
    inventoryList.innerHTML = '<li style="color:#ccc; font-size:0.9em;">Empty</li>';
    return; // rien d'autre à afficher
  }
 
  // Pour CHAQUE objet du tableau, on fabrique une ligne
  items.forEach(item => {
    // createElement crée un élément en mémoire (pas encore visible)
    const li = document.createElement('li');
 
    // .style.xxx modifie le style (équivalent d'un style="..." en HTML)
    li.style.display = 'flex';                 // enfants côte à côte
    li.style.justifyContent = 'space-between'; // nom à gauche, bouton à droite
    li.style.alignItems = 'center';            // centrés verticalement
    li.style.marginBottom = '4px';
 
    // textContent (et pas innerHTML) : le nom est affiché comme TEXTE.
    // Un objet nommé "<script>..." serait inoffensif (protection XSS).
    const span = document.createElement('span');
    span.textContent = item;
 
    const btn = document.createElement('button');
    btn.type = 'button'; // ne soumet aucun formulaire
    btn.textContent = 'Drop';
    btn.style.padding = '2px 5px';
    // Au clic : envoie "DROP épée". Le "() =>" retarde l'exécution jusqu'au clic.
    // La fonction se SOUVIENT de "item" (fermeture) : chaque bouton lâche SON objet.
    btn.addEventListener('click', () => send('DROP ' + item));
 
    // appendChild insère un élément DANS un autre (l'ordre compte)
    li.appendChild(span);
    li.appendChild(btn);
    inventoryList.appendChild(li); // ici le <li> devient visible
  });
}
 
// Reçoit un tableau d'objets quête : [{quest_id, status, progress}, ...]
function renderQuests(quests) {
  questsList.innerHTML = ''; // on vide
  if (!quests || quests.length === 0) {
    questsList.innerHTML = '<li style="color:#ccc; font-size:0.9em;">None</li>';
    return;
  }
  quests.forEach(q => { // q = une quête
    const li = document.createElement('li');
    li.style.marginBottom = '4px';
    // toUpperCase : "active" devient "ACTIVE" -> "[ACTIVE] kill_rats"
    li.textContent = `[${q.status.toUpperCase()}] ${q.quest_id}`;
    // Si la quête a une progression, on l'AJOUTE au texte avec += -> "... (2/5)"
    if (q.progress) li.textContent += ` (${q.progress})`;
    questsList.appendChild(li);
  });
}
 
// Reçoit l'objet salle, qui ressemble à :
// { room:{name, description, exits:{nord:..., sud:...}}, players:[...], items:[...], npcs:[...] }
function renderRoom(data) {
  // --- Texte simple ---
  roomName.textContent = data.room.name; // barre du haut
  roomDesc.textContent = data.room.description;
  // join(', ') colle les éléments d'un tableau avec ", " -> "alice, bob"
  roomPlayers.textContent = 'Players here: ' + data.players.join(', ');
 
  // --- Sorties : un bouton par direction ---
  exitsBox.innerHTML = ''; // on vide les anciens boutons
  // Object.keys renvoie les CLÉS d'un objet : {nord:..., sud:...} -> ["nord","sud"]
  Object.keys(data.room.exits).forEach((direction) => {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.textContent = direction;                                    // affiche "nord"
    btn.addEventListener('click', () => send('MOVE ' + direction)); // clic -> "MOVE nord"
    exitsBox.appendChild(btn);
  });
 
  // --- Objets au sol : un nom + un bouton Take ---
  roomItems.innerHTML = '';
  if (!data.items || data.items.length === 0) {
    roomItems.textContent = 'None';
  } else {
    data.items.forEach(item => {
      const row = document.createElement('div');
      row.className = 'row'; // className définit la classe CSS (ligne flex)
      row.style.alignItems = 'center';
      row.style.marginBottom = '5px';
 
      const span = document.createElement('span');
      span.textContent = item;
      span.style.flex = '1'; // le nom prend toute la place, le bouton va à droite
 
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.textContent = 'Take';
      btn.style.padding = '2px 5px';
      btn.addEventListener('click', () => send('TAKE ' + item));
 
      row.appendChild(span);
      row.appendChild(btn);
      roomItems.appendChild(row);
    });
  }
 
  // --- PNJ : même structure, mais 3 boutons au lieu d'un ---
  roomNpcs.innerHTML = '';
  if (!data.npcs || data.npcs.length === 0) {
    roomNpcs.textContent = 'None';
  } else {
    data.npcs.forEach(npc => {
      const row = document.createElement('div');
      row.className = 'row';
      row.style.alignItems = 'center';
      row.style.marginBottom = '5px';
 
      const span = document.createElement('span');
      span.textContent = npc;
      span.style.flex = '1';
 
      // Trois boutons créés pareil, qui envoient chacun une commande différente
      const btnTalk = document.createElement('button');
      btnTalk.type = 'button';
      btnTalk.textContent = 'Talk';
      btnTalk.style.padding = '2px 5px';
      btnTalk.addEventListener('click', () => send('TALK ' + npc)); // parler
 
      const btnAttack = document.createElement('button');
      btnAttack.type = 'button';
      btnAttack.textContent = 'Atk';
      btnAttack.style.padding = '2px 5px';
      btnAttack.addEventListener('click', () => send('ATTACK ' + npc)); // attaquer
 
      const btnQuest = document.createElement('button');
      btnQuest.type = 'button';
      btnQuest.textContent = 'Quest';
      btnQuest.style.padding = '2px 5px';
      btnQuest.addEventListener('click', () => send('QUEST ' + npc)); // demander une quête
 
      // On assemble la ligne : nom puis 3 boutons, dans cet ordre
      row.appendChild(span);
      row.appendChild(btnTalk);
      row.appendChild(btnAttack);
      row.appendChild(btnQuest);
      roomNpcs.appendChild(row);
    });
  }
}
 
// Ajoute une ligne dans l'onglet Chat
function appendChat(line) {
  chatLog.textContent += line + '\n';       // += ajoute à la fin ; \n = retour à la ligne
  chatLog.scrollTop = chatLog.scrollHeight; // défile tout en bas (dernier message visible)
}
 
// Ajoute une ligne dans l'onglet Log (identique, autre zone)
function appendLog(line) {
  eventLog.textContent += line + '\n';
  eventLog.scrollTop = eventLog.scrollHeight;
}
 
 
// =====================================================================
// D. ACTIONS DU JOUEUR : transformer clics et formulaires en commandes
// Schéma des formulaires : empêcher, lire, vérifier, envoyer, vider.
// =====================================================================
 
// --- Chat ---
document.getElementById('chat-form').addEventListener('submit', (event) => {
  event.preventDefault();                                      // pas de rechargement de page
  const scope = document.getElementById('chat-scope').value;   // "GLOBAL", "ROOM" ou "GROUP"
  const input = document.getElementById('chat-input');         // gardé pour pouvoir le vider
  const message = input.value.trim();                          // texte sans espaces autour
  if (message === '') {
    return; // message vide : on n'envoie rien
  }
  send('CHAT ' + scope + ' ' + message); // ex. "CHAT ROOM salut"
  input.value = '';                      // on vide le champ
});
 
// --- Groupes ---
document.getElementById('group-create-btn').addEventListener('click', () => {
  send('GROUP CREATE'); // le serveur répondra "OK group=..."
});
 
document.getElementById('group-leave-btn').addEventListener('click', () => {
  send('GROUP LEAVE');
  myGroupID = '';                            // mise à jour locale immédiate
  groupStatus.textContent = 'Not in a group.';
});
 
// Inviter : même schéma que le chat
document.getElementById('group-invite-form').addEventListener('submit', (event) => {
  event.preventDefault();
  const input = document.getElementById('invite-username');
  const name = input.value.trim();
  if (name === '') {
    return;
  }
  send('GROUP INVITE ' + name); // ex. "GROUP INVITE alice"
  input.value = '';
});
 
// Rejoindre : pareil, avec l'id du groupe
document.getElementById('group-join-form').addEventListener('submit', (event) => {
  event.preventDefault();
  const input = document.getElementById('join-groupid');
  const groupID = input.value.trim();
  if (groupID === '') {
    return;
  }
  send('GROUP JOIN ' + groupID); // ex. "GROUP JOIN group-0"
  input.value = '';
});
 
// --- Boutons du haut ---
// false = WHO explicite : la réponse sera écrite dans le log
document.getElementById('who-btn').addEventListener('click', () => sendWho(false));
// QUIT : le serveur répond "OK bye", ce qui déclenche ws.close()
document.getElementById('quit-btn').addEventListener('click', () => send('QUIT'));
