module the_answer_protocol

go 1.25.1

require (
	fyne.io/fyne/v2 v2.5.0       // GUI client (fenêtre, boutons, listes, etc.)
	github.com/google/uuid v1.6.0 // ID uniques pour les instances d'items
	gopkg.in/yaml.v3 v3.0.1       // Parsing des données du monde (si YAML plutôt que JSON)
	github.com/gorilla/websocket v1.5.3
)