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


	ws.onerror = () => {
		status.textContent = 'ERR 900 CONNECTION_FAILED';
		status.classList.add('error');
		connectButton.disabled = false;
	};

	ws.onclose= () => {
		clearInterval(whoPollInterval);
		whoPollInterval = null;
		if (!gameView.classList.contains('hidden')) {
			gameView.classList.add('hidden');
			loginView.classList.remove('hidden');
			status.textContent = 'Disconnected.';
			status.classList.remove('error');
		}
		connectButton.disabled = false;
	};
	ws.onmessage = (event) => handleLine(event.data, username);
}

function send(cmd) {
  if (ws && ws.readyState === WebSocket.OPEN) {
    ws.send(cmd);
  }
}
