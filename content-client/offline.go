package contentclient

import (
	"maps"

	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// LocalDefaultParty is the default party as the content server serves it,
// built from the game's own rules: what the roster shows when the server
// cannot be reached. It has no ID, which only the server gives it.
func LocalDefaultParty() *Party {
	def := party.Default()

	units := make([]PartyUnit, len(def.Units))
	for i, u := range def.Units {
		units[i] = PartyUnit{Unit: u}
		units[i].Abilities = maps.Clone(u.Abilities)
	}

	return &Party{
		Name:        party.DefaultName,
		Description: party.DefaultDescription,
		IsDefault:   true,
		Valid:       def.Valid(),
		Problems:    def.Problems(),
		Units:       units,
	}
}

// LocalAbilities is the ability catalog as the content server serves it,
// built from the game's own abilities, in catalog order.
func LocalAbilities() []Ability {
	all := ability.All()
	out := make([]Ability, len(all))
	for i, a := range all {
		out[i] = Ability{
			ID:          a.ID,
			Name:        a.Name,
			Description: a.Description,
			Kind:        a.Kind(),
			AttackReq:   a.Requirement(),
		}
	}

	return out
}
