package controlspec

const (
	// PowerID is the rack's Power switch: all of the rack is dark without it.
	PowerID = "power-sw"
	// ModelOnID is on no panel: it has the model drawn (1) or not (0), as
	// MODEL's OFF and back do, for a program that knows no model to turn to.
	ModelOnID = "model-on"
)

// SceneID is the control a scene means by id. Scenes were made when Power and
// MODEL's OFF were one switch, and a rack takes no power from its own player.
func SceneID(id string) string {
	if id == PowerID {
		return ModelOnID
	}
	return id
}
