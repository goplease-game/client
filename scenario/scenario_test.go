package scenario_test

import (
	"testing"

	"github.com/goplease-game/client/scenario"
	"github.com/goplease-game/game-server/party"
)

func TestPlayPartyGivesPlayerTheirHeroes(t *testing.T) {
	p := party.Default()
	p.Units[0].Name = "Basil"

	sc := scenario.Load(scenario.Default).PlayParty(p)

	if got := sc.P1.Units[0].Name; got != "Basil" {
		t.Fatalf("first unit of player 1 = %q, want Basil", got)
	}
	if got := sc.P2.Units[0].Name; got != party.Default().Units[0].Name {
		t.Fatalf("bot's first unit = %q, want the default hero", got)
	}
	for _, u := range sc.P1.Units {
		if u.OwnerID != sc.P1.ID {
			t.Fatalf("unit %q is owned by %v, want player 1", u.Name, u.OwnerID)
		}
	}
}
