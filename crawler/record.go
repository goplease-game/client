package crawler

import (
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"time"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/game-server/party"
)

// battleStream sets the random numbers of battles apart from others of a level.
const battleStream = 0xBA77

// Do is what a player does in an adventure.
type Do string

// All a player can do. The names are written out in the journals: a new name is a
// journal that cannot be played over.
const (
	DoWalk           Do = "walk"
	DoOpenChest      Do = "open_chest"
	DoWalkToStairs   Do = "walk_to_stairs"
	DoJumpToStairs   Do = "jump_to_stairs"
	DoStop           Do = "stop"
	DoWear           Do = "wear"
	DoWearAny        Do = "wear_any"
	DoTakeOff        Do = "take_off"
	DoUse            Do = "use"
	DoMoveHero       Do = "move_hero"
	DoMoveAbility    Do = "move_ability"
	DoHeal           Do = "heal"
	DoGamble         Do = "gamble"
	DoSwearOffDice   Do = "swear_off_dice"
	DoBuyWare        Do = "buy"
	DoSell           Do = "sell"
	DoImproveWorn    Do = "improve_worn"
	DoImproveInBag   Do = "improve_in_bag"
	DoTeach          Do = "teach"
	DoBuySecret      Do = "buy_secret"
	DoDismissKeepers Do = "dismiss_keepers"
	DoJoin           Do = "join" // the hero met joins the party
	DoSwap           Do = "swap" // they join it in place of another
	DoBattle         Do = "battle"
	DoCat            Do = "cat"
	DoJudge          Do = "judge"
	DoStay           Do = "stay" // the party goes on below the last level
	DoLoad           Do = "load" // the adventure goes on from a save
)

// errUnknownDo is the error of a command that no player can give.
var errUnknownDo = errors.New("no such command")

// Command is one thing a player did, and when.
type Command struct {
	Tick int `json:"t"` // how many times Tick was called before
	// Wait is how many milliseconds went by since the command before: the ticks stand
	// still while a window is open. It is for a human to look at, and changes nothing.
	Wait   int           `json:"ms,omitempty"`
	Do     Do            `json:"do"`
	N      []int         `json:"n,omitempty"`
	Fought *BattleRecord `json:"battle,omitempty"`
}

// BattleRecord is a battle as the player fought it: the foes need no record, they do
// the same each time.
type BattleRecord struct {
	End   Ending `json:"end"`
	Took  int    `json:"took"` // milliseconds
	Moves []Move `json:"moves"`
}

// Move is one thing the player did in a battle.
type Move struct {
	// After is how many actions the foes had taken by then.
	After int    `json:"a"`
	Wait  int    `json:"ms,omitempty"` // as in Command
	Do    string `json:"do"`           // the action, as the game server names it
	// Hero is who did it, by hero, the allies being those after the last, -1 for nobody; At, the cell of the board they did it
	// to, if any.
	Hero    int    `json:"h"`
	At      []int  `json:"at,omitempty"`
	Ability string `json:"ab,omitempty"`
}

// Journal is all a player did in an adventure, enough to play it over: the same seed and
// the same heroes come to the same end.
type Journal struct {
	Commands []Command
	Ticks    int // how many times Tick was called in all
	// Whole is false if the journal does not go back to the beginning.
	Whole bool

	last time.Time // when the last command was given
}

// Journal returns what the player has done so far.
func (r *Run) Journal() *Journal {
	j := r.journal
	j.Ticks = r.ticks

	return &j
}

// Resume has the run, just read from a save, go on with the journal saved with it; nil if
// there is none.
func (r *Run) Resume(j *Journal) {
	if j == nil {
		j = &Journal{}
	}
	r.journal, r.ticks = *j, j.Ticks
	r.act(DoLoad)()
}

// act writes down that the player does do; n is what they do it to. The function
// returned is to be called once it is done: what is done meanwhile is a part of it.
func (r *Run) act(do Do, n ...int) (done func()) {
	r.note(Command{Do: do, N: n})
	r.acting++

	return func() { r.acting-- }
}

func (r *Run) note(c Command) {
	if r.acting > 0 {
		return
	}
	now := time.Now()
	if !r.journal.last.IsZero() {
		c.Wait = int(now.Sub(r.journal.last).Milliseconds())
	}
	r.journal.last = now
	c.Tick = r.ticks
	r.journal.Commands = append(r.journal.Commands, c)
}

// Do does what c says, as the player did. DoJoin, DoSwap and DoBattle take more than the
// run knows: they are the adventure package's to do.
func (r *Run) Do(c Command) error {
	n := [3]int{}
	copy(n[:], c.N)
	switch c.Do {
	case DoWalk:
		r.WalkTo(ds.HexCoord{Q: n[0], R: n[1]})
	case DoOpenChest:
		r.OpenChest(ds.HexCoord{Q: n[0], R: n[1]})
	case DoWalkToStairs:
		r.WalkToStairs()
	case DoJumpToStairs:
		r.JumpToStairs()
	case DoStop:
		r.Stop()
	case DoWear:
		r.Wear(n[0], n[1], Slot(n[2]))
	case DoWearAny:
		r.WearAny(n[0], n[1])
	case DoTakeOff:
		r.TakeOff(n[0], Slot(n[1]))
	case DoUse:
		r.Use(n[0])
	case DoMoveHero:
		r.MoveHero(n[0], n[1])
	case DoMoveAbility:
		r.MoveAbility(n[0], n[1], n[2])
	case DoHeal:
		r.Heal()
	case DoGamble:
		r.Gamble(n[0])
	case DoSwearOffDice:
		r.SwearOffDice()
	case DoBuyWare:
		r.BuyWare(n[0])
	case DoSell:
		r.SellThing(n[0])
	case DoImproveWorn:
		r.ImproveWorn(n[0], Slot(n[1]))
	case DoImproveInBag:
		r.ImproveInBag(n[0])
	case DoTeach:
		r.Teach(n[0], Stat(n[1]))
	case DoBuySecret:
		r.Buy(Secret(n[0]))
	case DoJudge:
		r.JudgeFarm(n[0])
	case DoCat:
		r.HandleCat(CatDeed(n[0]))
	case DoDismissKeepers:
		r.DismissKeepers()
	case DoStay:
		r.Stay()
	case DoLoad:
		r.act(DoLoad)()
		r.wake()
	case DoJoin, DoSwap, DoBattle:
		return fmt.Errorf("%q: %w", c.Do, errUnknownDo)
	default:
		return fmt.Errorf("%q: %w", c.Do, errUnknownDo)
	}

	return nil
}

// wake has the party stand where it is and look round, as it does in an adventure read
// from a save.
func (r *Run) wake() {
	for i := range r.heroes {
		r.heroes[i] = walker{cell: r.heroes[i].cell}
	}
	if t := r.thief; t != nil {
		t.next, t.step, t.owed = t.cell, 0, 0
	}
	r.stride = stride{}
	if r.cat != nil {
		r.cat.stride = stride{}
	}
	r.mate.next, r.mate.step = r.mate.cell, 0
	if !r.Level.IsFloor(r.mate.cell) { // saved before the friend walked with the party
		r.callMate()
	}
	r.acting++
	r.Stop() // two may have been passing through one cell
	r.acting--
	r.look()
	if r.fighting {
		r.keepSight()
	}
}

// Recruit is a hero as they set out, or are met on the way.
type Recruit struct {
	party.Unit

	Weapon      ItemID
	Personality SkillID
}

// SetOut has heroes be the party of a run just begun; strangers is how many more may be
// met on the way.
func (r *Run) SetOut(heroes []Recruit, strangers int) {
	r.Strangers = strangers
	for i, h := range heroes {
		r.Give(i, h.Weapon)
		r.Give(i, ItemHealingPotion)
		r.SetStats(i, h.HP, h.ATK, h.MP)
		r.SetPersonality(i, h.Personality)
	}
}

// MeetingOrder returns the order in which the party meets n strangers in the dungeon
// of seed.
func MeetingOrder(seed int64, n int) []int {
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	rng := rand.New(rand.NewPCG(uint64(seed), 0)) //nolint:gosec // who is met in a game, not a secret
	rng.Shuffle(n, func(i, j int) { order[i], order[j] = order[j], order[i] })

	return order
}

// Enlist has the stranger on this level, h, join the party, see Join.
func (r *Run) Enlist(h Recruit) (hero int, ok bool) {
	defer r.act(DoJoin)()
	hero, ok = r.Join(h.Weapon, Stats{HP: h.HP, MaxHP: h.HP, ATK: h.ATK, MP: h.MP})
	if ok {
		r.SetPersonality(hero, h.Personality)
	}

	return hero, ok
}

// Ending is how a battle ended for the party.
type Ending string

// The ends of a battle.
const (
	Won     Ending = "won"
	Escaped Ending = "escaped"
	Lost    Ending = "lost"
)

// Outcome is all there is to know of a battle over.
type Outcome struct {
	End    Ending
	Heroes []HeroOutcome
	// Foes are as Escape takes them.
	Foes [][]FoeOutcome
	// Joined are the packs that joined it on the way, by index.
	Joined []int
	// Trail is where the heroes standing stood, each time any had moved.
	Trail [][]ds.HexCoord
	Fight Fight
	Moves []Move
}

// Settle closes the battle the party is in as o says, and writes it down. fallen are the
// heroes who fell in it, see EndBattle; a party that has lost is not buried.
//
// It goes by o alone: what MoveInBattle and JoinBattle have shown on the way hung on
// how fast it was drawn.
func (r *Run) Settle(o *Outcome) (fallen []int) {
	if !r.fighting || r.lost {
		return nil
	}
	o.Fight.Time = o.Fight.Time.Truncate(time.Millisecond) // as it is written down
	r.note(Command{Do: DoBattle, Fought: &BattleRecord{End: o.End, Took: int(o.Fight.Time.Milliseconds()), Moves: o.Moves}})
	r.CountFight(o.Fight)
	r.joined = nil
	for _, n := range o.Joined {
		r.JoinBattle(n)
	}
	r.retrace(o.Trail)
	switch o.End {
	case Won:
		return r.EndBattle(true, o.Heroes)
	case Escaped:
		return r.Escape(o.Heroes, o.Foes)
	case Lost:
	}
	r.MoveInBattle(o.Heroes)
	r.Lose(o.Heroes, o.Foes)

	return nil
}

// sight is what the party has seen of a level.
type sight struct {
	seen    map[ds.HexCoord]bool
	floor   int
	noticed bool // the sign of the secret room
}

// keepSight keeps what the party has seen before a battle.
func (r *Run) keepSight() {
	r.unfought = &sight{seen: maps.Clone(r.seen), floor: r.seenFloor, noticed: r.Level.Hideout != nil && r.Level.Hideout.Noticed}
}

// retrace has the party have seen what it had before the battle, and what there is to see
// from each step of trail.
func (r *Run) retrace(trail [][]ds.HexCoord) {
	if s := r.unfought; s != nil {
		r.seen, r.seenFloor, r.unfought = s.seen, s.floor, nil
		if r.Level.Hideout != nil {
			r.Level.Hideout.Noticed = s.noticed
		}
	}
	for _, cells := range trail {
		r.lookFrom(cells)
	}
}
