package adventure

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	dungeon "github.com/goplease-game/client/crawler"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/api"
	"github.com/goplease-game/game-server/bot"
	sds "github.com/goplease-game/game-server/ds"
	"github.com/goplease-game/game-server/party"
)

var (
	// ErrNotWhole is the error of a journal that does not go back to the beginning.
	ErrNotWhole = errors.New("the journal is not whole")
	// ErrDiverged is the error of a journal the adventure does not go by: it was made by
	// other rules, or made up.
	ErrDiverged = errors.New("the adventure went otherwise")
)

// eventsRoom is how many messages of a session wait for their reader in a battle played
// over: nobody reads while an action is handled.
const eventsRoom = 1 << 14

// replayed is an adventure being played over.
type replayed struct {
	run       *dungeon.Run
	heroes    []member // by hero
	strangers []member // the next to meet first
}

// member is a hero in the party, or one to be met.
type member struct {
	dungeon.Recruit

	back *dungeon.Companion // set for one who has been in the party and stayed behind
}

// Replay plays the adventure in the dungeon of seed over as journal j says. heroes are
// those who set out, others those who might be met on the way, as they were given to it.
func Replay(seed int64, heroes, others []dungeon.Recruit, j *dungeon.Journal) (*dungeon.Run, error) {
	if !j.Whole {
		return nil, ErrNotWhole
	}
	p := &replayed{run: dungeon.NewRun(seed, len(heroes))}
	for _, h := range heroes {
		p.heroes = append(p.heroes, member{Recruit: h})
	}
	for _, n := range dungeon.MeetingOrder(seed, len(others)) {
		p.strangers = append(p.strangers, member{Recruit: others[n]})
	}
	p.run.SetOut(heroes, len(others))

	for i, c := range j.Commands {
		err := p.tickTo(c.Tick)
		if err == nil {
			err = p.do(c)
		}
		if err != nil {
			return nil, fmt.Errorf("command %d, %s: %w", i, c.Do, err)
		}
	}

	return p.run, p.tickTo(j.Ticks)
}

// tickTo has the time go on to tick.
func (p *replayed) tickTo(tick int) error {
	now := p.run.Journal().Ticks
	if tick < now {
		return fmt.Errorf("tick %d comes after %d: %w", tick, now, ErrDiverged)
	}
	for range tick - now {
		p.run.Tick()
	}

	return nil
}

func (p *replayed) do(c dungeon.Command) error {
	switch c.Do {
	case dungeon.DoJoin:
		return p.join()
	case dungeon.DoSwap:
		return p.swap(c.N)
	case dungeon.DoBattle:
		return p.battle(c.Fought)
	case dungeon.DoMoveHero:
		n := p.run.Heroes()
		if len(c.N) == 2 && c.N[0] >= 0 && c.N[1] >= 0 && c.N[0] < n && c.N[1] < n && !p.run.Fighting() { //nolint:mnd
			h := p.heroes[c.N[0]]
			p.heroes = slices.Insert(slices.Delete(p.heroes, c.N[0], c.N[0]+1), c.N[1], h)
		}
	default:
	}

	return p.run.Do(c)
}

// enlist returns how the next to meet joins the party.
func (p *replayed) enlist() (hero int, ok bool) {
	if h := p.strangers[0]; h.back != nil {
		return p.run.Rejoin(h.back)
	}

	return p.run.Enlist(p.strangers[0].Recruit)
}

func (p *replayed) join() error {
	if len(p.strangers) == 0 {
		return fmt.Errorf("nobody is left to meet: %w", ErrDiverged)
	}
	if _, ok := p.enlist(); ok {
		p.heroes = append(p.heroes, p.strangers[0])
		p.strangers = p.strangers[1:]
	}

	return nil
}

func (p *replayed) swap(n []int) error {
	if len(p.strangers) == 0 || len(n) != 1 || n[0] < 0 || n[0] >= len(p.heroes) {
		return fmt.Errorf("nobody to swap: %w", ErrDiverged)
	}
	i := n[0]
	left, ok := p.run.Swap(i, p.enlist)
	if !ok {
		return nil
	}
	h, stays := p.strangers[0], p.heroes[i]
	stays.back = left
	p.strangers[0] = stays
	p.heroes = append(slices.Delete(p.heroes, i, i+1), h)

	return nil
}

// battle fights the battle the party is in as rec says.
func (p *replayed) battle(rec *dungeon.BattleRecord) error {
	units := make([]party.Unit, 0, len(p.heroes))
	for _, h := range p.heroes {
		units = append(units, h.Unit)
	}
	b, ok := NewBattle(p.run, units)
	if !ok || rec == nil {
		return fmt.Errorf("the party is in no battle: %w", ErrDiverged)
	}
	f := NewFight(b)
	err := f.play(rec.Moves)
	if err != nil {
		return err
	}
	o := f.Outcome()
	if o.End != rec.End {
		return fmt.Errorf("the battle was %s, not %s: %w", o.End, rec.End, ErrDiverged)
	}
	o.Fight.Time = time.Duration(rec.Took) * time.Millisecond
	for _, i := range slices.Backward(p.run.Settle(o)) {
		p.heroes = slices.Delete(p.heroes, i, i+1)
	}

	return nil
}

// play fights the battle at once, the player doing moves and the foes what they decide.
func (f *Fight) play(moves []dungeon.Move) error {
	sc := f.Scenario
	sc.P2.IsBot = true
	session := server.NewSessionFromSnapshot(sc.Arena())
	defer session.Close()
	session.IdleAfter = 0
	session.P1Events = make(chan api.OutMessage, eventsRoom)
	session.P2Events = make(chan api.OutMessage, eventsRoom)
	f.Watch(session)

	// catchUp has the player do all they had done by now, and reports whether there was
	// anything.
	catchUp := func() (done bool, err error) {
		for len(moves) > 0 && moves[0].After == f.foesActs && !f.isOver() {
			m := moves[0]
			moves, done = moves[1:], true
			err = f.send(m)
			if err != nil {
				return true, err
			}
		}
		for len(session.P1Events) > 0 {
			<-session.P1Events
		}

		return done, nil
	}
	var midTurn error
	foes := bot.NewStepped(sc.P2.ID, session, f.Battle.Field.Seed, func(api.Action) {
		_, err := catchUp()
		midTurn = errors.Join(midTurn, err)
	})

	session.Start()
	session.Handle(sc.P1.ID, api.ReadyToPlay, nil)
	for !f.isOver() {
		stepped, err := foes.Step()
		if err != nil {
			return err
		}
		done, err := catchUp()
		err = errors.Join(midTurn, err)
		if err != nil {
			return err
		}
		if !stepped && !done && !f.isOver() {
			return fmt.Errorf("the battle is not over, with %d moves left: %w", len(moves), ErrDiverged)
		}
	}

	return nil
}

func (f *Fight) isOver() bool {
	select {
	case <-f.over:
		return true
	default:
		return false
	}
}

// send does m for the player.
func (f *Fight) send(m dungeon.Move) error {
	var id sds.ID
	if n := slices.Index(f.fielded, m.Hero); n >= 0 {
		id = f.units.Heroes[n].ID
	} else if p := m.Hero - len(f.Battle.Heroes); p >= 0 && p < len(f.units.Pets) {
		id = f.units.Pets[p].ID
	}
	var at *server.HexCoord
	if len(m.At) == 2 { //nolint:mnd
		at = &server.HexCoord{Q: m.At[0], R: m.At[1]}
	}

	var req any
	switch action := api.Action(m.Do); action {
	case api.UnitMovedAction:
		if at == nil {
			return fmt.Errorf("a step to nowhere: %w", ErrDiverged)
		}
		req = server.UnitMovedPayload{UnitID: id, Coord: *at}
	case api.UseAbilityAction:
		req = server.UseAbilityPayload{UnitID: id, AbilityID: ability.ID(m.Ability), Target: at}
	case api.EndTurnAction:
		req = server.EndTurnPayload{UnitID: id}
	case api.UseItemAction, api.SurrenderAction:
	default:
		return fmt.Errorf("%q is not done in a battle: %w", m.Do, ErrDiverged)
	}
	data, err := json.Marshal(req)
	if err != nil {
		return err
	}
	f.session.Handle(f.Scenario.P1.ID, api.Action(m.Do), data)

	return nil
}
