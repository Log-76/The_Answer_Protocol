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
