//go:build !js

package screen

import (
	"slices"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/savefile"
)

// adventureItems makes the Adventure button, and returns the names of what is in its menu; none
// if it has no menu.
func adventureItems() []string {
	s := &MainScreen{descArea: widget.NewContainer()}
	s.adventureButton()
	if len(s.menuGroups) == 0 {
		return nil
	}
	var names []string
	for _, b := range s.menuGroups[0].btns {
		names = append(names, b.Text().Label)
	}

	return names
}

// The Adventure button starts one at once unless there is something to choose from.
func TestAdventureMenuHasWhatThereIs(t *testing.T) {
	dir := t.TempDir()
	// Where the files are, on each system.
	for _, name := range []string{"AppData", "XDG_CONFIG_HOME", "HOME"} {
		t.Setenv(name, dir)
	}
	want := func(names ...string) {
		t.Helper()
		if got := adventureItems(); !slices.Equal(got, names) {
			t.Errorf("the menu has %q, want %q", got, names)
		}
	}
	try := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	want()
	try(savefile.Store([]byte("{}")))
	want("Continue", "Start new")
	try(savefile.StoreHistory([]byte("[{}]")))
	want("Continue", "Start new", "History")
	try(savefile.Remove())
	want("Start new", "History")
}
