package screen

import "github.com/goplease-game/client/ds"

// Internals the screen_test package tests.

func ArenaUnitStats(u *ds.Unit) string { return arenaUnitStats(u) }

func ArenaUnitStatuses(u *ds.Unit) string { return arenaUnitStatuses(u) }
