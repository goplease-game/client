package screen

import (
	"image/color"

	"github.com/goplease-game/client/ds"
)

// Internals the screen_test package tests.

func ArenaUnitStats(u *ds.Unit) string { return arenaUnitStats(u) }

func ArenaUnitStatuses(u *ds.Unit) string { return arenaUnitStatuses(u) }

func OnlineSnapshot(data ds.NewGamePayload) ds.GameSnapshot { return onlineSnapshot(data) }

func WithAlpha(c color.Color, a float64) color.NRGBA { return withAlpha(c, a) }
