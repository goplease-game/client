package crawler

import (
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/sfx"
)

// stairsOf returns the stairs down the party can get to on level l: those in
// the open, and those of the vaults opened and of the secret room found.
func stairsOf(l *dungeon.Level) []ds.HexCoord {
	stairs := []ds.HexCoord{l.Exit}
	for _, v := range l.Vaults {
		if v.Open {
			stairs = append(stairs, v.Stairs)
		}
	}
	if c, ok := l.Hideout.Stairs(); ok {
		stairs = append(stairs, c)
	}

	return stairs
}

// overDoor reports whether the cursor is over a locked door the party has
// found.
func (s *Screen) overDoor() bool {
	return s.hoverOK && s.run.Seen(s.hover) && s.run.Level.LockedDoor(s.hover)
}

// unlocked shows the room behind the door just opened: there is more floor.
func (s *Screen) unlocked() {
	s.listCells()
	s.reveal.forgetSight()
	s.hoverPath = nil
	sfx.Play("unit_placed.ogg")
}

// locked tells the player the door does not open without a key.
func (s *Screen) locked() {
	s.hoverPath = nil
	s.addLoot(ItemImage(dungeon.ItemByID(dungeon.ItemKey), lootIcon), "Locked. A key is needed",
		func() { sfx.Play("select_error.ogg") })
}
