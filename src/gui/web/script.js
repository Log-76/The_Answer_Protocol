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