package crawler

import (
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

var farmBg = ui.RGBFromHex("d9c76a")

// drawFarm draws the farmer and his animals, once the party has seen them.
func (s *Screen) drawFarm(screen *ebiten.Image) {
	cells, _, _ := s.run.Farm()
	for i, c := range cells {
		s.drawSomeone(screen, c, ui.PortraitImage(dungeon.Farm[i].Portrait, portraitSize), farmBg)
	}
}

// drawFriend draws the one of the farm who goes with the party. In a battle they are the
// arena's to draw.
func (s *Screen) drawFriend(screen *ebiten.Image) {
	f, ok := s.run.Friend()
	if !ok {
		return
	}
	if alpha := s.sightAlpha(f.At, f.Next, f.T); alpha > 0 {
		cx, cy := s.toScreen(between(f.At, f.Next, f.T))
		drawToken(screen, cx, cy, f.Portrait, farmBg, alpha)
	}
}

// hearFarm opens the talk with number who of dungeon.Farm: what they have to say of what has
// happened, and whom to ask next.
func (s *Screen) hearFarm(who int) {
	_, what, ok := s.run.Farm()
	if !ok {
		return
	}
	options := column(gearGap)
	for i, f := range dungeon.Farm {
		if i != who {
			options.AddChild(talkOption(ui.PortraitImage(f.Portrait, talkIcon), "Talk to "+calledIn(&f), func() { s.hearFarm(i) }))
		}
	}
	options.AddChild(primaryOption(asset.IconCheck, "I know what happened", s.judgeFarm))
	end := s.newParting(farewell{})
	end.say("I need a moment", s.resume)
	s.farmTalk(&dungeon.Farm[who], farmTales[what].says[who], end, options)
}

// calledIn returns what f of the farm is called in a talk: by the first name.
func calledIn(f *dungeon.Foe) string {
	first, _, _ := strings.Cut(f.Name, " ")

	return first
}

// farmTalk is openTalk with f, one of the farm.
func (s *Screen) farmTalk(f *dungeon.Foe, line string, end *parting, content ...widget.PreferredSizeLocateableWidget) {
	s.openTalk(f.Name, ui.PortraitPath(f.Portrait, 1), line, end, content...)
}

// judgeFarm opens the choice of the verdict.
func (s *Screen) judgeFarm() {
	_, what, ok := s.run.Farm()
	if !ok {
		return
	}
	options := column(gearGap)
	for n, v := range farmTales[what].verdicts {
		options.AddChild(talkOption(nil, v.say, func() { s.sentenceFarm(what, n) }))
	}
	end := s.newParting(farewell{})
	end.say("Let me ask again", func() { s.hearFarm(0) })
	s.farmTalk(&dungeon.Farm[0], "Well? What happened here? We will all do as you say. Probably.", end, options)
}

// sentenceFarm has the party find verdict n in the case, and shows what is said to it. Once
// that is closed, those who fight attack, and the others are gone.
func (s *Screen) sentenceFarm(what dungeon.FarmCase, n int) {
	cells, _, _ := s.run.Farm()
	was, had := s.run.Friend()
	j, ok := s.run.JudgeFarm(n)
	if !ok {
		return
	}
	var gone []leaver
	for i, f := range dungeon.Farm {
		if !slices.Contains(j.Fight, f.ID) && f.ID != j.Joins {
			gone = append(gone, leaver{cells[i], ui.PortraitPath(f.Portrait, 1), farmBg})
		}
	}
	if had && j.Joins != "" { // there is room for one
		gone = append(gone, leaver{was.At, ui.PortraitPath(was.Portrait, 1), farmBg})
	}
	s.fadeAway(gone...)

	end := s.newParting(farewell{})
	switch {
	case len(j.Fight) > 0:
		end.say("Uh-oh", s.resume)
	case j.Joins != "":
		end.say("Welcome aboard", s.resume)
		f, _ := dungeon.FoeByID(j.Joins)
		s.addLoot(ui.PortraitImage(f.Portrait, lootIcon), calledIn(&f)+" joins the party",
			func() { sfx.Play("new_item.ogg") })
	default:
		end.say("Case closed", s.resume)
	}
	v := farmTales[what].verdicts[n]
	f, _ := dungeon.FoeByID(v.who)
	s.farmTalk(&f, v.answer, end)
}
