package crawler

import (
	"math"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

var catBg = ui.RGBFromHex("e0a35c")

// catLines are what the cat may have to say.
var catLines = []string{
	"Meow.",
	"Meow?",
	"Mrrrow!",
	"Prrr...",
	"Hsss! ...Meow.",
}

// catDeed is what may be done to the cat, and what the player is told comes of it.
type catDeed struct {
	deed      dungeon.CatDeed
	ask, told string
	sound     string
}

var catDeeds = []catDeed{
	{dungeon.PetCat, "Pet the cat", dungeon.CatName + " purrs, and may show up when you fight", "new_item.ogg"},
	{dungeon.FeedCat, "Feed the cat", dungeon.CatName + " will remember this", "new_item.ogg"},
	{dungeon.EatCat, "Eat the cat", "Full health, but -1 max HP. Best not to talk about it", "heal.ogg"},
}

// catch opens the window with what to do to the cat caught.
func (s *Screen) catch() {
	options := column(gearGap)
	for _, d := range catDeeds {
		options.AddChild(talkOption(nil, d.ask, func() { s.handleCat(d) }))
	}
	end := s.newParting(farewell{})
	end.say("Let the cat go", s.resume)
	s.openTalk(dungeon.CatName, dungeon.CatPortrait+".png", oneOf(catLines), end, options)
}

// handleCat does d to the cat, and tells the player what has come of it.
func (s *Screen) handleCat(d catDeed) {
	at, _, _, _ := s.run.Cat() //nolint:dogsled // only where it is
	if !s.run.HandleCat(d.deed) {
		return
	}
	if d.deed != dungeon.EatCat {
		s.fadeAway(leaver{at, dungeon.CatPortrait + ".png", catBg})
	}
	s.addLoot(ui.PortraitImage(dungeon.CatPortrait, lootIcon), d.told, func() { sfx.Play(d.sound) })
	s.resume()
}

// drawCat draws the cat on the level while the party sees it.
func (s *Screen) drawCat(screen *ebiten.Image) {
	at, next, t, ok := s.run.Cat()
	if !ok {
		return
	}
	if alpha := s.sightAlpha(at, next, t); alpha > 0 {
		cx, cy := s.toScreen(between(at, next, t))
		drawToken(screen, cx, cy, dungeon.CatPortrait, catBg, alpha)
	}
}

// overCat reports whether the point (x, y) of the screen is on the cat the party sees, which
// may be between two cells.
func (s *Screen) overCat(x, y float64) bool {
	at, next, t, ok := s.run.Cat()
	if !ok || !s.run.Visible(at) {
		return false
	}
	cx, cy := s.toScreen(between(at, next, t))

	return math.Hypot(x-cx, y-cy) <= portraitSize/2
}
