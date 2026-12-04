package ui_test

import (
	"slices"
	"testing"

	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/party"
)

// The server only takes portrait keys it finds well formed, so a file with
// another name could be picked but never saved.
func TestPortraitFilesHaveValidKeys(t *testing.T) {
	keys := asset.Portraits()
	if len(keys) == 0 {
		t.Fatal("no portraits in the assets")
	}

	for _, k := range keys {
		if !party.ValidPortrait(k) {
			t.Errorf("units/%s.png: the server rejects the key %q; rename the file", k, k)
		}
	}
}

func TestDefaultPartyPortraitsComeFirst(t *testing.T) {
	keys := ui.Portraits()
	for i, u := range party.Default().Units {
		if !asset.HasPortrait(u.Portrait) {
			t.Errorf("%s: no portrait units/%s.png", u.Name, u.Portrait)
			continue
		}
		if i >= len(keys) || keys[i] != u.Portrait {
			t.Errorf("portrait %d = %q, want %s's %q", i, keys[i], u.Name, u.Portrait)
		}
	}

	if !slices.Equal(slices.Sorted(slices.Values(keys)), asset.Portraits()) {
		t.Errorf("ui.Portraits has %d keys, the assets %d", len(keys), len(asset.Portraits()))
	}
}
