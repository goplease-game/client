package crawler

import (
	"bytes"
	"cmp"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/goplease-game/client/adventure"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/api"
	"github.com/goplease-game/game-server/bot"
	"github.com/goplease-game/game-server/party"
)

// gambler plays an adventure by chance: they go about, fight, trade and change clothes.
type gambler struct {
	t   *testing.T
	s   *Screen
	rng *rand.Rand

	battles, loads, joins, swaps int
	cats, catTurns               int // how many were caught, and the turns the cat took in battles
	farms, farmFights            int // how many cases of the farm were judged, and led to a battle
	ends                         map[dungeon.Ending]int
}

// drawing is held while the screen makes widgets and pictures: the adventures are played
// side by side, and ebitenui is not made for it.
var drawing sync.Mutex

func (g *gambler) draw(what func()) {
	drawing.Lock()
	defer drawing.Unlock()
	what()
}

// play goes on until the adventure is over, or for most ticks.
func (g *gambler) play(most int) {
	g.t.Helper()
	for range most {
		run := g.s.run
		if run.Won() || run.Lost() {
			return
		}
		if g.rng.IntN(2500) == 0 && len(g.s.tools()) == 0 { // their pictures need the game running
			g.load()
			continue
		}
		if g.rng.IntN(20) == 0 {
			g.trifle()
		}
		if !run.Walking() || g.rng.IntN(200) == 0 {
			g.walk()
		}
		switch run.Tick() {
		case dungeon.EventEncounter:
			g.battle()
		case dungeon.EventMet:
			if g.s.run.Heroes() < dungeon.PartySize {
				g.draw(g.s.takeAlong)
				g.joins++
			} else {
				i := 1 + g.rng.IntN(dungeon.PartySize-1)
				g.draw(func() { g.s.swap(i) })
				g.swaps++
			}
		case dungeon.EventFarm:
			_, what, _ := run.Farm()
			n := g.rng.IntN(len(what.Judgements()))
			sure := func(dungeon.Judgement) bool { return false }
			switch run.Seed % 4 { //nolint:mnd // some have a friend for sure, and some a battle
			case 3: //nolint:mnd
				sure = func(j dungeon.Judgement) bool { return j.Joins != "" }
			case 1:
				sure = func(j dungeon.Judgement) bool { return len(j.Fight) > 0 }
			}
			if i := slices.IndexFunc(what.Judgements(), sure); i >= 0 {
				n = i
			}
			if j, ok := run.JudgeFarm(n); ok {
				g.farms++
				if len(j.Fight) > 0 {
					g.farmFights++
				}
			}
		case dungeon.EventCat:
			deed := dungeon.CatDeed(g.rng.IntN(3))
			if g.cats == 0 {
				deed = dungeon.PetCat
			}
			if run.HandleCat(deed) {
				g.cats++
			}
		case dungeon.EventMerchant, dungeon.EventSmith, dungeon.EventTeacher, dungeon.EventHealer, dungeon.EventGambler, dungeon.EventWhisper:
			for range 30 {
				g.trade()
			}
			run.DismissKeepers()
		default:
		}
	}
}

// load has the adventure go on from a save made now.
func (g *gambler) load() {
	g.t.Helper()
	g.s.run.TakeFound() // what the player is told on screen
	data, err := g.s.saveData()
	if err != nil {
		g.t.Fatal(err)
	}
	g.draw(func() { g.s, err = LoadScreen(data, fixedSeed) })
	if err != nil {
		g.t.Fatal(err)
	}
	g.loads++
}

func (g *gambler) walk() {
	run := g.s.run
	var seen, edge, talk []ds.HexCoord
	cells := levelCells(run.Level)
	slices.SortFunc(cells, func(a, b ds.HexCoord) int { return cmp.Or(a.R-b.R, a.Q-b.Q) }) // the same each time
	for _, c := range cells {
		if run.CanWalkTo(c) {
			seen = append(seen, c)
			nb := c.Neighbors()
			if slices.ContainsFunc(nb[:], func(n ds.HexCoord) bool { return !run.Seen(n) }) {
				edge = append(edge, c)
			}
		}
		if run.Seen(c) && run.SomeoneAt(c) || run.Level.LockedDoor(c) || run.HiddenWay(c) {
			talk = append(talk, c)
		}
	}
	if c, _, _, ok := run.Cat(); ok && run.Visible(c) && g.rng.IntN(10) > 0 {
		run.WalkTo(c)
		return
	}
	if cells, _, ok := run.Farm(); ok && run.Seen(cells[0]) && g.rng.IntN(3) == 0 {
		run.WalkTo(cells[g.rng.IntN(len(cells))])
		return
	}
	switch n := g.rng.IntN(10); {
	case len(seen) == 0:
	case n == 0:
		run.Stop()
	case n == 1:
		run.JumpToStairs()
	case n < 4 && len(talk) > 0:
		run.WalkTo(talk[g.rng.IntN(len(talk))])
	case n < 7 && run.Seen(run.Level.Exit):
		run.WalkTo(run.Level.Exit)
	case n < 9 && len(edge) > 0:
		run.WalkTo(edge[g.rng.IntN(len(edge))])
	default:
		if c := seen[g.rng.IntN(len(seen))]; !run.OpenChest(c) {
			run.WalkTo(c)
		}
	}
}

// trifle does something with the things and the heroes; often there is nothing to do.
func (g *gambler) trifle() {
	run, hero := g.s.run, g.rng.IntN(dungeon.PartySize)
	n := g.rng.IntN(len(run.Bag()) + 1)
	if hero >= run.Heroes() || n >= len(run.Bag()) {
		return
	}
	switch g.rng.IntN(6) {
	case 0:
		run.WearAny(hero, n)
	case 1:
		run.TakeOff(hero, dungeon.Slots[g.rng.IntN(len(dungeon.Slots))])
	case 2:
		run.Use(n)
	case 3:
		if run.MoveHero(hero, 0) {
			h := g.s.heroes[hero]
			g.s.heroes = slices.Insert(slices.Delete(g.s.heroes, hero, hero+1), 0, h)
		}
	case 4:
		run.MoveAbility(hero, g.rng.IntN(3), g.rng.IntN(3))
	default:
		run.WalkToStairs()
	}
}

func (g *gambler) trade() {
	run := g.s.run
	hero, n := g.rng.IntN(run.Heroes()), g.rng.IntN(5)
	switch g.rng.IntN(9) {
	case 0:
		run.Heal()
	case 1:
		run.Gamble(run.Stakes()[g.rng.IntN(len(run.Stakes()))])
	case 2:
		if n < len(run.Goods()) {
			run.BuyWare(n)
		}
	case 3:
		if n < len(run.Bag()) {
			run.SellThing(n)
		}
	case 4:
		run.ImproveWorn(hero, dungeon.Slots[g.rng.IntN(len(dungeon.Slots))])
	case 5:
		if n < len(run.Bag()) {
			run.ImproveInBag(n)
		}
	case 6:
		run.Teach(hero, dungeon.Stat(g.rng.IntN(3)))
	case 7:
		run.Buy(dungeon.Secret(g.rng.IntN(4)))
	default:
	}
}

// battle fights the battle the party is in against the bot as the game has it, on
// goroutines of its own.
func (g *gambler) battle() {
	g.t.Helper()
	b, ok := g.s.battle()
	if !ok {
		g.t.Fatal("no battle")
	}
	f := adventure.NewFight(b)
	sc := f.Scenario
	session := server.NewSessionFromSnapshot(sc.Arena())
	session.IdleAfter = 0
	sc.OnSession(session)
	foes := bot.NewWithSession(sc.P2.ID, session)
	foes.Seed(sc.BotSeed)
	foes.Delay = 0
	go foes.Run()
	var refused atomic.Int32
	turns := make(chan server.PlayUnitPayload, 1024)
	go func() {
		defer close(turns)
		for m := range session.P1Events {
			switch m.Action {
			case api.NewGameAction:
				go session.Handle(sc.P1.ID, api.ReadyToPlay, nil)
			case api.PlayUnitAction:
				turns <- m.Data.(server.PlayUnitPayload)
			case api.ErrorAction:
				refused.Add(1)
			case api.YouWinAction, api.YouLoseAction, api.OppSurrenderedAction, api.EscapedAction:
				return
			default:
			}
		}
	}()
	session.Start()

	act := func(a api.Action, data any) {
		raw, err := json.Marshal(data)
		if err != nil {
			g.t.Error(err)
		}
		session.Handle(sc.P1.ID, a, raw)
	}
	cowards := g.rng.IntN(3) == 0
	auto := !cowards && g.battles%4 == 3 // a bot plays for the player
	rounds := 0
	for turn := range turns {
		if rounds++; rounds > 400 {
			act(api.SurrenderAction, nil)
			continue
		}
		// The heroes hit out at whatever is near: most of it is refused.
		u := g.unit(sc.Queue, turn)
		if cowards && !u.Pet {
			act(api.UnitMovedAction, server.UnitMovedPayload{UnitID: u.ID, Coord: awayFrom(sc.Queue, sc.Board, u)})
			act(api.EndTurnAction, server.EndTurnPayload{UnitID: u.ID})
			continue
		}
		if u.Pet {
			g.catTurns++
		}
		if auto || u.Pet {
			a, err := f.Advise(u.ID.String(), nil)
			if err != nil {
				g.t.Error(err)
			}
			if a.Move != nil {
				act(api.UnitMovedAction, server.UnitMovedPayload{UnitID: u.ID, Coord: *a.Move})
			}
			if a.Ability != "" {
				act(api.UseAbilityAction, server.UseAbilityPayload{UnitID: u.ID, AbilityID: a.Ability, Target: a.Target})
			}
			act(api.EndTurnAction, server.EndTurnPayload{UnitID: u.ID})
			continue
		}
		for range 12 {
			at := server.HexCoord{Q: u.PosVal().Q + g.rng.IntN(7) - 3, R: u.PosVal().R + g.rng.IntN(7) - 3}
			if g.rng.IntN(3) == 0 {
				act(api.UnitMovedAction, server.UnitMovedPayload{UnitID: u.ID, Coord: at})
			}
			for _, e := range sc.Queue {
				if e.IsOpponent && !e.IsDead && e.Pos != nil && g.rng.IntN(2) == 0 {
					at = e.PosVal()
				}
			}
			ab := u.Abilities[g.rng.IntN(len(u.Abilities))]
			act(api.UseAbilityAction, server.UseAbilityPayload{UnitID: u.ID, AbilityID: ab, Target: &at})
			if g.rng.IntN(30) == 0 {
				act(api.UseItemAction, nil)
			}
		}
		act(api.EndTurnAction, server.EndTurnPayload{UnitID: u.ID})
	}
	o := f.Outcome()
	session.Close()
	if auto {
		g.t.Logf("auto battle: %s in %d turns, %d refused", o.End, rounds, refused.Load())
	}
	g.battles++
	g.ends[o.End]++
	if o.End == dungeon.Lost {
		g.draw(func() { g.s.Lose(o) })
		return
	}
	g.draw(func() { g.s.EndBattle(o, nil) })
}

// awayFrom returns the cell u may walk to that is the furthest from its foes.
func awayFrom(queue []*server.Unit, board *server.Board, u *server.Unit) server.HexCoord {
	to, most := u.PosVal(), -1
	for _, c := range server.ReachableCells(u.PosVal(), u.CurrentMP, *board) {
		near := 1000
		for _, e := range queue {
			if e.IsOpponent && !e.IsDead {
				near = min(near, c.Distance(e.PosVal()))
			}
		}
		if near > most {
			to, most = c, near
		}
	}

	return to
}

// unit returns the unit whose turn it is. Heroes are in the queue from the start.
func (g *gambler) unit(queue []*server.Unit, turn server.PlayUnitPayload) *server.Unit {
	g.t.Helper()
	i := slices.IndexFunc(queue, func(u *server.Unit) bool { return u.ID == turn.UnitID })
	if i < 0 {
		g.t.Fatal("the turn is nobody's")
	}

	return queue[i]
}

// state is all of run as it is saved.
func state(t *testing.T, run *dungeon.Run) []byte {
	t.Helper()
	run.TakeFound()
	data, err := json.Marshal(run) //nolint:errchkjson // it writes itself out
	if err != nil {
		t.Fatal(err)
	}

	return data
}

// An adventure played over by its journal comes to the very same state: whatever a player
// can do that is not written down, or that chance decides, makes this fail.
func TestAdventureIsPlayedOverFromItsJournal(t *testing.T) {
	// From the first on, all that is asked for below happens in one of them or another.
	const adventures, first = 8, 8
	played := make([]*gambler, adventures)
	t.Run("all", func(t *testing.T) {
		for n := range adventures {
			t.Run(strconv.Itoa(n), func(t *testing.T) {
				t.Parallel()
				played[n] = playOver(t, int64(first+n))
			})
		}
	})
	all := gambler{ends: map[dungeon.Ending]int{}}
	for _, g := range played {
		if g == nil {
			return // it has failed
		}
		all.loads += g.loads
		all.joins += g.joins
		all.swaps += g.swaps
		for end, n := range g.ends {
			all.ends[end] += n
		}
	}
	t.Logf("battles %v, %d loads, %d joins, %d swaps", all.ends, all.loads, all.joins, all.swaps)
	if all.ends[dungeon.Won] == 0 || all.ends[dungeon.Lost] == 0 || all.ends[dungeon.Escaped] == 0 || all.loads == 0 || all.joins == 0 || all.swaps == 0 {
		t.Error("something did not happen in any of them, and is not checked")
	}
}

// So is one with the farmer's case judged, whatever comes of it.
func TestAdventureWithTheFarmIsPlayedOver(t *testing.T) {
	var farms, fights, turns atomic.Int32
	t.Run("all", func(t *testing.T) {
		for _, seed := range []int64{39, 47, 79, 85, 109, 205} { // the farm is on their second levels
			t.Run(strconv.Itoa(int(seed)), func(t *testing.T) {
				t.Parallel()
				g := playOver(t, seed)
				farms.Add(int32(g.farms))       //nolint:gosec // a few
				fights.Add(int32(g.farmFights)) //nolint:gosec // a few
				turns.Add(int32(g.catTurns))    //nolint:gosec // a few
			})
		}
	})
	t.Logf("%d cases judged, %d battles over it, and friends took %d turns", farms.Load(), fights.Load(), turns.Load())
	if farms.Load() == 0 || fights.Load() == 0 || turns.Load() == 0 {
		t.Error("it is not checked")
	}
}

// So is one with the cat petted, and in the battles on the party's side.
func TestAdventureWithTheCatIsPlayedOver(t *testing.T) {
	var cats, turns atomic.Int32
	t.Run("all", func(t *testing.T) {
		for seed, n := int64(1), 0; n < 4; seed += 2 {
			if _, _, _, ok := dungeon.NewRun(seed+100, 1).Cat(); !ok {
				continue
			}
			n++
			t.Run(strconv.Itoa(int(seed)), func(t *testing.T) {
				t.Parallel()
				g := playOver(t, seed)
				cats.Add(int32(g.cats))      //nolint:gosec // a few
				turns.Add(int32(g.catTurns)) //nolint:gosec // a few
			})
		}
	})
	t.Logf("the cat was caught %d times and took %d turns", cats.Load(), turns.Load())
	if cats.Load() == 0 || turns.Load() == 0 {
		t.Error("it is not checked")
	}
}

// playOver plays an adventure by chance, then over from its journal, and compares.
func playOver(t *testing.T, seed int64) *gambler {
	t.Helper()
	others := make([]Hero, 0, 6)
	for i, name := range []string{"Grit", "Silver", "Mist", "July", "Fletch", "Nix"} {
		others = append(others, sturdy(name, dungeon.BaseWeapons[i%len(dungeon.BaseWeapons)], 20+int(seed)*60))
	}
	hero := []Hero{sturdy("Bas", dungeon.ItemGladius, 8+int(seed)*100)} // the first is not to last long
	if seed%2 == 1 {                                                    // soon too many of them
		hero = append(hero, sturdy("Will", dungeon.ItemGladius, 300), sturdy("Hill", dungeon.ItemStiletto, 300), sturdy("Am", dungeon.ItemGladius, 300))
	}
	g := &gambler{t: t, rng: rand.New(rand.NewPCG(uint64(seed), 2)), ends: map[dungeon.Ending]int{}} //nolint:gosec // a test
	g.draw(func() { g.s = NewScreen(hero, others, func() int64 { return seed + 100 }) })
	g.play(35_000)
	run := g.s.run

	// As it comes from a file.
	raw, err := json.Marshal(run.Journal()) //nolint:musttag // by the names of the fields
	if err != nil {
		t.Fatal(err)
	}
	var j dungeon.Journal
	err = json.Unmarshal(raw, &j) //nolint:musttag // by the names of the fields
	if err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	over, err := adventure.Replay(run.Seed, recruits(hero), recruits(others), &j)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("level %d, %d heroes, battles %v, %d commands, %d KB, played over in %v",
		run.Depth(), run.Heroes(), g.ends, len(j.Commands), len(raw)>>10, time.Since(began))
	want, got := state(t, run), state(t, over)
	if !bytes.Equal(want, got) {
		at := 0
		for at < min(len(want), len(got)) && want[at] == got[at] {
			at++
		}
		from := max(0, at-150)
		t.Fatalf("the state is another:\nwant %s\ngot  %s", want[from:min(at+150, len(want))], got[from:min(at+150, len(got))])
	}
	tally, again := run.Tally(), over.Tally()
	if tally.Score() != again.Score() {
		t.Errorf("the score is %d, was %d", again.Score(), tally.Score())
	}

	return g
}

func sturdy(name string, weapon dungeon.ItemID, hp int) Hero {
	return Hero{Unit: party.Unit{Name: name, HP: hp, ATK: 6, MP: 9}, Weapon: weapon, Personality: dungeon.Personalities[len(name)%len(dungeon.Personalities)]}
}

// A journal that does not fit the adventure is told from a true one.
func TestJournalMadeUpIsRefused(t *testing.T) {
	hero := []Hero{sturdy("Bas", dungeon.ItemGladius, 300)}
	g := &gambler{t: t, rng: rand.New(rand.NewPCG(5, 5)), ends: map[dungeon.Ending]int{}} //nolint:gosec // a test
	g.draw(func() { g.s = NewScreen(hero, nil, func() int64 { return 5 }) })
	for g.battles == 0 {
		g.play(100)
	}
	whole := g.s.run.Journal()
	i := slices.IndexFunc(whole.Commands, func(c dungeon.Command) bool { return c.Do == dungeon.DoBattle })
	battle := *whole.Commands[i].Fought

	for name, forge := range map[string]func(j *dungeon.Journal){
		"a battle not fought": func(j *dungeon.Journal) { j.Commands = j.Commands[i:] },
		"no moves in it":      func(j *dungeon.Journal) { j.Commands[i].Fought = &dungeon.BattleRecord{End: dungeon.Won} },
		"another end": func(j *dungeon.Journal) {
			b := battle
			b.End = dungeon.Escaped
			if battle.End == b.End {
				b.End = dungeon.Won
			}
			j.Commands[i].Fought = &b
		},
		"a command of no player": func(j *dungeon.Journal) { j.Commands[0].Do = "add_coins" },
		"time going back":        func(j *dungeon.Journal) { j.Ticks = 0 },
		"no beginning":           func(j *dungeon.Journal) { j.Whole = false },
	} {
		j := *whole
		j.Commands = slices.Clone(whole.Commands)
		forge(&j)
		_, err := adventure.Replay(5, recruits(hero), nil, &j)
		if err == nil {
			t.Errorf("%s: it was believed", name)
		}
	}
}
