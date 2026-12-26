package crawler

import (
	"maps"
	"slices"
	"testing"
)

// The map stays as it was when the chalk was stolen, until there is chalk again.
func TestTheMapStaysAsItWasStolen(t *testing.T) {
	r := robbedRun(t, 5)
	tickUntil(t, r, "the chalk is not stolen", func() bool { return !r.HasMap() })
	old := maps.Clone(r.OldMap())
	start := r.Level.Start
	if len(old) == 0 || !r.OnMap(start) {
		t.Fatal("nothing is left of the map")
	}
	r.thief = nil
	r = reload(t, r)
	r.heroes[0].cell = r.Level.Exit
	r.look()
	if !r.Seen(r.Level.Exit) || r.OnMap(r.Level.Exit) || !maps.Equal(r.OldMap(), old) {
		t.Error("the map is drawn on with no chalk")
	}
	r.Stash(ItemChalk)
	if !r.Use(slices.Index(r.Bag(), ItemChalk)) || !r.OnMap(r.Level.Exit) || len(r.OldMap()) > 0 {
		t.Error("the map is not drawn on with chalk")
	}
}
