package screen

import (
	"log"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/adventure"
	"github.com/goplease-game/client/config"
	contentclient "github.com/goplease-game/client/content-client"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/savefile"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/client/screen/crawler"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/ability"
	"github.com/hajimehoshi/ebiten/v2"
)

// NewCrawlerScreen starts a dungeon crawl adventure with hero alone, holding
// their weapon; others are the heroes they may meet and take along.
// Leaving it goes back to the main menu; its battles are fought in the arena.
func NewCrawlerScreen(ctx *game.Context, hero crawler.Hero, others []crawler.Hero) game.Screen {
	s := crawler.NewScreen([]crawler.Hero{hero}, others, newSeed)

	return playCrawler(ctx, s)
}

// newSeed returns the seed of a new adventure.
func newSeed() int64 { return time.Now().UnixNano() }

// playCrawler has the adventure on s fought in the arena, saved on this device, and left
// for the main menu.
func playCrawler(ctx *game.Context, s *crawler.Screen) game.Screen {
	s.OnSave, s.OnForget, s.OnRecord = savefile.Store, forgetAdventure, recordAdventure
	s.OnExit = func() game.Screen {
		return NewMainScreen(ctx)
	}
	// Sent as from a match without an arena on the server, as a practice one is.
	match := &feedbackMatch{screenshot: s.Screenshot}
	s.OnFeedback = func(gameUI *ebitenui.UI, screenW, screenH int, onClose func()) func() {
		return openFeedback(ctx, contentclient.FeedbackFromMatch, "", match, gameUI, screenW, screenH, onClose).close
	}
	s.OnBattle = func(b crawler.Battle) game.Screen {
		return newCrawlerBattle(ctx, s, b)
	}

	return s
}

// newCrawlerBattle starts battle b of the adventure on crawl in the arena,
// against the bot, on the room the party met the pack in. Won, it goes
// back to crawl with the heroes as they came out of it; lost, it offers a
// new adventure or the main menu.
func newCrawlerBattle(ctx *game.Context, crawl *crawler.Screen, b crawler.Battle) game.Screen {
	fight := adventure.NewFight(b)
	center := b.Field.Center
	as := NewArenaScreen(ctx, playOffline(ctx, fight.Scenario), nil)
	ar := as.arena
	ar.OnContinueScreen = func() game.Screen {
		untold := make([][]crawler.Better, len(b.Heroes))
		for i, lessons := range fight.Untold() {
			for _, l := range lessons {
				untold[i] = append(untold[i], better(l.Better, l.Ability))
			}
		}

		return crawl.EndBattle(fight.Outcome(), untold)
	}
	ar.DefeatResults = func() *widget.Container {
		crawl.Lose(fight.Outcome())

		return crawl.Report()
	}
	ar.Overlay = crawl.DrawNotes
	ar.OnLesson = func(slot int, skill string, now ability.ID) { crawl.TellBetter(slot-1, better(skill, now)) }
	ar.RestartText = "New adventure"
	ar.VictoryMusic = "fanfare-2-rpg.ogg"
	ar.OnRestartScreen = crawl.NewAdventure
	ar.OnRestartBattle = func() game.Screen { return restartBattle(ctx, crawl) }
	ar.Backdrop = func(screen *ebiten.Image, x, y float64) {
		joinPacks(crawl, ar.BoardUnits(), fight.PackOf)
		crawl.MoveInBattle(heroesOnBoard(ar.BoardUnits(), len(b.Heroes), center))
		crawl.DrawBattle(screen, x, y)
	}
	inSight := func(c ds.HexCoord) bool {
		return crawl.Shown(ds.HexCoord{Q: c.Q + center.Q, R: c.R + center.R})
	}
	// A hero walks only where the party sees: what they have seen before may
	// hide a foe by now.
	ar.CellShown, ar.CellWalkable = inSight, inSight
	ar.EnableAutoBattle(func(unitID string) (arena.Advice, error) {
		a, err := fight.Advise(unitID, inSight)

		return arena.Advice{Move: onArena(a.Move), Ability: a.Ability, Target: onArena(a.Target)}, err
	}, config.Get().AutoBattle, func(on bool) {
		err := config.SetAutoBattle(on)
		if err != nil {
			log.Println("auto battle:", err)
		}
	})

	ar.ItemLook = func(id string, size int) *ebiten.Image {
		return crawler.ItemImage(dungeon.ItemByID(dungeon.ItemID(id)), size)
	}

	return as
}

// restartBattle returns the screen of the adventure on crawl as it was when the battle it is
// in began, about to begin it anew.
func restartBattle(ctx *game.Context, crawl *crawler.Screen) game.Screen {
	s, err := crawl.BeforeBattle()
	if err != nil {
		log.Println("restart battle:", err)
		return NewMainScreen(ctx)
	}

	return playCrawler(ctx, s)
}

// onArena returns cell c of the game server as the arena has it; nil for none.
func onArena(c *server.HexCoord) *ds.HexCoord {
	if c == nil {
		return nil
	}

	return &ds.HexCoord{Q: c.Q, R: c.R}
}

// joinPacks tells crawl which packs units, those on the board, are of:
// they are in the battle. packOf tells the pack of a foe by slot.
func joinPacks(crawl *crawler.Screen, units []arena.BoardUnit, packOf func(slot int) (n int, ok bool)) {
	for _, bu := range units {
		if n, ok := packOf(bu.Unit.TemplateID); ok && bu.Unit.IsOpponent {
			crawl.JoinBattle(n)
		}
	}
}

// better returns skill as a hero has got better at it: now is what they can do by it.
func better(skill string, now ability.ID) crawler.Better {
	return crawler.Better{Skill: dungeon.SkillID(skill), Level: ability.ByID(now).Level}
}

// heroesOnBoard returns how each of the n heroes stands in the battle as
// the arena shows it, by hero: their HP, 0 once fallen, and their cell on
// the level, the board's cell 0:0 being center. A hero not on the board
// has HP -1.
func heroesOnBoard(units []arena.BoardUnit, n int, center ds.HexCoord) []dungeon.HeroOutcome {
	out := make([]dungeon.HeroOutcome, n)
	for i := range out {
		out[i].HP = -1
	}
	for _, bu := range units {
		i := bu.Unit.TemplateID - 1
		if bu.Unit.IsOpponent || i < 0 || i >= n {
			continue
		}
		out[i] = dungeon.HeroOutcome{HP: bu.Unit.CurrentHP, Cell: ds.HexCoord{Q: bu.At.Q + center.Q, R: bu.At.R + center.R}}
		if bu.Unit.IsDead {
			out[i].HP = 0
		}
	}

	return out
}
