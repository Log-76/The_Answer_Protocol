// il recupere l element grace a sont id definie dans index.html
const loginview = document.getElementById("login-view")
const gameview = document.getElementById("game-view")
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

function openConnection(usermane){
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

// --- Server line dispatch (mirrors the CLI's own logic) ---
function handleLine(line, username) {
  if (line === 'OK hello proto=1') {
    send('CONNECT ' + username);
    return;
  }

  if (line === 'OK connected') {
    showGameView();
    send('LOOK');
    return;
  }

  if (line.startsWith('ERR 201 NAME_IN_USE')) {
    status.textContent = 'Username already taken.';
    status.classList.add('error');
    connectButton.disabled = false;
    ws.close();
    return;
  }

  if (line.startsWith('OK {')) {
    try {
      const data = JSON.parse(line.slice(3));
      if (data.room) {
        renderRoom(data);
      } else if (data.hp !== undefined) {
        playerHp.textContent = `HP: ${data.hp}/${data.max_hp} (${data.status})`;
      } else if (data.quest_id !== undefined) {
        appendLog(`[System] Quest: ${data.quest_id} - ${data.description}`);
        send('QUESTS');
      } else if (data.npc !== undefined) {
        appendLog(`[${data.npc}]: ${data.dialogue}`);
      } else if (data.attacker_hp !== undefined) {
        appendLog(`[Combat] You hit for ${data.damage}. Target HP: ${data.target_hp}. Your HP: ${data.attacker_hp}. Status: ${data.status}`);
        send('STATUS');
        if (data.status === 'victory') {
          send('LOOK');
          send('QUESTS');
          send('INVENTORY');
        }
      } else {
        appendLog(line);
      }
    } catch(e) {
      appendLog(line);
    }
    return;
  }

  if (line.startsWith('OK [')) {
    try {
      const data = JSON.parse(line.slice(3));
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

  if (line.startsWith('OK taken=')) {
    appendLog(`[System] Item taken.`);
    send('LOOK');
    send('INVENTORY');
    return;
  }

  if (line.startsWith('OK dropped=')) {
    appendLog(`[System] Item dropped.`);
    send('LOOK');
    send('INVENTORY');
    return;
  }

  if (line.startsWith('OK room=')) {
    send('LOOK');
    return;
  }

  if (line.startsWith('OK players=')) {
    const text = line.slice('OK players='.length);
    whoCount.textContent = 'Players online: ' + text.split(' ')[0]; // Just the count for the top bar
    if (!whoQueue.shift()) {
      appendLog(`[System] Players online: ${text}`);
    }
    return;
  }

  if (line.startsWith('OK group=')) {
    myGroupID = line.slice('OK group='.length);
    groupStatus.textContent = 'Group: ' + myGroupID;
    appendLog(line);
    return;
  }

  if (line === 'OK bye') {
    ws.close();
    return;
  }

  if (/^EVT (GLOBAL|ROOM|GROUP) CHAT /.test(line)) {
    appendChat(line);
    return;
  }

  if (/^EVT ROOM (COMBAT|RESPAWN) /.test(line)) {
    appendLog(`[System] ${line.slice(9)}`);
    return;
  }

  if (/^EVT ROOM PRESENCE (ENTER|LEAVE) /.test(line)) {
    appendLog(`[System] ${line.slice(9)}`);
    send('LOOK');
    sendWho(true);
    return;
  }

  if (/^EVT GLOBAL PRESENCE (ENTER|LEAVE) /.test(line)) {
    sendWho(true);
    return;
  }

  if (line.startsWith('EVT GROUP LEAVE') && line.includes(username)) {
    myGroupID = '';
    groupStatus.textContent = 'Not in a group.';
  }

  appendLog(line);
}

function showGameView() {
  loginView.classList.add('hidden');
  gameView.classList.remove('hidden');
  send('STATUS');
  send('INVENTORY');
  send('QUESTS');
  sendWho(true);
  clearInterval(whoPollInterval);
  whoPollInterval = setInterval(() => sendWho(true), 5000);
}

function renderInventory(items) {
  inventoryList.innerHTML = '';
  if (!items || items.length === 0) {
    inventoryList.innerHTML = '<li style="color:#ccc; font-size:0.9em;">Empty</li>';
    return;
  }
  items.forEach(item => {
    const li = document.createElement('li');
    li.style.display = 'flex';
    li.style.justifyContent = 'space-between';
    li.style.alignItems = 'center';
    li.style.marginBottom = '4px';
    
    const span = document.createElement('span');
    span.textContent = item;
    
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.textContent = 'Drop';
    btn.style.padding = '2px 5px';
    btn.addEventListener('click', () => send('DROP ' + item));
    
    li.appendChild(span);
    li.appendChild(btn);
    inventoryList.appendChild(li);
  });
}

function renderQuests(quests) {
  questsList.innerHTML = '';
  if (!quests || quests.length === 0) {
    questsList.innerHTML = '<li style="color:#ccc; font-size:0.9em;">None</li>';
    return;
  }
  quests.forEach(q => {
    const li = document.createElement('li');
    li.style.marginBottom = '4px';
    li.textContent = `[${q.status.toUpperCase()}] ${q.quest_id}`;
    if (q.progress) li.textContent += ` (${q.progress})`;
    questsList.appendChild(li);
  });
}

function renderRoom(data) {
  roomName.textContent = data.room.name;
  roomDesc.textContent = data.room.description;
  roomPlayers.textContent = 'Players here: ' + data.players.join(', ');

  exitsBox.innerHTML = '';
  Object.keys(data.room.exits).forEach((direction) => {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.textContent = direction;
    btn.addEventListener('click', () => send('MOVE ' + direction));
    exitsBox.appendChild(btn);
  });
  
  roomItems.innerHTML = '';
  if (!data.items || data.items.length === 0) {
    roomItems.textContent = 'None';
  } else {
    data.items.forEach(item => {
      const row = document.createElement('div');
      row.className = 'row';
      row.style.alignItems = 'center';
      row.style.marginBottom = '5px';
      
      const span = document.createElement('span');
      span.textContent = item;
      span.style.flex = '1';
      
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
      
      const btnTalk = document.createElement('button');
      btnTalk.type = 'button';
      btnTalk.textContent = 'Talk';
      btnTalk.style.padding = '2px 5px';
      btnTalk.addEventListener('click', () => send('TALK ' + npc));
      
      const btnAttack = document.createElement('button');
      btnAttack.type = 'button';
      btnAttack.textContent = 'Atk';
      btnAttack.style.padding = '2px 5px';
      btnAttack.addEventListener('click', () => send('ATTACK ' + npc));
      
      const btnQuest = document.createElement('button');
      btnQuest.type = 'button';
      btnQuest.textContent = 'Quest';
      btnQuest.style.padding = '2px 5px';
      btnQuest.addEventListener('click', () => send('QUEST ' + npc));
      
      row.appendChild(span);
      row.appendChild(btnTalk);
      row.appendChild(btnAttack);
      row.appendChild(btnQuest);
      roomNpcs.appendChild(row);
    });
  }
}

function appendChat(line) {
  chatLog.textContent += line + '\n';
  chatLog.scrollTop = chatLog.scrollHeight;
}

function appendLog(line) {
  eventLog.textContent += line + '\n';
  eventLog.scrollTop = eventLog.scrollHeight;
}

// --- Chat ---
document.getElementById('chat-form').addEventListener('submit', (event) => {
  event.preventDefault();
  const scope = document.getElementById('chat-scope').value;
  const input = document.getElementById('chat-input');
  const message = input.value.trim();
  if (message === '') {
    return;
  }
  send('CHAT ' + scope + ' ' + message);
  input.value = '';
});

// --- Group actions ---
document.getElementById('group-create-btn').addEventListener('click', () => {
  send('GROUP CREATE');
});

document.getElementById('group-leave-btn').addEventListener('click', () => {
  send('GROUP LEAVE');
  myGroupID = '';
  groupStatus.textContent = 'Not in a group.';
});

document.getElementById('group-invite-form').addEventListener('submit', (event) => {
  event.preventDefault();
  const input = document.getElementById('invite-username');
  const name = input.value.trim();
  if (name === '') {
    return;
  }
  send('GROUP INVITE ' + name);
  input.value = '';
});

document.getElementById('group-join-form').addEventListener('submit', (event) => {
  event.preventDefault();
  const input = document.getElementById('join-groupid');
  const groupID = input.value.trim();
  if (groupID === '') {
    return;
  }
  send('GROUP JOIN ' + groupID);
  input.value = '';
});

// --- Top bar actions ---
document.getElementById('who-btn').addEventListener('click', () => sendWho(false));
document.getElementById('quit-btn').addEventListener('click', () => send('QUIT'));