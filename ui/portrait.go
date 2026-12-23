package ui

import (
	"path"
	"slices"

	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

// Portraits returns every portrait a unit can take: the default party's
// first, in slot order, then the rest of asset.Portraits.
func Portraits() []string {
	all := asset.Portraits()

	keys := make([]string, 0, len(all))
	for _, u := range party.Default().Units {
		if asset.HasPortrait(u.Portrait) {
			keys = append(keys, u.Portrait)
		}
	}
	for _, k := range all {
		if !slices.Contains(keys, k) {
			keys = append(keys, k)
		}
	}

	return keys
}

// PortraitPath returns the asset path of a unit portrait. A key the assets
// do not have falls back to the portrait of the default party's hero in
// slot fallback, or to the first portrait.
func PortraitPath(portrait string, fallback int) string {
	if asset.HasPortrait(portrait) {
		return asset.PortraitPath(portrait)
	}

	if units := party.Default().Units; fallback >= 1 && fallback <= len(units) {
		return asset.PortraitPath(units[fallback-1].Portrait)
	}

	if keys := Portraits(); len(keys) > 0 {
		return asset.PortraitPath(keys[0])
	}

	return asset.PortraitPath(portrait)
}

// PortraitImage loads a unit portrait at the given size.
func PortraitImage(portrait string, size int) *ebiten.Image {
	return asset.Image(PortraitPath(portrait, 1), size)
}

// AbilityImage loads an ability icon at the given size.
func AbilityImage(id string, size int) *ebiten.Image {
	return asset.Image(AbilityImagePath(id), size)
}

// AbilityImagePath returns the path of an ability's icon. An ability of the
// adventure, at any level, has the icon of the one it is made from.
func AbilityImagePath(id string) string {
	if ab := ability.ByID(ability.ID(id)); ab.ID != ability.Unknown {
		id = string(ab.Picture())
	}

	return path.Join("abilities", id+".png")
}
