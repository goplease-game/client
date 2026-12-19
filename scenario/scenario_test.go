package scenario_test

import (
	"strings"
	"testing"

	"github.com/goplease-game/client/scenario"
	"github.com/goplease-game/client/tutorial"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// goblinName is what the challenges name their goblins.
const goblinName = "Goblin"

// renamedParty is the default party with every hero renamed, so a test can
// tell the player's heroes from the default ones.
func renamedParty() party.Party {
	p := party.Default()
	for i := range p.Units {
		p.Units[i].Name = "Mine " + p.Units[i].Name
	}

	return p
}

// p1Units returns the player's units in hand and on the board.
func p1Units(sc *scenario.Scenario) (hand, board []*server.Unit) {
	for _, c := range sc.Board.Cells {
		if c.Unit != nil && c.Unit.OwnerID == sc.P1.ID {
			board = append(board, c.Unit)
		}
	}

	return sc.P1.Units, board
}

// Every scenario fields the player's own heroes, each at most once: a placed
// hero is not dealt again. A scenario may leave some heroes out, like You lose.
// Puzzles with heroes of their own (OwnHeroes) are left out.
func TestScenariosFieldPlayerPartyOnce(t *testing.T) {
	p := renamedParty()

	for id := range scenario.Scenarios {
		t.Run(string(id), func(t *testing.T) {
			sc := scenario.Load(id, p)
			if sc.OwnHeroes {
				t.Skip("fields heroes of its own")
			}
			hand, board := p1Units(sc)

			if got := len(hand) + len(board); got > party.Size {
				t.Fatalf("player has %d heroes in hand and %d on the board, want %d at most",
					len(hand), len(board), party.Size)
			}

			slots := map[int]bool{}
			for _, u := range append(hand, board...) {
				if slots[u.TemplateID] {
					t.Fatalf("hero in slot %d is dealt twice", u.TemplateID)
				}
				slots[u.TemplateID] = true

				if want := p.Units[u.TemplateID-1].Name; u.Name != want {
					t.Errorf("hero in slot %d is %q, want the player's %q", u.TemplateID, u.Name, want)
				}
			}
		})
	}
}

func TestYouWinStartsWithEveryHeroPlaced(t *testing.T) {
	hand, board := p1Units(scenario.Load(scenario.YouWin, renamedParty()))

	if len(hand) != 0 || len(board) != party.Size {
		t.Fatalf("%d heroes in hand, %d on the board; want all %d on the board", len(hand), len(board), party.Size)
	}
}

// Ambush! fields its own three heroes against enemies of its own, the
// Bram (Fortify) acting first, and is lost when any hero falls. The number of enemies
// is a matter of tuning, so it is not checked.
func TestAmbushSetup(t *testing.T) {
	sc := scenario.Load(scenario.Ambush, renamedParty())
	ar := sc.Arena()

	if !ar.LoseOnFirstDeath {
		t.Error("LoseOnFirstDeath is off")
	}
	if !ar.DisablePhantomAP {
		t.Error("DisablePhantomAP is off")
	}
	if !sc.Tutorial.Briefing {
		t.Error("the intro is a lesson, not a briefing")
	}
	if !sc.HideGameLog || !sc.HideInfoPanel || !sc.HideRoundBanner {
		t.Errorf("HideGameLog %v, HideInfoPanel %v, HideRoundBanner %v: want all hidden",
			sc.HideGameLog, sc.HideInfoPanel, sc.HideRoundBanner)
	}
	if len(sc.Tutorial.Objectives) == 0 {
		t.Error("the briefing lists no objectives")
	}
	// A hero's death loses the game: the end screen must say which
	// objective that broke.
	var breaks bool
	for _, o := range sc.Tutorial.Objectives {
		breaks = breaks || o.FailedBy == tutorial.LossHeroDied
	}
	if !breaks {
		t.Error("no objective is failed by a hero dying")
	}
	if sc.EndScreen == nil || !sc.EndScreen.ShowUnits || sc.EndScreen.ShowStats || sc.EndScreen.VictoryText == "" {
		t.Errorf("EndScreen = %+v, want the scenario's own: a victory line, the units, no detailed score", sc.EndScreen)
	}
	if len(sc.P1.Units) != 0 || len(sc.P2.Units) != 0 {
		t.Fatalf("hands: %d and %d units, want none", len(sc.P1.Units), len(sc.P2.Units))
	}
	heroes, enemies := 0, 0
	for _, u := range sc.Queue {
		if u.OwnerID == sc.P1.ID {
			heroes++
		} else {
			enemies++
		}
	}
	if heroes != 3 || enemies == 0 {
		t.Fatalf("%d heroes and %d enemies, want 3 heroes and some enemies", heroes, enemies)
	}
	if first := sc.Queue[0]; first.Name != "Bram" || first.OwnerID != sc.P1.ID {
		t.Fatalf("first in queue is %q, want the player's Bram", first.Name)
	}
	for _, u := range sc.Queue {
		if sc.Board.Cells[u.PosVal()].Unit != u {
			t.Errorf("%s is not on the board at %s", u.Name, u.PosVal())
		}
		if u.IsOpponent != (u.OwnerID == sc.P2.ID) {
			t.Errorf("%s: IsOpponent = %v", u.Name, u.IsOpponent)
		}
	}
}

// The Provoke puzzle hangs on its setup: the heroes act Wren, Aldric,
// Tobin, before the assassins; Aldric has Provoke and Shield Bash and can
// reach a cell next to two assassins, but no cell is next to all three;
// Wren and Tobin are badly wounded.
func TestKnivesInTheDarkSetup(t *testing.T) {
	sc := scenario.Load(scenario.KnivesInTheDark, renamedParty())

	var order []string
	var warden *server.Unit
	var assassins []*server.Unit
	for _, u := range sc.Queue {
		switch {
		case u.OwnerID == sc.P2.ID:
			assassins = append(assassins, u)
		case len(assassins) > 0:
			t.Errorf("%s acts after an assassin", u.Name)
		default:
			order = append(order, u.Name)
			if u.Name == "Aldric" {
				warden = u
			} else if u.CurrentHP*2 > u.BaseHP {
				t.Errorf("%s has %d of %d HP, want them badly wounded", u.Name, u.CurrentHP, u.BaseHP)
			}
		}
	}
	if got := strings.Join(order, ", "); got != "Wren, Aldric, Tobin" {
		t.Fatalf("heroes act %s, want Wren, Aldric, Tobin", got)
	}
	for _, id := range []ability.ID{ability.Provoke, ability.ShieldBash} {
		if !warden.HasAbility(id) {
			t.Errorf("Aldric lacks %s", id)
		}
	}
	if len(assassins) != 3 {
		t.Fatalf("%d assassins, want 3", len(assassins))
	}

	next := func(at server.HexCoord) int {
		n := 0
		for _, a := range assassins {
			if at.Distance(a.PosVal()) == 1 {
				n++
			}
		}
		return n
	}
	var pair bool
	for at := range sc.Board.Cells {
		if next(at) == len(assassins) {
			t.Errorf("%s is next to every assassin: one Provoke would catch them all", at)
		}
		if _, ok := server.PathCost(warden.PosVal(), at, warden.CurrentMP, *sc.Board); ok && next(at) == 2 {
			pair = true
		}
	}
	if !pair {
		t.Error("Aldric can reach no cell next to two assassins")
	}
}

// The Translocation puzzle hangs on its setup: heroes act Bas, Mist, Grit;
// bandits stand on every side of Mist; Grit is within Translocation's
// range of her; and two brutes outlast Grit's spin. Only one of them
// could reach Mist after the swap, and Bas can reach him to stun him.
func TestEyeOfTheStormSetup(t *testing.T) {
	sc := scenario.Load(scenario.EyeOfTheStorm, renamedParty())

	bas, mist, grit := sc.Queue[0], sc.Queue[1], sc.Queue[2]
	if got := bas.Name + ", " + mist.Name + ", " + grit.Name; got != "Bas, Mist, Grit" {
		t.Fatalf("heroes act %s; want Bas, Mist, Grit", got)
	}
	if !mist.HasAbility(ability.Translocation) || !bas.HasAbility(ability.ShieldBash) || !grit.HasAbility(ability.IdolihuSpin) {
		t.Fatal("Mist needs Translocation, Bas Shield Bash and Grit Idolihu Spin")
	}
	if d := mist.PosVal().Distance(grit.PosVal()); d > ability.ByID(ability.Translocation).Range {
		t.Errorf("Grit is %d cells from Mist, out of Translocation's range", d)
	}

	enemies, tough, threats := 0, 0, 0
	for _, u := range sc.Queue {
		if u.OwnerID != sc.P2.ID {
			continue
		}
		enemies++
		if u.PosVal().Distance(mist.PosVal()) != 1 {
			t.Errorf("%s at %s is not next to Mist", u.Name, u.PosVal())
		}
		if u.CurrentHP <= grit.CurrentAtk {
			continue
		}
		tough++
		// Grit's cell is where Mist lands after the swap.
		if u.PosVal().Distance(grit.PosVal()) > u.CurrentMP+1 {
			continue
		}
		threats++
		if d := u.PosVal().Distance(bas.PosVal()); d > bas.CurrentMP+1 {
			t.Errorf("%s threatens Mist but is %d cells from Bas, out of his reach", u.Name, d)
		}
	}
	if enemies != 6 {
		t.Errorf("%d enemies, want one on each of Mist's 6 sides", enemies)
	}
	if tough != 2 {
		t.Errorf("%d enemies outlast the spin, want 2", tough)
	}
	if threats != 1 {
		t.Errorf("%d survivors of the spin could reach Mist after the swap, want 1 for Bas to stun", threats)
	}
}

// The Hamstring Shot puzzle hangs on its setup: Fletch acts first with
// Hamstring Shot; Silver dies to one hit of the goblin; the goblin can reach
// Silver this turn; and it is out of Fletch's range until she steps forward.
func TestArrowToTheKneeSetup(t *testing.T) {
	sc := scenario.Load(scenario.ArrowToTheKnee, renamedParty())

	fletch, silver := sc.Queue[0], sc.Queue[1]
	if fletch.Name != "Fletch" || silver.Name != "Silver" {
		t.Fatalf("heroes act %s, %s; want Fletch, Silver", fletch.Name, silver.Name)
	}
	if !fletch.HasAbility(ability.HamstringShot) {
		t.Fatal("Fletch needs Hamstring Shot")
	}

	var goblin *server.Unit
	for _, u := range sc.Queue {
		if u.Name == goblinName {
			goblin = u
		}
	}
	if goblin == nil {
		t.Fatal("no goblin")
	}
	if silver.CurrentHP > goblin.CurrentAtk {
		t.Errorf("Silver has %d HP and survives the goblin's %d damage", silver.CurrentHP, goblin.CurrentAtk)
	}
	if d := goblin.PosVal().Distance(silver.PosVal()); d > goblin.CurrentMP+1 {
		t.Errorf("the goblin is %d cells from Silver, out of its reach", d)
	}
	r := ability.ByID(ability.HamstringShot).Range
	if d := goblin.PosVal().Distance(fletch.PosVal()); d <= r || d > r+fletch.CurrentMP {
		t.Errorf("the goblin is %d cells from Fletch; want just out of Hamstring Shot's range (%d), within a step", d, r)
	}

	// Fletch cannot kite the ogre: having stepped back and shot, Fletch is
	// still within the ogre's reach.
	shot := ability.ByID(ability.BasicRangeAttack).Range
	for _, u := range sc.Queue {
		if u.Name == "Ogre" && u.CurrentMP+1 < shot {
			t.Errorf("the ogre reaches %d cells, Fletch shoots from %d: Fletch can kite it", u.CurrentMP+1, shot)
		}
	}
}

// The Silver puzzle hangs on its setup: Mist acts first and can reach
// Silver with Time Warp; Silver, at 1 HP and with all four skills, starts
// next to the brute; Grit stands next to the brute with a free cell across
// it for Gang Up; Grit cannot reach the shaman, nor Mist kill it.
func TestBackInABlinkSetup(t *testing.T) {
	sc := scenario.Load(scenario.BackInABlink, renamedParty())

	mist, silver, grit := sc.Queue[0], sc.Queue[1], sc.Queue[2]
	if got := mist.Name + ", " + silver.Name + ", " + grit.Name; got != "Mist, Silver, Grit" {
		t.Fatalf("heroes act %s; want Mist, Silver, Grit", got)
	}
	if !mist.HasAbility(ability.TimeWarp) {
		t.Fatal("Mist needs Time Warp")
	}
	for _, id := range []ability.ID{ability.ShadowStep, ability.GangUp, ability.Eliminate, ability.Opportunity} {
		if !silver.HasAbility(id) {
			t.Errorf("Silver lacks %s", id)
		}
	}
	if d := mist.PosVal().Distance(silver.PosVal()); d > ability.ByID(ability.TimeWarp).Range {
		t.Errorf("Silver is %d cells from Mist, out of Time Warp's range", d)
	}
	if silver.CurrentHP != 1 {
		t.Errorf("Silver has %d HP, want 1", silver.CurrentHP)
	}

	var brute, shaman *server.Unit
	for _, u := range sc.Queue {
		switch u.Name {
		case "Brute":
			brute = u
		case "Shaman":
			shaman = u
		}
	}
	if brute == nil || shaman == nil {
		t.Fatal("want a brute and a shaman")
	}
	b := brute.PosVal()
	if silver.PosVal().Distance(b) != 1 || grit.PosVal().Distance(b) != 1 {
		t.Error("Silver and Grit must both start next to the brute")
	}
	g := grit.PosVal()
	across := server.HexCoord{Q: 2*b.Q - g.Q, R: 2*b.R - g.R}
	if c, ok := sc.Board.Cells[across]; !ok || c.Unit != nil {
		t.Errorf("the cell across the brute from Grit, %s, is not free", across)
	}
	if d := shaman.PosVal().Distance(g); d <= grit.CurrentMP+1 {
		t.Errorf("Grit can reach the shaman (%d cells)", d)
	}
	if mist.CurrentAtk >= shaman.CurrentHP {
		t.Errorf("Mist's shot (%d) kills the shaman (%d HP)", mist.CurrentAtk, shaman.CurrentHP)
	}
}

// The July puzzle is won by holding out: the arena ends the game after its
// rounds, July has her whole kit, and Bas and Fletch can't move.
func TestHangInThereSetup(t *testing.T) {
	sc := scenario.Load(scenario.HangInThere, renamedParty())

	if sc.SurviveRounds <= 0 || sc.Arena().WinAfterRounds != sc.SurviveRounds {
		t.Fatalf("survive %d rounds, arena wins after %d", sc.SurviveRounds, sc.Arena().WinAfterRounds)
	}
	july := sc.Queue[0]
	if july.Name != "July" {
		t.Fatalf("%s acts first, want July", july.Name)
	}
	for _, id := range []ability.ID{ability.Heal, ability.Equalize, ability.Purify, ability.BottomlessVial} {
		if !july.HasAbility(id) {
			t.Errorf("July lacks %s", id)
		}
	}
	poison := false
	for _, u := range sc.Queue[1:] {
		switch {
		case u.OwnerID == july.OwnerID && u.BaseMP != 0:
			t.Errorf("%s can move, want them held in place", u.Name)
		case u.OwnerID != july.OwnerID && u.HasAbility(ability.VenomBlade):
			poison = true
		}
	}
	if !poison {
		t.Error("no poisoner: Purify has nothing to clear")
	}
}

// Every challenge is a registered scenario that briefs the player, lists
// what they must do and ends with its own results.
func TestChallenges(t *testing.T) {
	if len(scenario.Challenges) == 0 {
		t.Fatal("no challenges")
	}
	for _, c := range scenario.Challenges {
		if _, ok := scenario.Scenarios[c.ID]; !ok {
			t.Errorf("%s: no such scenario", c.ID)
			continue
		}
		sc := scenario.Load(c.ID, renamedParty())
		if !sc.Tutorial.Briefing || len(sc.Tutorial.Steps) == 0 {
			t.Errorf("%s: no briefing", c.ID)
		}
		// A win is saved under the briefing's ID: a missing or a shared one
		// would tick off the wrong challenges.
		if sc.Tutorial.ID != string(c.ID) {
			t.Errorf("%s: the briefing's ID is %q, want the challenge's", c.ID, sc.Tutorial.ID)
		}
		if len(sc.Tutorial.Objectives) == 0 {
			t.Errorf("%s: no objectives", c.ID)
		}
		if sc.EndScreen == nil {
			t.Errorf("%s: no end screen of its own", c.ID)
		}
	}
}

// Players see only the challenges made for them; dev mode adds every other
// scenario, marked as the developers'.
func TestChallengesFor(t *testing.T) {
	players := scenario.ChallengesFor(false)
	if len(players) != len(scenario.Challenges) {
		t.Errorf("without dev mode: %d challenges, want %d", len(players), len(scenario.Challenges))
	}
	for i, c := range players {
		if c.Dev {
			t.Errorf("%s is for developers, yet shown without dev mode", c.ID)
		}
		if i > 0 && c.Difficulty < players[i-1].Difficulty {
			t.Errorf("%s (%d) comes after the harder %s (%d): want the easiest first",
				c.ID, c.Difficulty, players[i-1].ID, players[i-1].Difficulty)
		}
	}

	all := scenario.ChallengesFor(true)
	if len(all) != len(scenario.Scenarios) {
		t.Errorf("in dev mode: %d challenges, want every scenario, %d", len(all), len(scenario.Scenarios))
	}
	seen := map[scenario.ID]bool{}
	for i, c := range all {
		if seen[c.ID] {
			t.Errorf("%s is listed twice", c.ID)
		}
		seen[c.ID] = true
		if c.Dev != (i >= len(players)) {
			t.Errorf("%s: Dev = %v, want the players' first and the rest marked dev", c.ID, c.Dev)
		}
	}
	if !seen[scenario.AmbushFast] || !seen[scenario.ClassicFairArena] {
		t.Error("dev mode misses scenarios")
	}
}

// The Challenges screen loads every scenario it lists, in dev mode all of
// them: each must load, have a title and say in a line what it is about.
func TestEveryScenarioLoads(t *testing.T) {
	for id := range scenario.Scenarios {
		sc := scenario.Load(id, renamedParty())
		if sc == nil {
			t.Errorf("%s: loaded nil", id)
			continue
		}
		if sc.Title == "" {
			t.Errorf("%s: no title", id)
		}
		if sc.Description == "" {
			t.Errorf("%s: no description", id)
		}
	}
}

// The Push & Pull puzzle hangs on its setup: Gaff hooks and Grit pushes;
// one blow from the brute kills Gaff, who starts next to it; and the open
// board leaves nothing behind the brute for Grit to push it into.
func TestRockAndAHardPlaceSetup(t *testing.T) {
	sc := scenario.Load(scenario.RockAndAHardPlace, renamedParty())

	gaff, grit := sc.Queue[0], sc.Queue[1]
	if got := gaff.Name + ", " + grit.Name; got != "Gaff, Grit" {
		t.Fatalf("heroes act %s; want Gaff, Grit", got)
	}
	if !gaff.HasAbility(ability.GrapplingHook) {
		t.Fatal("Gaff needs the Grappling Hook")
	}
	if !grit.HasAbility(ability.PowerPush) {
		t.Fatal("Grit needs Power Push")
	}

	var brute *server.Unit
	for _, u := range sc.Queue {
		if u.Name == "Brute" {
			brute = u
		}
	}
	if brute == nil {
		t.Fatal("want a brute")
	}
	b := brute.PosVal()
	if gaff.PosVal().Distance(b) != 1 || grit.PosVal().Distance(b) != 1 {
		t.Error("Gaff and Grit must both start next to the brute")
	}
	if brute.CurrentAtk < gaff.CurrentHP {
		t.Errorf("the brute's blow (%d) does not kill Gaff (%d HP)", brute.CurrentAtk, gaff.CurrentHP)
	}
	g := grit.PosVal()
	across := server.HexCoord{Q: 2*b.Q - g.Q, R: 2*b.R - g.R}
	if c, ok := sc.Board.Cells[across]; !ok || c.Unit != nil {
		t.Errorf("the cell across the brute from Grit, %s, should be free", across)
	}
	if brute.CurrentHP <= gaff.CurrentAtk+grit.CurrentAtk {
		t.Errorf("Gaff and Grit kill the brute (%d HP) in one round", brute.CurrentHP)
	}
}

// The Corpse Explosion puzzle: Ash has the spell, no corpse lies on the
// board yet, and a goblin dies to one blast.
func TestAshesToAshesSetup(t *testing.T) {
	sc := scenario.Load(scenario.AshesToAshes, renamedParty())

	ash, grit := sc.Queue[0], sc.Queue[1]
	if got := ash.Name + ", " + grit.Name; got != "Ash, Grit" {
		t.Fatalf("heroes act %s; want Ash, Grit", got)
	}
	if !ash.HasAbility(ability.CorpseExplosion) {
		t.Fatal("Ash needs Corpse Explosion")
	}
	goblins := 0
	for _, c := range sc.Board.Cells {
		if c.Unit != nil && c.Unit.IsDead {
			t.Errorf("a corpse lies at %s; the board should start with none", c.Unit.PosVal())
		}
	}
	blast := ability.ByID(ability.CorpseExplosion).Effect.DealDamage
	for _, u := range sc.Queue {
		if u.Name != goblinName {
			continue
		}
		goblins++
		if u.CurrentHP > blast {
			t.Errorf("a goblin has %d HP; one blast (%d) should kill it", u.CurrentHP, blast)
		}
	}
	if goblins != 5 {
		t.Errorf("%d goblins; want 5", goblins)
	}
}


// The Fireball + Undying Will puzzle: Cinder's blast on Bas would kill
// Bas, but Undying Will catches it, and the goblins round Bas die to the
// splash.
func TestBoxedInSetup(t *testing.T) {
	sc := scenario.Load(scenario.BoxedIn, renamedParty())

	cinder, bas := sc.Queue[0], sc.Queue[1]
	if got := cinder.Name + ", " + bas.Name; got != "Cinder, Bas" {
		t.Fatalf("heroes act %s; want Cinder, Bas", got)
	}
	if !cinder.HasAbility(ability.Fireball) {
		t.Fatal("Cinder needs Fireball")
	}
	if !bas.HasAbility(ability.UndyingWill) {
		t.Fatal("Bas needs Undying Will")
	}
	if d := cinder.PosVal().Distance(bas.PosVal()); d > ability.ByID(ability.Fireball).Range {
		t.Errorf("Bas is %d cells from Cinder, out of Fireball's range", d)
	}
	if cinder.CurrentAtk < bas.CurrentHP {
		t.Errorf("a Fireball on Bas (%d) does not bring Bas (%d HP) down", cinder.CurrentAtk, bas.CurrentHP)
	}
	splash := max(1, cinder.CurrentAtk/2)
	goblins := 0
	for _, u := range sc.Queue {
		if u.Name != goblinName {
			continue
		}
		goblins++
		if u.PosVal().Distance(bas.PosVal()) != 1 {
			t.Errorf("a goblin at %s is not next to Bas", u.PosVal())
		}
		if u.CurrentHP > splash {
			t.Errorf("a goblin has %d HP; the splash (%d) should kill it", u.CurrentHP, splash)
		}
	}
	if goblins != 6 {
		t.Errorf("%d goblins; want 6, one on every side of Bas", goblins)
	}
}

// The Provoke + Cover Fire puzzle: Bas can draw the goblins, Fletch
// counters a goblin that strikes Bas, and one goblin hit kills Fletch.
func TestCorneredSetup(t *testing.T) {
	sc := scenario.Load(scenario.Cornered, renamedParty())

	bas, fletch := sc.Queue[0], sc.Queue[1]
	if got := bas.Name + ", " + fletch.Name; got != "Bas, Fletch" {
		t.Fatalf("heroes act %s; want Bas, Fletch", got)
	}
	if !bas.HasAbility(ability.Provoke) {
		t.Fatal("Bas needs Provoke")
	}
	if !fletch.HasAbility(ability.CoverFire) {
		t.Fatal("Fletch needs Cover Fire")
	}
	counter := ability.ByID(ability.CoverFire).Effect.DealDamage
	goblins := 0
	for _, u := range sc.Queue {
		if u.Name != goblinName {
			continue
		}
		goblins++
		if u.CurrentAtk < fletch.CurrentHP {
			t.Errorf("a goblin hit (%d) does not kill Fletch (%d HP)", u.CurrentAtk, fletch.CurrentHP)
		}
		if u.CurrentHP > counter {
			t.Errorf("a goblin has %d HP; Cover Fire (%d) should kill it", u.CurrentHP, counter)
		}
	}
	if goblins != 6 {
		t.Errorf("%d goblins; want 6", goblins)
	}
}
