package arena

import (
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ws"
	"github.com/goplease-game/game-server/ability"
)

// The player does not command a pet: the bot plays for it with auto battle off, and leaves the
// next unit to the player.
func TestPetPlaysByItself(t *testing.T) {
	pet := &ds.Unit{ID: "cat", Name: "Cat", Pet: true, CurrentAP: 1, CurrentMP: 3, Abilities: []ability.ID{ability.Heal}}
	s, server := autoScreen(pet, func() Advice { return Advice{} })
	s.disableNextActionBtn()
	s.enableNextActionBtn()
	s.selectUnit(pet)
	if s.selectedUnitID != "" || !s.nextActionBtn.GetWidget().Disabled {
		t.Error("the player commands the pet")
	}
	waitAuto(s)
	if len(server.sent) != 1 || server.sent[0].Action != ws.EndTurnAction {
		t.Fatalf("it does %v, not end its turn", server.sent)
	}

	pet.Pet = false
	s.enableNextActionBtn()
	waitAuto(s)
	if len(server.sent) != 1 || s.nextActionBtn.GetWidget().Disabled {
		t.Error("the player does not command their own unit")
	}
}
