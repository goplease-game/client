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

	for name := range scenario.Scenarios {
		t.Run(string(name), func(t *testing.T) {
			sc := scenario.Load(name, p)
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

// Every challenge is a registered scenario that briefs the player, lists
// what they must do and ends with its own results.
func TestChallenges(t *testing.T) {
	if len(scenario.Challenges) == 0 {
		t.Fatal("no challenges")
	}
	for _, c := range scenario.Challenges {
		if _, ok := scenario.Scenarios[c.Name]; !ok {
			t.Errorf("%s: no such scenario", c.Name)
			continue
		}
		sc := scenario.Load(c.Name, renamedParty())
		if !sc.Tutorial.Briefing || len(sc.Tutorial.Steps) == 0 {
			t.Errorf("%s: no briefing", c.Name)
		}
		if len(sc.Tutorial.Objectives) == 0 {
			t.Errorf("%s: no objectives", c.Name)
		}
		if sc.EndScreen == nil {
			t.Errorf("%s: no end screen of its own", c.Name)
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
			t.Errorf("%s is for developers, yet shown without dev mode", c.Name)
		}
		if c.Difficulty == 0 {
			t.Errorf("%s has no difficulty", c.Name)
		}
		if i > 0 && c.Difficulty < players[i-1].Difficulty {
			t.Errorf("%s (%d) comes after the harder %s (%d): want the easiest first",
				c.Name, c.Difficulty, players[i-1].Name, players[i-1].Difficulty)
		}
	}

	all := scenario.ChallengesFor(true)
	if len(all) != len(scenario.Scenarios) {
		t.Errorf("in dev mode: %d challenges, want every scenario, %d", len(all), len(scenario.Scenarios))
	}
	seen := map[scenario.Name]bool{}
	for i, c := range all {
		if seen[c.Name] {
			t.Errorf("%s is listed twice", c.Name)
		}
		seen[c.Name] = true
		if c.Dev != (i >= len(players)) {
			t.Errorf("%s: Dev = %v, want the players' first and the rest marked dev", c.Name, c.Dev)
		}
	}
	if !seen[scenario.AmbushFast] || !seen[scenario.ClassicFairArena] {
		t.Error("dev mode misses scenarios")
	}
}

// The Challenges screen loads every scenario it lists, in dev mode all of
// them: each must load and say in a line what it is about.
func TestEveryScenarioLoads(t *testing.T) {
	for name := range scenario.Scenarios {
		sc := scenario.Load(name, renamedParty())
		if sc == nil {
			t.Errorf("%s: loaded nil", name)
			continue
		}
		if sc.Description == "" {
			t.Errorf("%s: no description", name)
		}
	}
}
