package crawler

import (
	"fmt"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/sfx"
	"github.com/hajimehoshi/ebiten/v2"
)

// leaveHealthy is what the party may say to the healer if nobody was hurt.
var leaveHealthy = []string{
	"Just checking in",
	"See you after the next fight",
	"Stay healthy yourself",
}

// heal opens the talk with the healer.
func (s *Screen) heal() {
	coins, options := row(gearGap), column(gearGap)
	end := s.newParting(farewells[dungeon.KeeperHealer])
	served, healthy := false, oneOf(leaveHealthy)
	var render func()
	render = func() {
		s.showCoins(coins)
		options.RemoveChildren()
		end.show(served)
		if s.run.Hurt() {
			var pay func()
			if s.run.Coins() >= dungeon.HealPrice {
				pay = func() {
					if s.run.Heal() {
						served = true
						playCoins()
						sfx.Play("heal.ogg")
						render()
					}
				}
			}
			options.AddChild(talkOption(coinsImage(gearCoins),
				fmt.Sprintf("%d - %s", dungeon.HealPrice, s.inPerson(healAll)), pay))
		} else {
			options.AddChild(talkOption(nil, s.inPerson(nobodyHurt), nil))
			if !served {
				end.say(healthy, s.resume)
			}
		}
	}
	render()
	s.talkTo(dungeon.KeeperHealer, coins, options, end.box)
}

// gamble opens the talk with the gambler: a game of dice for each stake
// chosen, the last one shown over them. While the dice tumble no other game
// is played, and the coins do not give away how it ends.
func (s *Screen) gamble() {
	coins, options := row(gearGap), column(gearGap)
	table := column(gearGap, label("Two dice each, the higher sum wins. Equal sums are thrown again.",
		talkText, gearLabelColor, widget.TextOpts.MaxWidth(talkWidth)))
	table.GetWidget().MinHeight = throwHeight
	end := s.newParting(farewell{})
	var leave string // as of the last game to end: it does not give the next away
	var render func()
	render = func() {
		if s.dice == nil {
			s.showCoins(coins)
			leave = leaveGambler(s.run.Winnings())
		}
		options.RemoveChildren()
		left := s.run.GamesLeft()
		note := fmt.Sprintf("Games left: %d", left)
		if left == 0 && s.dice == nil {
			note = "Three games is my limit. Come back never."
		}
		options.AddChild(label(note, talkText, gearLabelColor))
		for _, stake := range dungeon.Stakes {
			var play func()
			if s.dice == nil && left > 0 && s.run.Coins() >= stake {
				play = func() {
					if t, ok := s.run.Gamble(stake); ok {
						s.dice = newThrow(table, t, stake, func() {
							s.dice = nil
							if t.Won() {
								playCoins()
							} else {
								sfx.Play("select_error.ogg")
							}
							render()
						})
						render()
					}
				}
			}
			options.AddChild(talkOption(coinsImage(gearCoins), fmt.Sprintf("Bet %d", stake), play))
		}
		end.say(leave, s.resume)
		if leave == nextTime {
			end.also(neverAgain, func() {
				// He takes the party at its word.
				s.sendGamblerAway()
				s.resume()
			})
		}
	}
	render()
	s.talkTo(dungeon.KeeperGambler, coins, table, options, end.box)
}

// sendGamblerAway has the gambler fade away where he stands, for good.
func (s *Screen) sendGamblerAway() {
	for _, p := range s.run.Keepers() {
		if p.Keeper == dungeon.KeeperGambler {
			s.leaving = append(s.leaving, p)
		}
	}
	s.leavingFor = leaveTime
	s.run.SwearOffDice()
	sfx.Play("teleport_out.ogg")
}

// fadeLeaving fades those who leave for dt more seconds.
func (s *Screen) fadeLeaving(dt float64) {
	if s.leavingFor -= dt; s.leavingFor <= 0 {
		s.leaving, s.leavingFor = nil, 0
	}
}

// drawLeaving draws those who leave, fainter and fainter.
func (s *Screen) drawLeaving(screen *ebiten.Image) {
	for _, p := range s.leaving {
		cx, cy := s.cellScreen(p.Cell)
		drawPortrait(screen, cx, cy, asset.Image(keepers[p.Keeper].portrait, portraitSize), keeperBg,
			s.tokenAlpha(p.Cell)*s.leavingFor/leaveTime)
	}
}

// leaveTime is how many seconds it takes one who leaves to fade away.
const leaveTime = 1.0

// What may be said on leaving the gambler with fewer coins than before: nextTime
// just ends the talk, neverAgain sends him away for good.
const (
	nextTime   = "I'll be lucky next time"
	neverAgain = "I'll never gamble again"
)

// leaveGambler is what the party says on leaving, winnings coins richer.
func leaveGambler(winnings int) string {
	switch {
	case winnings > 0:
		return "Thanks for the extra coins"
	case winnings < 0:
		return nextTime
	default:
		return "Leave"
	}
}
