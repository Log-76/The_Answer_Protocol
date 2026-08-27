# Les bases de Go — Référence pour le projet TAP

## 1. Structure d'un fichier Go

```go
package main // chaque fichier appartient à un package

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Hello TAP")
}
```

- Un projet = plusieurs **packages** (dossiers). `main` est le point d'entrée exécutable.
- Une fonction `main()` dans un package `main` = obligatoire pour produire un binaire.
- Pas de point-virgule à la fin des lignes (le compilateur les ajoute pour toi).

## 2. Variables et types

```go
var name string = "alice"     // déclaration explicite
var hp int = 100
age := 25                     // déclaration courte, type inféré (uniquement dans une fonction)

const MaxHP = 100              // constante

var isAlive bool = true
var damage float64 = 12.5
```

### Types de base
| Type | Exemple |
|---|---|
| `string` | `"hello"` |
| `int`, `int32`, `int64` | `42` |
| `float64` | `3.14` |
| `bool` | `true` / `false` |
| `byte` (= `uint8`) | utilisé pour manipuler du texte brut |
| `rune` (= `int32`) | un caractère Unicode |

### Zero values
Une variable non initialisée a une valeur par défaut (pas de `null`/`None`) :
```go
var hp int       // 0
var name string  // ""
var alive bool   // false
var room *Room   // nil (pointeur)
```

## 3. Slices et maps (listes et dictionnaires)

```go
// Slice (liste dynamique)
var inventory []string
inventory = append(inventory, "sword")
inventory = append(inventory, "shield")

items := []string{"ale", "bread"} // littéral

for i, item := range items {
	fmt.Println(i, item)
}

// Map (dictionnaire)
exits := map[string]string{
	"north": "tavern",
	"east":  "shop",
}
exits["south"] = "cellar"

room, exists := exits["north"] // exists = false si la clé n'existe pas
delete(exits, "south")

for direction, target := range exits {
	fmt.Println(direction, "->", target)
}
```

## 4. Fonctions

```go
func Add(a int, b int) int {
	return a + b
}

// Types identiques regroupables
func Add(a, b int) int {
	return a + b
}

// Plusieurs valeurs de retour (très courant en Go pour les erreurs)
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

result, err := Divide(10, 2)
if err != nil {
	fmt.Println("Erreur:", err)
}
```

## 5. Gestion des erreurs — le pattern central de Go

Pas d'exceptions (`try/catch`). Chaque fonction qui peut échouer renvoie une `error` en dernière valeur, à vérifier **explicitement** :

```go
data, err := os.ReadFile("world.yaml")
if err != nil {
	return fmt.Errorf("failed to load world: %w", err)
}
```

- `%w` dans `fmt.Errorf` "wrap" l'erreur d'origine (permet de la remonter avec `errors.Is` / `errors.As`).
- Convention Go : on vérifie l'erreur **immédiatement**, pas de logique métier avant.

## 6. Pointeurs

```go
func TakeDamage(p *Player, amount int) {
	p.HP -= amount // modifie directement le Player original
}

player := Player{HP: 100}
TakeDamage(&player, 30) // & = adresse de player
fmt.Println(player.HP)  // 70
```

- `*Player` = "pointeur vers Player" (type)
- `&player` = "adresse de player" (obtenir un pointeur)
- `p.HP` = Go déréférence automatiquement, pas besoin de `(*p).HP`

Sans pointeur, la fonction reçoit une **copie** et les modifications ne sont pas visibles à l'extérieur.

## 7. Struct + méthodes (l'équivalent des classes)

Go n'a pas de classes — struct + méthodes avec receiver remplissent ce rôle.

```go
type Player struct {
	Name      string
	HP        int
	Inventory []string
}

// Méthode avec receiver pointeur (peut modifier l'objet)
func (p *Player) TakeDamage(amount int) {
	p.HP -= amount
	if p.HP < 0 {
		p.HP = 0
	}
}

// Méthode avec receiver valeur (lecture seule, reçoit une copie)
func (p Player) IsAlive() bool {
	return p.HP > 0
}

// "Constructeur" = simple fonction New...
func NewPlayer(name string) *Player {
	return &Player{Name: name, HP: 100}
}
```

```go
p := NewPlayer("alice")
p.TakeDamage(30)
fmt.Println(p.IsAlive()) // true
```

### Composition (pas d'héritage)
```go
type NPC struct {
	Name     string
	Dialogue []string
}

func (n *NPC) Talk() string {
	return n.Dialogue[0]
}

type Enemy struct {
	NPC    // embedding : Enemy hérite des champs/méthodes de NPC
	Damage int
}
```
```go
e := Enemy{NPC: NPC{Name: "Goblin", Dialogue: []string{"Grr!"}}, Damage: 5}
e.Talk() // accès direct grâce à l'embedding
```

### Public / privé = casse du nom
```go
type Room struct {
	Name        string // exporté (accessible hors du package)
	description string // privé (accessible seulement dans ce package)
}
```

## 8. Interfaces (polymorphisme, duck typing)

Pas de mot-clé `implements` : un type satisfait une interface simplement en ayant les bonnes méthodes.

```go
type Combatant interface {
	TakeDamage(amount int)
	IsAlive() bool
}

func Attack(target Combatant, damage int) {
	target.TakeDamage(damage)
	if !target.IsAlive() {
		fmt.Println("Target defeated!")
	}
}
```
`Player` et `Enemy` satisfont automatiquement `Combatant` s'ils ont ces deux méthodes — utile pour que `ATTACK` fonctionne pareil sur un joueur ou un NPC ennemi.

## 9. defer — garantir l'exécution en fin de fonction

Remplace le `with` de Python / `finally` :

```go
func LoadWorld(path string) (*World, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close() // exécuté juste avant que la fonction ne retourne, quoi qu'il arrive

	var world World
	err = yaml.NewDecoder(f).Decode(&world)
	return &world, err
}
```

`defer` s'exécute en LIFO si plusieurs `defer` sont empilés dans la même fonction.

## 10. Lecture/écriture de fichiers

```go
// Lire tout le fichier en une fois (le plus simple)
data, err := os.ReadFile("world.yaml")

// Ouvrir manuellement (pour du streaming, gros fichiers)
f, err := os.Open("world.yaml")
defer f.Close()

// Écrire
err = os.WriteFile("out.txt", []byte("hello"), 0644)
```

## 11. JSON / YAML

```go
type Room struct {
	Name  string            `json:"name" yaml:"name"`
	Exits map[string]string `json:"exits" yaml:"exits"`
}

// JSON (stdlib)
json.Unmarshal(data, &room)
out, _ := json.Marshal(room)

// YAML (nécessite gopkg.in/yaml.v3)
yaml.Unmarshal(data, &room)
out, _ := yaml.Marshal(room)
```

Les **tags** entre backticks (`` `json:"name"` ``) indiquent au parser comment mapper les clés du fichier vers les champs de la struct.

## 12. Concurrence — goroutines et channels

Central pour un serveur TCP multi-clients comme TAP.

### Goroutines (threads légers)
```go
go handleClient(conn) // lance une fonction en tâche de fond, non bloquant
```

### Channels (communication entre goroutines)
```go
messages := make(chan string)

go func() {
	messages <- "player joined" // envoyer dans le channel
}()

msg := <-messages // recevoir (bloquant jusqu'à réception)
fmt.Println(msg)
```

### Mutex (protéger un état partagé, ex: la liste des joueurs connectés)
```go
import "sync"

type GameState struct {
	mu      sync.Mutex
	Players map[string]*Player
}

func (g *GameState) AddPlayer(p *Player) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Players[p.Name] = p
}
```

Exemple typique pour TAP — une goroutine par client connecté :
```go
listener, _ := net.Listen("tcp", ":4242")
for {
	conn, err := listener.Accept()
	if err != nil {
		continue
	}
	go handleClient(conn) // chaque client géré dans sa propre goroutine
}
```

## 13. Packages et organisation du projet

```
tap/
├── go.mod
├── cmd/
│   ├── server/main.go
│   ├── client-cli/main.go
│   └── client-gui/main.go
├── internal/
│   ├── world/       // package world : chargement/validation du monde
│   ├── player/       // package player
│   ├── protocol/      // package protocol : parsing des commandes RFC 42TAP
│   └── combat/        // package combat
```

```go
// internal/world/world.go
package world

func Load(path string) (*World, error) { ... }
```
```go
// cmd/server/main.go
package main

import "github.com/<login>/tap/internal/world"

func main() {
	w, err := world.Load("data/world.yaml")
}
```

## 14. Tests

```go
// player_test.go
package player

import "testing"

func TestTakeDamage(t *testing.T) {
	p := NewPlayer("alice")
	p.TakeDamage(30)
	if p.HP != 70 {
		t.Errorf("expected HP 70, got %d", p.HP)
	}
}
```
```bash
go test ./...
```

## 15. Commandes essentielles

| Commande | Effet |
|---|---|
| `go mod init <module>` | Initialise le `go.mod` |
| `go get <package>@latest` | Ajoute une dépendance |
| `go mod tidy` | Nettoie/synchronise les dépendances |
| `go run ./cmd/server` | Compile + exécute directement |
| `go build ./cmd/server` | Compile en binaire |
| `go test ./...` | Lance tous les tests |
| `go vet ./...` | Analyse statique (bugs potentiels) |
| `gofmt -w .` | Formate le code automatiquement |

## Pour aller plus loin
- Tour officiel interactif : https://go.dev/tour/
- Documentation stdlib : https://pkg.go.dev/std
- Effective Go (bonnes pratiques) : https://go.dev/doc/effective_go
