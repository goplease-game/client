package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

const (
	// hideoutChance is the chance in a hundred that a level has a secret room;
	// it grows by as much with every level in a row the party found none on.
	hideoutChance = 15
	// hideoutDeeper is how many levels deeper than the level the foes in a secret
	// room are from; minHideoutPack, how many there are at least.
	hideoutDeeper  = 2
	minHideoutPack = 2
	// maxHideoutChests is how many chests a secret room has at most.
	maxHideoutChests = 3
	// deepStairs is how many levels down the stairs in a secret room lead.
	deepStairs = 2
	// hideoutMargin is how many cells past the edge of the level's map a secret
	// room may be, where there is no place for it within.
	hideoutMargin = 2*vaultReach + maxPassage

	// A sign is noticed from this many cells away.
	crackSight  = 3
	draftSight  = 3
	buttonSight = 2
	// The button is minButtonWay to maxButtonWay cells from the wall it opens,
	// and in sight of it: the party sees what it has done.
	minButtonWay = 2
	maxButtonWay = 5
	// startRoom is how many cells round the way in are left to the party, with no
	// button: it stands there on arrival.
	startRoom = 2

	// hideoutStream picks the random numbers of the secret rooms, apart from the
	// level's own. hideoutPack is the room their packs are said to be in.
	hideoutStream = 0x5EC4
	hideoutPack   = -1
)

// Sign is what gives a secret room away.
type Sign int

// The signs.
const (
	SignCrack  Sign = iota // a crack in the wall before it
	SignDraft              // dust drawn to the wall before it
	SignButton             // a button in the floor near by, which opens it

	signCount = iota
)

// Hideout is a secret room of a level, off by itself in the rock like a
// Vault. Until it is found neither it nor the way there is floor.
type Hideout struct {
	Cells []ds.HexCoord
	// Passage is the way to it, from the room out: its last cell is the wall
	// that opens, see Entrance.
	Passage []ds.HexCoord
	Sign    Sign
	Button  ds.HexCoord // the cell of the button, for SignButton
	// Noticed is whether the party has seen its sign.
	Noticed bool
	Open    bool

	// has is what is in it; keeper, who stands in the middle, if someone does.
	has    contents
	keeper Keeper
	foes   []Enemy // those in it, until it is found
	chests int     // how many there are in it
	center ds.HexCoord
	side   int // which of ring leads out of it
}

// contents tells what there is in a secret room.
type contents struct {
	// weight is how often a room has these, out of all the weights.
	weight                       int
	chests, foes, keeper, stairs bool
}

// hideouts are what there may be in a secret room: never foes alone.
var hideouts = []contents{
	{weight: 25, chests: true},
	{weight: 35, chests: true, foes: true},
	{weight: 15, keeper: true},
	{weight: 10, chests: true, keeper: true},
	{weight: 5, stairs: true},
	{weight: 10, chests: true, foes: true, keeper: true},
}

// Entrance returns the wall that opens the way to the room.
func (h *Hideout) Entrance() ds.HexCoord { return h.Passage[len(h.Passage)-1] }

// Stairs returns the cell of the stairs in the room; ok is false if there are
// none, or the room is not found yet.
func (h *Hideout) Stairs() (c ds.HexCoord, ok bool) {
	if h == nil || !h.Open || !h.has.stairs {
		return ds.HexCoord{}, false
	}

	return h.at(3, vaultRadius), true //nolint:mnd // across from the way in
}

// at returns the cell n steps from the middle, turns sixths of a turn from the
// way out.
func (h *Hideout) at(turns, n int) ds.HexCoord {
	return along(h.center, ring[(h.side+turns)%hexSides], n)
}

// digHideout finds a place for a secret room in the solid rock of the level.
// It is as large as a vault, and has no floor yet. It returns nil if there is
// no place.
func (l *Level) digHideout(rng *rand.Rand) *Hideout {
	cols, rows := mapSize(l.Depth)
	if h := l.hideoutIn(rng, cols, rows, 0); h != nil {
		return h
	}

	return l.hideoutIn(rng, cols, rows, hideoutMargin)
}

// hideoutIn is digHideout for the cols×rows map with margin more cells on
// every side.
func (l *Level) hideoutIn(rng *rand.Rand, cols, rows, margin int) *Hideout {
	inside := func(c ds.HexCoord, edge int) bool {
		x, y := toOffset(c)
		return x >= edge-margin && y >= edge-margin && x < cols+margin-edge && y < rows+margin-edge
	}
	w, h := cols+2*margin, rows+2*margin
	for _, n := range rng.Perm(w * h) {
		center := toAxial(n%w-margin, n/w-margin)
		if !inside(center, vaultRadius+1) || !l.solid(center, vaultReach) ||
			slices.ContainsFunc(l.Vaults, func(v Vault) bool { return grid.Distance(v.center, center) < 2*vaultReach }) {
			continue
		}
		for _, side := range rng.Perm(hexSides) {
			way := l.passage(center, ring[side], func(c ds.HexCoord) bool { return inside(c, 1) })
			if way == nil {
				continue
			}

			return &Hideout{
				Cells:   disc(center, vaultRadius),
				Passage: append([]ds.HexCoord{along(center, ring[side], vaultDoor)}, way...),
				center:  center,
				side:    side,
			}
		}
	}

	return nil
}

// placeHideout puts a secret room on the level, if it is to have one: the
// longer the party has found none, the likelier. Everyone else on the level is
// placed before.
func (r *Run) placeHideout() {
	l := r.Level
	rng := rand.New(rand.NewPCG(uint64(l.Seed), l.stream(hideoutStream))) //nolint:gosec // a game's map, not a secret
	if rng.IntN(100) >= hideoutChance*(1+r.hideoutMisses) {               //nolint:mnd
		return
	}
	r.digSecret(rng)
}

// digSecret puts a secret room on the level and settles what is in it, if there is a
// place for one.
func (r *Run) digSecret(rng *rand.Rand) {
	l := r.Level
	h := l.digHideout(rng)
	if h == nil {
		return
	}
	h.has = r.contentsOf(rng)
	h.keeper, _ = r.absentKeeper(rng)
	h.Sign = Sign(rng.IntN(signCount))
	if h.Sign == SignButton {
		var ok bool
		if h.Button, ok = r.buttonSpot(rng, h.Entrance()); !ok {
			h.Sign = SignCrack
		}
	}
	h.fill(rng, l.Depth)
	l.Hideout = h
}

// contentsOf picks what is in a secret room of the level. There are no stairs
// where they would lead past a boss. At a place to rest there are no foes
// and no other stairs, and nobody if all who may be there are.
func (r *Run) contentsOf(rng *rand.Rand) contents {
	l, someone := r.Level, len(r.absentKeepers()) > 0
	var may []contents
	all := 0
	for _, c := range hideouts {
		past := (l.Depth+deepStairs-1)/MaxDepth != (l.Depth-1)/MaxDepth
		if c.stairs && past || l.Rest && (c.foes || c.stairs) || c.keeper && !someone {
			continue
		}
		may = append(may, c)
		all += c.weight
	}
	n := rng.IntN(all)
	for _, c := range may {
		if n -= c.weight; n < 0 {
			return c
		}
	}

	return may[0]
}

// absentKeepers returns the keepers who are not on the level, in the open nor in a
// vault. The healer is never at a place to rest: the stairs have just healed the
// party.
func (r *Run) absentKeepers() []Keeper {
	l := r.Level
	var absent []Keeper
	for k := range Keeper(keeperCount) {
		if k == KeeperGambler && r.noGambler || k == KeeperHealer && l.Rest ||
			slices.ContainsFunc(l.Vaults, func(v Vault) bool { return v.Keeper == k }) ||
			slices.ContainsFunc(l.Posts, func(p KeeperPost) bool { return p.Keeper == k }) {
			continue
		}
		absent = append(absent, k)
	}

	return absent
}

// absentKeeper picks one of the absentKeepers; ok is false if there is none.
func (r *Run) absentKeeper(rng *rand.Rand) (k Keeper, ok bool) {
	absent := r.absentKeepers()
	if len(absent) == 0 {
		return 0, false
	}

	return absent[rng.IntN(len(absent))], true
}

// buttonSpot picks a cell for the button that opens the wall on c; ok is false
// if there is none.
func (r *Run) buttonSpot(rng *rand.Rand, c ds.HexCoord) (at ds.HexCoord, ok bool) {
	l, taken := r.Level, r.takenCells()
	if r.hasWhisperer {
		taken[r.whisperer] = true
	}
	var spots []ds.HexCoord
	for _, s := range disc(c, maxButtonWay) {
		if l.IsFloor(s) && !taken[s] && grid.Distance(s, c) >= minButtonWay &&
			grid.Distance(s, l.Start) > startRoom && Visible(l, s, maxButtonWay)[c] {
			spots = append(spots, s)
		}
	}
	if len(spots) == 0 {
		return ds.HexCoord{}, false
	}

	return spots[rng.IntN(len(spots))], true
}

// HiddenWay reports whether c is a wall the party has noticed something about:
// a hero sent to it opens the secret room behind.
func (r *Run) HiddenWay(c ds.HexCoord) bool {
	h := r.Level.Hideout
	return h != nil && h.Noticed && !h.Open && h.Sign != SignButton && h.Entrance() == c
}

// buttonAt reports whether the button of a secret room not found yet is on c.
func (r *Run) buttonAt(c ds.HexCoord) bool {
	h := r.Level.Hideout
	return h != nil && !h.Open && h.Sign == SignButton && h.Button == c
}

// noticeSign has the party notice the sign of the secret room, if one of the heroes on
// cells from is near enough.
func (r *Run) noticeSign(from []ds.HexCoord) {
	h := r.Level.Hideout
	if h == nil || h.Noticed {
		return
	}
	at, sight := h.Entrance(), crackSight
	switch h.Sign {
	case SignDraft:
		sight = draftSight
	case SignButton:
		at, sight = h.Button, buttonSight
	case SignCrack:
	}
	if !r.visible[at] {
		return
	}
	for _, c := range from {
		if grid.Distance(c, at) <= sight {
			h.Noticed = true
		}
	}
}

// pressButton opens the secret room if a hero stands still on its button, and
// reports whether one does.
func (r *Run) pressButton() bool {
	for i := range r.heroes {
		if w := &r.heroes[i]; r.stats[i].HP > 0 && len(w.path) == 0 && r.buttonAt(w.cell) {
			r.openHideout()
			return true
		}
	}

	return false
}

// openHideout opens the secret room: it is floor from then on, and what is in
// it is on the level.
func (r *Run) openHideout() {
	l, h := r.Level, r.Level.Hideout
	h.Open, h.Noticed = true, true
	for _, c := range slices.Concat(h.Passage, h.Cells) {
		l.Floor[c] = true
		if r.seen[c] { // as a wall
			r.seenFloor++
		}
	}

	rng := rand.New(rand.NewPCG(uint64(r.Seed)+1, l.stream(hideoutStream))) //nolint:gosec // a game's loot, not a secret
	for n := range h.chests {
		// At the wall across from the way in, and on both sides of it.
		at := h.at([maxHideoutChests]int{3, 2, 4}[n], vaultRadius) //nolint:mnd
		r.chests = append(r.chests, Chest{Cell: at, item: r.fresh(rollLoot(rng, l.Depth))})
	}
	if h.has.foes {
		p := Pack{Room: hideoutPack, hidden: true, Enemies: h.foes}
		// With no chest to guard, as in an adventure saved before, they have a thing on them.
		if !h.has.chests {
			p.prize = r.fresh(rollLoot(rng, l.Depth))
		}
		p.giveSkills(r.Seed, l)
		r.packs = append(r.packs, p)
	}
	r.look()
}

// fill settles how many chests there are in the room, on level depth, and who
// guards it.
func (h *Hideout) fill(rng *rand.Rand, depth int) {
	if h.has.chests {
		h.chests = 1 + rng.IntN(maxHideoutChests)
	}
	if h.has.foes {
		h.foes = h.guards(rng, depth)
	}
}

// guards returns the foes in the room, on level depth: such as are met
// hideoutDeeper levels further down.
func (h *Hideout) guards(rng *rand.Rand, depth int) []Enemy {
	depth += hideoutDeeper
	// In the middle, unless someone stands there, and round it, the furthest
	// from the way in first.
	var cells []ds.HexCoord
	if !h.has.keeper {
		cells = append(cells, h.center)
	}
	for _, turns := range [...]int{3, 2, 4, 1} { //nolint:mnd
		cells = append(cells, h.at(turns, 1))
	}

	cells = cells[:max(minHideoutPack, packSize(rng, depth))]
	foes := foesTogether(rng, depth, cells)
	for i := range foes {
		foes[i].Aggro, foes[i].Depth = aggroFor(rng, depth), depth
	}

	return foes
}

// levelsDown returns how many levels down the party goes from where it stands:
// more than one by the stairs of a secret room.
func (r *Run) levelsDown() int {
	c, ok := r.Level.Hideout.Stairs()
	if ok && slices.ContainsFunc(r.heroes, func(w walker) bool { return w.cell == c && len(w.path) == 0 }) {
		return deepStairs
	}

	return 1
}
