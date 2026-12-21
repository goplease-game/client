package screen

import (
	"time"

	game "github.com/goplease-game/client"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/scenario"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/client/screen/crawler"
	server "github.com/goplease-game/game-server"
	"github.com/hajimehoshi/ebiten/v2"
)

// NewCrawlerScreen starts a dungeon crawl adventure with hero alone, holding their weapon.
// Leaving it goes back to the main menu; its battles are fought in the arena.
func NewCrawlerScreen(ctx *game.Context, hero crawler.Hero) game.Screen {
	s := crawler.NewScreen([]crawler.Hero{hero}, func() int64 { return time.Now().UnixNano() })
	s.OnExit = func() game.Screen {
		return NewMainScreen(ctx)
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
	center := b.Field.Center
	at := func(c ds.HexCoord) server.HexCoord {
		return server.HexCoord{Q: c.Q - center.Q, R: c.R - center.R}
	}

	board := make([]server.HexCoord, 0, len(b.Field.Cells))
	for _, c := range b.Field.Cells {
		board = append(board, at(c))
	}
	var heroes []scenario.Fighter
	var fielded []int // which hero each of heroes is
	for i, u := range b.Heroes {
		if b.HP[i] <= 0 {
			continue
		}
		heroes = append(heroes, scenario.Fighter{Unit: u, HP: b.HP[i], At: at(b.Field.Heroes[i])})
		fielded = append(fielded, i)
	}
	foes := make([]scenario.Fighter, 0, len(b.Foes))
	for i, u := range b.Foes {
		foes = append(foes, scenario.Fighter{Unit: u, HP: u.HP, At: at(b.Field.Foes[i].Cell)})
	}

	sc, units := scenario.Dungeon(board, heroes, foes)
	as := NewArenaScreen(ctx, playOffline(ctx, sc), nil)
	ar := as.arena
	ar.OnContinueScreen = func() game.Screen {
		out := make([]dungeon.HeroOutcome, len(b.Heroes))
		for i := range out {
			out[i] = dungeon.HeroOutcome{Cell: b.Field.Heroes[i]}
		}
		for n, u := range units {
			i := fielded[n]
			if !u.IsDead {
				out[i].HP = u.CurrentHP
			}
			if u.Pos != nil {
				out[i].Cell = ds.HexCoord{Q: u.Pos.Q + center.Q, R: u.Pos.R + center.R}
			}
		}

		return crawl.EndBattle(out)
	}
	ar.RestartText = "New adventure"
	ar.VictoryMusic = "fanfare-2-rpg.ogg"
	ar.OnRestartScreen = crawl.NewAdventure
	ar.Backdrop = func(screen *ebiten.Image, x, y float64) {
		crawl.MoveInBattle(heroesOnBoard(ar.BoardUnits(), len(b.Heroes), center))
		crawl.DrawBattle(screen, x, y)
	}
	ar.CellShown = func(c ds.HexCoord) bool {
		return crawl.Shown(ds.HexCoord{Q: c.Q + center.Q, R: c.R + center.R})
	}
	ar.CellWalkable = func(c ds.HexCoord) bool {
		return crawl.Explored(ds.HexCoord{Q: c.Q + center.Q, R: c.R + center.R})
	}

	return as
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
