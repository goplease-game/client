// Package adventure plays the battles of a dungeon crawl by the rules of the arena, and
// whole adventures over from their journals. It draws nothing.
package adventure

import (
	"cmp"
	"encoding/json"
	"slices"
	"sync"
	"time"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/scenario"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/api"
	"github.com/goplease-game/game-server/bot"
	sds "github.com/goplease-game/game-server/ds"
	"github.com/goplease-game/game-server/party"
)

// Battle is the fight the party is in, for the arena to play.
type Battle struct {
	Field dungeon.Battlefield
	// Heroes are the heroes as units of the arena, by hero: as tough as
	// they are, fighting with what they wear. HP is how many each has left;
	// a fallen hero, 0, does not fight.
	Heroes []party.Unit
	HP     []int
	// Abilities are what each hero can do, in the order the player has put it in, by hero.
	Abilities [][]ability.ID
	// ExtraCooldown is how many turns longer each hero waits for an ability, by hero.
	ExtraCooldown []map[ability.ID]int
	// Practice is where each hero learns from what they do in it, by hero.
	Practice []*dungeon.Practice
	// Items are the consumables the heroes wear, by hero; nil if none.
	Items []*dungeon.Item
	// Supply is where the heroes get another when they have used theirs up.
	Supply *dungeon.Supply
	// Packs are all the foes on the level as units of the arena, by pack and foe
	// of Field.Packs, each in a slot of its own.
	Packs [][]party.Unit
	// Allies are those of Field.Allies.
	Allies []party.Unit
	// Lookout tells who sees whom as the battle goes on.
	Lookout *dungeon.Lookout
	// Depth is the level it is on.
	Depth int
}

// NewBattle returns the battle the party of run is in; ok is false while it is in
// none. heroes are who they are, by hero.
func NewBattle(run *dungeon.Run, heroes []party.Unit) (b Battle, ok bool) {
	b.Field, ok = run.Battlefield()
	if !ok {
		return Battle{}, false
	}
	for i := range run.Heroes() {
		b.Heroes = append(b.Heroes, heroUnit(run, i, heroes[i]))
		b.Abilities = append(b.Abilities, run.Abilities(i))
		b.ExtraCooldown = append(b.ExtraCooldown, run.ExtraCooldown(i))
		b.Practice = append(b.Practice, run.Practice(i))
		b.HP = append(b.HP, run.Stats(i).HP)
		b.Items = append(b.Items, dungeon.ItemByID(run.Gear(i).In(dungeon.SlotConsumable)))
	}
	slot := 0
	b.Packs = make([][]party.Unit, len(b.Field.Packs))
	for n, p := range b.Field.Packs {
		for _, e := range p.Enemies {
			slot++
			b.Packs[n] = append(b.Packs[n], e.Unit(slot, run.Depth()))
		}
	}
	for i, a := range b.Field.Allies {
		b.Allies = append(b.Allies, a.Unit(len(b.Heroes)+1+i, run.Depth()))
	}
	b.Lookout = run.Lookout()
	b.Depth = run.Depth()
	b.Supply = run.Supply()

	return b, true
}

// heroUnit returns hero i, u, as a unit of the arena, fighting with what they wear.
func heroUnit(run *dungeon.Run, i int, u party.Unit) party.Unit {
	st := run.Stats(i)
	u.Slot = i + 1
	u.HP, u.ATK, u.MP = st.MaxHP, st.ATK, st.MP
	u.AttackType, u.AttackStyle, _ = run.Gear(i).Fighting()
	u.Abilities = nil

	return u
}

// Fight is a Battle set up to be fought, and what comes of it.
type Fight struct {
	Battle   Battle
	Scenario *scenario.Scenario

	units   *scenario.Fielded
	fielded []int // which hero each of units.Heroes is
	packOf  []int // the pack of each foe, by slot less 1

	over    chan struct{} // closed once outcome is set
	outcome dungeon.Outcome

	mu       sync.Mutex // guards what is below
	session  *server.Session
	foesActs int
	moves    []dungeon.Move
	trail    [][]ds.HexCoord
	last     time.Time // when the player last did something
}

// NewFight sets battle b up. The session it is fought in is to be given to Watch before it
// starts, which Scenario.OnSession does.
func NewFight(b Battle) *Fight {
	f := &Fight{Battle: b, over: make(chan struct{})}
	var heroes []scenario.Fighter
	for i, u := range b.Heroes {
		if b.HP[i] <= 0 {
			continue
		}
		heroes = append(heroes, scenario.Fighter{
			Unit: u, HP: b.HP[i], At: f.onBoard(b.Field.Heroes[i]),
			Item: battleItem(b.Items[i]), NextItem: refill(b.Supply, i), Abilities: b.Abilities[i],
			ExtraCooldown: b.ExtraCooldown[i], Learn: learnBy(b.Practice[i])})
		f.fielded = append(f.fielded, i)
	}
	foes, others := f.packFighters()
	around := scenario.Around{
		FoesFirst: b.Field.FoesFirst,
		Packs:     others,
		Joins: func(n int, heroes []server.HexCoord) bool {
			on := make([]ds.HexCoord, 0, len(heroes))
			for _, c := range heroes {
				on = append(on, f.onLevel(c))
			}

			return b.Lookout.Joins(n, on)
		},
		Sees: func(from, to server.HexCoord) bool {
			return b.Lookout.Sees(f.onLevel(from), f.onLevel(to))
		},
	}
	for i, u := range b.Allies {
		a := &b.Field.Allies[i]
		around.Pets = append(around.Pets, scenario.Fighter{Unit: u, HP: u.HP, At: f.onBoard(a.Cell), Abilities: a.Abilities()})
	}
	f.Scenario, f.units = scenario.Dungeon(f.cells(b.Field.Cells), f.cells(b.Field.Walls), heroes, foes, around)
	f.Scenario.BotSeed = b.Field.Seed
	f.Scenario.OnSession = f.Watch

	return f
}

// PackOf returns the pack a foe of slot is of; ok is false if there is no such foe.
func (f *Fight) PackOf(slot int) (n int, ok bool) {
	if slot < 1 || slot > len(f.packOf) {
		return 0, false
	}

	return f.packOf[slot-1], true
}

// Watch has f follow the battle as it is fought in session.
func (f *Fight) Watch(session *server.Session) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.session = session
	f.last = time.Now()
	f.look()
	session.OnAction = f.note
	session.OnGameOver = f.end
}

// Advise returns what a bot would do now for the player with unitID, whose turn it is. The
// unit goes to no free cell of the board that walkable, if not nil, keeps it off.
func (f *Fight) Advise(unitID string, walkable func(ds.HexCoord) bool) (bot.Advice, error) {
	id, err := sds.ParseID(unitID)
	if err != nil {
		return bot.Advice{}, err
	}
	f.mu.Lock()
	session := f.session
	f.mu.Unlock()
	snapshot, err := session.Snapshot(f.Scenario.P1.ID)
	if err != nil {
		return bot.Advice{}, err
	}
	var may func(server.HexCoord) bool
	if walkable != nil {
		may = func(c server.HexCoord) bool { return walkable(ds.HexCoord{Q: c.Q, R: c.R}) }
	}

	return bot.Advise(snapshot, id, may)
}

// Outcome returns how the battle ended. It waits for the end: call it once the player
// has been told of it.
func (f *Fight) Outcome() *dungeon.Outcome {
	<-f.over

	return &f.outcome
}

// Untold returns what each hero has got better at and the player was not told of in the
// battle, by hero.
func (f *Fight) Untold() [][]server.Lesson {
	untold := make([][]server.Lesson, len(f.Battle.Heroes))
	for n, u := range f.units.Heroes {
		for _, l := range u.Untold() {
			if l.Better != "" {
				i := f.fielded[n]
				untold[i] = append(untold[i], l)
			}
		}
	}

	return untold
}

// onBoard returns the cell of the battle's board that is cell c of the level: its cell
// 0:0 is Field.Center.
func (f *Fight) onBoard(c ds.HexCoord) server.HexCoord {
	center := f.Battle.Field.Center

	return server.HexCoord{Q: c.Q - center.Q, R: c.R - center.R}
}

// onLevel returns the cell of the level under cell c of the board.
func (f *Fight) onLevel(c server.HexCoord) ds.HexCoord {
	center := f.Battle.Field.Center

	return ds.HexCoord{Q: c.Q + center.Q, R: c.R + center.R}
}

func (f *Fight) cells(cells []ds.HexCoord) []server.HexCoord {
	on := make([]server.HexCoord, 0, len(cells))
	for _, c := range cells {
		on = append(on, f.onBoard(c))
	}

	return on
}

// packFighters returns the foes as fighters: those the party faces, and by pack the
// others on the level.
func (f *Fight) packFighters() (foes []scenario.Fighter, others [][]scenario.Fighter) {
	b := &f.Battle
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
			fighters = append(fighters, scenario.Fighter{
				Unit: u, HP: hp, At: f.onBoard(enemies[i].Cell), Abilities: enemies[i].Abilities(b.Depth)})
			f.packOf = append(f.packOf, n)
		}
		if n == b.Field.Facing {
			foes = fighters
		} else {
			others[n] = fighters
		}
	}

	return foes, others
}

// note writes down an action about to be handled.
func (f *Fight) note(playerID sds.ID, action api.Action, data json.RawMessage) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.look() // what the one before has come to
	if playerID != f.Scenario.P1.ID {
		f.foesActs++
		return
	}
	if action == api.ReadyToPlay {
		return
	}
	now := time.Now()
	m := f.move(action, data)
	m.After, m.Wait = f.foesActs, int(now.Sub(f.last).Milliseconds())
	f.last = now
	f.moves = append(f.moves, m)
}

// move writes an action of the player down by hero: the units get new IDs each time.
func (f *Fight) move(action api.Action, data json.RawMessage) dungeon.Move {
	// The fields of all that a player may send in a battle.
	var req struct {
		UnitID    sds.ID           `json:"unit_id"`
		Coord     *server.HexCoord `json:"coord"`
		Target    *server.HexCoord `json:"target"`
		AbilityID ability.ID       `json:"ability_id"`
	}
	_ = json.Unmarshal(data, &req) // one that makes no sense is refused by the server
	m := dungeon.Move{Do: string(action), Ability: string(req.AbilityID)}
	n := slices.IndexFunc(f.units.Heroes, func(u *server.Unit) bool { return u.ID == req.UnitID })
	m.Hero = -1
	if n >= 0 {
		m.Hero = f.fielded[n]
	} else if p := slices.IndexFunc(f.units.Pets, func(u *server.Unit) bool { return u.ID == req.UnitID }); p >= 0 {
		m.Hero = len(f.Battle.Heroes) + p
	}
	if at := cmp.Or(req.Coord, req.Target); at != nil {
		m.At = []int{at.Q, at.R}
	}

	return m
}

// look adds where the heroes stand now to the trail, if any has moved.
func (f *Fight) look() {
	var cells []ds.HexCoord
	for _, u := range f.units.Heroes {
		if u.Alive() && u.Pos != nil {
			cells = append(cells, f.onLevel(*u.Pos))
		}
	}
	if n := len(f.trail); n == 0 || !slices.Equal(cells, f.trail[n-1]) {
		f.trail = append(f.trail, cells)
	}
}

// end takes down how the battle has ended, at that very moment: what may still be
// played out after it changes nothing.
func (f *Fight) end(res server.Result) {
	f.mu.Lock()
	defer f.mu.Unlock()
	select {
	case <-f.over:
		return
	default:
	}
	f.look()
	o := dungeon.Outcome{End: dungeon.Lost, Heroes: f.heroes(), Foes: f.foes(), Trail: f.trail, Moves: f.moves}
	switch {
	case res.Reason == server.EndReasonEscape:
		o.End = dungeon.Escaped
	case res.WinnerIndex == 0:
		o.End = dungeon.Won
	}
	for n := range f.units.Joined {
		if f.units.Joined[n] {
			o.Joined = append(o.Joined, n)
		}
	}
	stats := f.session.Arena.Stats
	if own := stats.Players[f.Scenario.P1.ID]; own != nil {
		o.Fight = dungeon.Fight{Dealt: own.DamageDealt, Taken: own.DamageReceived, Blocked: own.ShieldDestroyed, Healed: own.HealingReceived}
	}
	o.Fight.Time = stats.Duration()
	f.outcome = o
	close(f.over)
}

// heroes returns how the heroes stand, by hero.
func (f *Fight) heroes() []dungeon.HeroOutcome {
	b := &f.Battle
	out := make([]dungeon.HeroOutcome, len(b.Heroes))
	for i := range out {
		out[i] = dungeon.HeroOutcome{Cell: b.Field.Heroes[i]}
	}
	for n, u := range f.units.Heroes {
		i := f.fielded[n]
		if !u.IsDead {
			out[i].HP = u.CurrentHP
		}
		out[i].UsedItem = b.Items[i] != nil && u.Item == nil
		out[i].Refills = b.Supply.Taken(i)
		out[i].Practice = b.Practice[i]
		if u.Pos != nil {
			out[i].Cell = f.onLevel(*u.Pos)
		}
	}

	return out
}

// foes returns how the foes stand, by pack.
func (f *Fight) foes() [][]dungeon.FoeOutcome {
	out := make([][]dungeon.FoeOutcome, len(f.units.Packs))
	for n, pack := range f.units.Packs {
		if n == f.Battle.Field.Facing {
			pack = f.units.Foes
		}
		for _, u := range pack {
			o := dungeon.FoeOutcome{Cell: f.onLevel(u.PosVal())}
			if !u.IsDead {
				o.HP = u.CurrentHP
			}
			out[n] = append(out[n], o)
		}
	}

	return out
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
