package crawler

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/client/ui"
)

// clashColor is the color of the warning that heroes have the same skill.
var clashColor = ui.RGBFromHex("ffb45e")

// names returns the names of heroes, as "July, Bas and Mist".
func (s *Screen) names(heroes []int) string {
	names := make([]string, len(heroes))
	for i, h := range heroes {
		names[i] = s.heroes[h].Name
	}
	if last := len(names) - 1; last > 0 {
		return strings.Join(names[:last], ", ") + " and " + names[last]
	}

	return strings.Join(names, "")
}

// haveToo says that heroes have a skill already.
func (s *Screen) haveToo(heroes []int) string {
	if len(heroes) == 1 {
		return s.names(heroes) + " has this skill too"
	}

	return s.names(heroes) + " have this skill too"
}

// tellClash is what a card tells of the other heroes who have the skill it is about, and what
// comes of it; nothing if there are none.
func (s *Screen) tellClash(others []int) []widget.PreferredSizeLocateableWidget {
	n := len(others)
	if n == 0 {
		return nil
	}
	turns := "turn"
	if n > 1 {
		turns = "turns"
	}
	learn := "learns it half as fast"
	if !dungeon.LearnsWith(n) {
		learn = "gets no better at it"
	}
	const size, small = 14, 13

	return []widget.PreferredSizeLocateableWidget{tipLine(), column(0,
		label(arena.EgoClash, size, clashColor),
		label(fmt.Sprintf("%s. Each waits %d %s longer for it and %s.", s.haveToo(others), n, turns, learn),
			small, tipTextColor, widget.TextOpts.MaxWidth(tipWidth)),
	)}
}

// clashOf is tellClash for thing it, worn by hero or to be.
func (s *Screen) clashOf(hero int, it *dungeon.Item) []widget.PreferredSizeLocateableWidget {
	told := make([]widget.PreferredSizeLocateableWidget, 0, len(it.Skills))
	for _, sk := range it.Skills {
		told = append(told, s.tellClash(s.run.Rivals(hero, sk))...)
	}

	return told
}

// haveSkillOf tells who has a skill of thing it already, nobody in particular being about
// to wear it.
func (s *Screen) haveSkillOf(it *dungeon.Item) []widget.PreferredSizeLocateableWidget {
	var have []int
	for _, sk := range it.Skills {
		for _, h := range s.run.Rivals(-1, sk) {
			if !slices.Contains(have, h) {
				have = append(have, h)
			}
		}
	}
	if len(have) == 0 {
		return nil
	}
	const size = 13

	return []widget.PreferredSizeLocateableWidget{tipLine(), label(s.haveToo(have), size, clashColor, widget.TextOpts.MaxWidth(tipWidth))}
}
