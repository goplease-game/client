package screen_test

import (
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/screen"
)

func TestArenaUnitStats(t *testing.T) {
	u := &ds.Unit{CurrentHP: 7, BaseHP: 20, CurrentAtk: 5, CurrentMP: 1, BaseMP: 3}
	if got, want := screen.ArenaUnitStats(u), "HP 7/20 · ATK 5 · MP 1/3"; got != want {
		t.Errorf("arenaUnitStats = %q, want %q", got, want)
	}

	u.CurrentShield = 4
	if got, want := screen.ArenaUnitStats(u), "HP 7/20 · Shield 4 · ATK 5 · MP 1/3"; got != want {
		t.Errorf("arenaUnitStats with shield = %q, want %q", got, want)
	}
}

func TestArenaUnitStatusesNone(t *testing.T) {
	if got := screen.ArenaUnitStatuses(&ds.Unit{}); got != "" {
		t.Errorf("arenaUnitStatuses = %q, want empty", got)
	}
}
