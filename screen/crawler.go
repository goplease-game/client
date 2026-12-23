package screen

import (
	"math/rand/v2"
	"time"

	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/scenario"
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
	s := crawler.NewScreen([]crawler.Hero{hero}, others, func() int64 { return time.Now().UnixNano() })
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

	cells := func(cells []ds.HexCoord) []server.HexCoord {
		on := make([]server.HexCoord, 0, len(cells))
		for _, c := range cells {
			on = append(on, at(c))
		}

		return on
	}
	var heroes []scenario.Fighter
	var fielded []int // which hero each of heroes is
	for i, u := range b.Heroes {
		if b.HP[i] <= 0 {
			continue
		}
		heroes = append(heroes, scenario.Fighter{
			Unit: u, HP: b.HP[i], At: at(b.Field.Heroes[i]),
			Item: battleItem(b.Items[i]), NextItem: refill(b.Supply, i), Abilities: b.Abilities[i], Learn: learnBy(b.Practice[i])})
		fielded = append(fielded, i)
	}
	field := b.Field
	foes, others, packOf := packFighters(b, at)
	around := scenario.Around{
		FoesFirst: rand.IntN(2) == 0, //nolint:gosec,mnd // a toss of a coin
		Packs:     others,
		Joins: func(n int, heroes []server.HexCoord) bool {
			on := make([]ds.HexCoord, 0, len(heroes))
			for _, c := range heroes {
				on = append(on, onLevel(c, center))
			}

			return b.Lookout.Joins(n, on)
		},
		Sees: func(from, to server.HexCoord) bool {
			return b.Lookout.Sees(onLevel(from, center), onLevel(to, center))
		},
	}

	sc, units := scenario.Dungeon(cells(field.Cells), cells(field.Walls), heroes, foes, around)
	as := NewArenaScreen(ctx, playOffline(ctx, sc), nil)
	ar := as.arena
	// outcome is how the heroes came out of the battle.
	outcome := func() []dungeon.HeroOutcome {
		out := make([]dungeon.HeroOutcome, len(b.Heroes))
		for i := range out {
			out[i] = dungeon.HeroOutcome{Cell: b.Field.Heroes[i]}
		}
		for n, u := range units.Heroes {
			i := fielded[n]
			if !u.IsDead {
				out[i].HP = u.CurrentHP
			}
			out[i].UsedItem = b.Items[i] != nil && u.Item == nil
			out[i].Refills = b.Supply.Taken(i)
			out[i].Practice = b.Practice[i]
			if u.Pos != nil {
				out[i].Cell = ds.HexCoord{Q: u.Pos.Q + center.Q, R: u.Pos.R + center.R}
			}
		}

		return out
	}
	ar.OnContinueScreen = func() game.Screen {
		untold := make([][]crawler.Better, len(b.Heroes))
		for n, u := range units.Heroes {
			for _, l := range u.Untold() {
				if l.Better != "" {
					i := fielded[n]
					untold[i] = append(untold[i], better(l.Better, l.Ability))
				}
			}
		}
		if ar.Escaped {
			return crawl.Escape(outcome(), foesLeft(b, units), untold)
		}

		return crawl.EndBattle(outcome(), untold)
	}
	ar.OnStats = func(own *server.PlayerStats, took time.Duration) {
		crawl.CountFight(dungeon.Fight{
			Dealt: own.DamageDealt, Taken: own.DamageReceived, Blocked: own.ShieldDestroyed, Healed: own.HealingReceived, Time: took,
		})
	}
	ar.DefeatResults = func() *widget.Container {
		crawl.Lose(outcome(), foesLeft(b, units))

		return crawl.Report()
	}
	ar.Overlay = crawl.DrawNotes
	ar.OnLesson = func(slot int, skill string, now ability.ID) { crawl.TellBetter(slot-1, better(skill, now)) }
	ar.RestartText = "New adventure"
	ar.VictoryMusic = "fanfare-2-rpg.ogg"
	ar.OnRestartScreen = crawl.NewAdventure
	ar.Backdrop = func(screen *ebiten.Image, x, y float64) {
		joinPacks(crawl, ar.BoardUnits(), packOf)
		crawl.MoveInBattle(heroesOnBoard(ar.BoardUnits(), len(b.Heroes), center))
		crawl.DrawBattle(screen, x, y)
	}
	inSight := func(c ds.HexCoord) bool {
		return crawl.Shown(ds.HexCoord{Q: c.Q + center.Q, R: c.R + center.R})
	}
	// A hero walks only where the party sees: what they have seen before may
	// hide a foe by now.
	ar.CellShown, ar.CellWalkable = inSight, inSight

	ar.ItemLook = func(id string, size int) *ebiten.Image {
		return crawler.ItemImage(dungeon.ItemByID(dungeon.ItemID(id)), size)
	}

	return as
}

// onLevel returns the cell of the level under cell c of a battle's board, the
// board's cell 0:0 being center.
func onLevel(c server.HexCoord, center ds.HexCoord) ds.HexCoord {
	return ds.HexCoord{Q: c.Q + center.Q, R: c.R + center.R}
}

// packFighters returns the foes of battle b as fighters: those the party
// faces, and by pack the others on the level, standing where at puts their
// cells. packOf tells the pack of each, by slot less 1.
func packFighters(b crawler.Battle, at func(ds.HexCoord) server.HexCoord) (foes []scenario.Fighter, others [][]scenario.Fighter, packOf []int) {
	others = make([][]scenario.Fighter, len(b.Packs))
	for n, pack := range b.Packs {
		enemies := b.Field.Packs[n].Enemies
		if n == b.Field.Facing {
			enemies = b.Field.Foes
		}
		fighters := make([]scenario.Fighter, 0, len(pack))
		for i, u := range pack {
			hp := u.HP
			if enemies[i].HP > 0 {
				hp = enemies[i].HP // hurt in a battle the party got away from
			}
			fighters = append(fighters, scenario.Fighter{Unit: u, HP: hp, At: at(enemies[i].Cell)})
			packOf = append(packOf, n)
		}
		if n == b.Field.Facing {
			foes = fighters
		} else {
			others[n] = fighters
		}
	}

	return foes, others, packOf
}

// foesLeft returns how the foes of battle b came out of it, by pack.
func foesLeft(b crawler.Battle, units *scenario.Fielded) [][]dungeon.FoeOutcome {
	out := make([][]dungeon.FoeOutcome, len(units.Packs))
	for n, pack := range units.Packs {
		if n == b.Field.Facing {
			pack = units.Foes
		}
		for _, u := range pack {
			o := dungeon.FoeOutcome{Cell: onLevel(u.PosVal(), b.Field.Center)}
			if !u.IsDead {
				o.HP = u.CurrentHP
			}
			out[n] = append(out[n], o)
		}
	}

	return out
}

// joinPacks tells crawl which packs units, those on the board, are of:
// they are in the battle. packOf is as packFighters returns it.
func joinPacks(crawl *crawler.Screen, units []arena.BoardUnit, packOf []int) {
	for _, bu := range units {
		if i := bu.Unit.TemplateID - 1; bu.Unit.IsOpponent && i >= 0 && i < len(packOf) {
			crawl.JoinBattle(packOf[i])
		}
	}
}

// better returns skill as a hero has got better at it: now is what they can do by it.
func better(skill string, now ability.ID) crawler.Better {
	return crawler.Better{Skill: dungeon.SkillID(skill), Level: ability.ByID(now).Level}
}

// learnBy has a unit of the battle learn by practice p.
func learnBy(p *dungeon.Practice) func(used ability.ID) []server.Lesson {
	return func(used ability.ID) []server.Lesson {
		changes := p.Use(used)
		lessons := make([]server.Lesson, 0, len(changes))
		for _, c := range changes {
			if c.Ability == ability.Unknown {
				continue // nothing the hero can do in this battle
			}
			l := server.Lesson{Ability: c.Ability}
			if c.Up { // the player is not told of a skill getting worse
				l.Better = string(c.Skill)
			}
			lessons = append(lessons, l)
		}

		return lessons
	}
}

// battleItem returns consumable it as the game server knows it; nil for
// none.
func battleItem(it *dungeon.Item) *server.Item {
	if it == nil {
		return nil
	}

	return &server.Item{ID: string(it.ID), Name: it.Name, HealPercent: it.Heal}
}

// refill has hero i of the battle carry another item like the one used up, for as
// long as supply lasts.
func refill(supply *dungeon.Supply, i int) func(used *server.Item) *server.Item {
	return func(used *server.Item) *server.Item {
		if !supply.Take(i, dungeon.ItemID(used.ID)) {
			return nil
		}

		return used
	}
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
