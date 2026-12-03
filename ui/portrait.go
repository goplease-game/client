package ui

import (
	"fmt"
	"path"
	"slices"

	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

// PortraitPath returns the asset path of a unit portrait. Portraits are
// stored by number, in the order of party.Portraits; fallback is the number
// to use for a key that is not known (0 for none).
func PortraitPath(portrait string, fallback int) string {
	n := fallback
	if i := slices.Index(party.Portraits, portrait); i >= 0 {
		n = i + 1
	}

	return path.Join("units", fmt.Sprintf("unit_%d_pic.png", n))
}

// PortraitImage loads a unit portrait at the given size.
func PortraitImage(portrait string, size int) *ebiten.Image {
	return asset.Image(PortraitPath(portrait, 1), size)
}

// AbilityImage loads an ability icon at the given size.
func AbilityImage(id string, size int) *ebiten.Image {
	return asset.Image(path.Join("abilities", id+".png"), size)
}
