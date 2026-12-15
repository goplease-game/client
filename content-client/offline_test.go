package contentclient_test

import (
	"reflect"
	"testing"

	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// Without the server the roster shows the default party the game itself
// has: the same heroes the server would send, ready for battle.
func TestLocalDefaultParty(t *testing.T) {
	p := contentclient.LocalDefaultParty()

	if !p.IsDefault || p.Name != party.DefaultName || p.Description != party.DefaultDescription {
		t.Errorf("got %q (%q), default %v; want the default party", p.Name, p.Description, p.IsDefault)
	}
	if !p.Valid || len(p.Problems) != 0 {
		t.Errorf("valid %v, problems %v; want a party ready for battle", p.Valid, p.Problems)
	}
	if got, want := p.Lineup(), party.Default(); !reflect.DeepEqual(got, want) {
		t.Errorf("lineup %+v, want %+v", got, want)
	}

	// The party is a copy: changing it leaves the next one as it was.
	for _, u := range p.Units {
		for slot := range u.Abilities {
			u.Abilities[slot] = ""
		}
	}
	if got, want := contentclient.LocalDefaultParty().Lineup(), party.Default(); !reflect.DeepEqual(got, want) {
		t.Errorf("after a change to an earlier copy: lineup %+v, want %+v", got, want)
	}
}

// The catalog lists every ability of the game, in its order, with what the
// roster shows of it.
func TestLocalAbilities(t *testing.T) {
	got := contentclient.LocalAbilities()
	all := ability.All()
	if len(got) != len(all) {
		t.Fatalf("%d abilities, want %d", len(got), len(all))
	}
	for i, a := range all {
		want := contentclient.Ability{
			ID: a.ID, Name: a.Name, Description: a.Description, Kind: a.Kind(), AttackReq: a.Requirement(),
		}
		if got[i] != want {
			t.Errorf("ability %d: got %+v, want %+v", i, got[i], want)
		}
	}
}
