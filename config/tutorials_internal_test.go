package config

import (
	"slices"
	"testing"

	"github.com/goplease-game/client/scenario"
	"github.com/goplease-game/client/tutorial"
	"github.com/goplease-game/game-server/party"
)

// Progress saved by name carries over to IDs; IDs, and names no longer
// known, stay as they are.
func TestMigrateTutorials(t *testing.T) {
	got := migrateTutorials([]string{"Ambush!", "basics", "Get to know the Basics", "Boxed In", "Gone"})
	if want := []string{"ambush", "basics", "boxed_in", "Gone"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Every ID progress is carried over to is one a chapter really has: a typo
// would lose the player's win.
func TestLegacyTutorialIDsExist(t *testing.T) {
	known := map[string]bool{tutorial.Basics.ID: true}
	for id := range scenario.Scenarios {
		known[scenario.Load(id, party.Default()).Tutorial.ID] = true
	}
	for name, id := range legacyTutorialIDs {
		if !known[id] {
			t.Errorf("%q is carried over to %q, which no chapter has", name, id)
		}
	}
}
