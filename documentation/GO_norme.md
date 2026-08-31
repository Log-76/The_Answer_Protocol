# Fiche norme — Go (projet TAP)

## 1. Formatage — `gofmt`

Le formatage n'est **pas négociable** en Go : un seul style officiel, appliqué par l'outil.

```bash
gofmt -l .      # liste les fichiers mal formatés (sans les modifier)
gofmt -d .      # affiche le diff des changements proposés (sans modifier)
gofmt -w .      # applique le reformatage directement
gofmt -s -w .   # applique le reformatage + simplifie certaines constructions
```
Équivalent via la commande `go` :
```bash
go fmt ./...
```

**Règles imposées par gofmt (non configurables) :**
- Indentation en **tabs**, jamais en espaces
- Accolade `{` toujours sur la même ligne que `func`, `if`, `for`, `switch`...
- Alignement automatique des champs de struct et des imports
- Regroupement des imports (stdlib d'abord, puis externes, séparés par une ligne vide)

## 2. Analyse statique — `go vet`

Détecte des bugs qui compilent mais sont probablement des erreurs (mauvais format `Printf`, struct comparée par erreur, etc.).
```bash
go vet ./...
```

## 3. Linters additionnels

| Outil | Rôle | Installation |
|---|---|---|
| `staticcheck` | Linter de référence, très complet | `go install honnef.co/go/tools/cmd/staticcheck@latest` |
| `golangci-lint` | Meta-linter (agrège staticcheck, govet, gofmt...) | `go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest` |

```bash
staticcheck ./...
golangci-lint run
```

⚠️ Après `go install`, si la commande n'est pas trouvée : ajouter `$(go env GOPATH)/bin` au `PATH`.
```bash
export PATH=$PATH:$(go env GOPATH)/bin   # à mettre dans ~/.zshrc ou ~/.bashrc
```

## 4. Conventions de nommage

| Élément | Convention | Exemple |
|---|---|---|
| Package | court, minuscule, sans underscore | `world`, `combat` (pas `World`, `combat_system`) |
| Fonction/type exporté (public) | `PascalCase`, commence par une majuscule | `LoadWorld`, `Room` |
| Fonction/variable privée | `camelCase`, commence par une minuscule | `validateWorld`, `roomID` |
| Acronymes | toujours en majuscules complètes | `HP`, `ID`, `NPC`, `URL` (jamais `Hp`, `Id`) |
| Interface à une méthode | souvent suffixée `-er` | `Reader`, `Combatant` |
| Erreur | variable nommée `err` | quasi universel |
| Constantes | `PascalCase` ou `SCREAMING_SNAKE` selon contexte | `MaxHP`, souvent pas de underscore en Go |

## 5. Style de code (Effective Go / Go Code Review Comments)

- **Erreurs vérifiées immédiatement** après l'appel, jamais de logique avant :
```go
data, err := os.Open(file)
if err != nil {
	return nil, err
}
```
- **Retours anticipés** (`early return`) plutôt que des `if/else` imbriqués :
```go
if err != nil {
	return nil, err
}
// suite normale, pas de else
```
- **Commentaires** : expliquent le *pourquoi*, pas le *quoi*. Pas de `// increment i` sur `i++`.
- **Doc comments** sur toute fonction/type exporté, commençant par son nom :
```go
// LoadWorld reads and validates the world data from the given YAML file.
func LoadWorld(file string) (*World, error) { ... }
```
- Éviter les abstractions/génériques prématurés — privilégier la simplicité.
- Pas de point-virgule explicite (le compilateur les gère).

## 6. Gestion des dépendances (pas de venv en Go)

Chaque module a son propre `go.mod` / `go.sum`, isolation automatique sans activation manuelle.

```bash
go mod init <module>       # initialiser un module
go get <package>@latest    # ajouter une dépendance
go mod tidy                # nettoyer/synchroniser go.mod et go.sum
```

## 7. Structure de projet (convention communautaire Go)

```
.
├── cmd/                 # points d'entrée exécutables (un dossier par binaire)
│   ├── server/main.go
│   ├── client-cli/main.go
│   └── client-gui/main.go
└── internal/             # packages internes, non exportables hors module
    ├── world/
    ├── player/
    ├── protocol/
    └── combat/
```

## 8. Commandes essentielles — récapitulatif

```bash
gofmt -w .              # formater
go vet ./...            # analyse statique stdlib
staticcheck ./...       # linter avancé
golangci-lint run       # meta-linter
go build ./...          # compiler
go run ./cmd/server     # compiler + exécuter
go test ./...           # lancer les tests
go clean                # nettoyer le cache de build
```

Enchaînement typique avant un commit :
```bash
gofmt -w . && go vet ./... && staticcheck ./... && go build ./... && go test ./...
```

## 9. Pour le Makefile du projet (exigé par le sujet)

```makefile
fmt:
	gofmt -w .

lint:
	gofmt -l .
	go vet ./...
	golangci-lint run

build:
	go build -o bin/server ./cmd/server
	go build -o bin/client-cli ./cmd/client-cli
	go build -o bin/client-gui ./cmd/client-gui

test:
	go test ./...

clean:
	go clean
	rm -rf bin/
```

## 10. Sources officielles
- Effective Go (guide de référence) : https://go.dev/doc/effective_go
- Go Code Review Comments : https://go.dev/wiki/CodeReviewComments
- Documentation gofmt : https://go.dev/src/cmd/gofmt/doc.go
- staticcheck : https://staticcheck.dev
- golangci-lint : https://golangci-lint.run
