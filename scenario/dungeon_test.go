package scenario_test

import (
	"testing"
	"time"

	"github.com/goplease-game/client/scenario"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/api"
	"github.com/goplease-game/game-server/bot"
	"github.com/goplease-game/game-server/party"
)

// room is a dungeon room of 7 by 5 cells, its middle at 0:0.
func room() []server.HexCoord {
	var cells []server.HexCoord
	for r := -2; r <= 2; r++ {
		for x := -3; x <= 3; x++ {
			cells = append(cells, server.HexCoord{Q: x - r/2, R: r})
		}
	}

	return cells
}

func dungeonFighters() (heroes, foes []scenario.Fighter) {
	heroes = []scenario.Fighter{
		{Unit: party.Unit{Slot: 1, Name: "Bas", Portrait: "bas", AttackType: party.Melee, HP: 20, ATK: 2, MP: 3},
			HP: 12, At: server.HexCoord{Q: -3, R: 0}},
		{Unit: party.Unit{Slot: 2, Name: "Fletch", Portrait: "fletch", AttackType: party.Ranged, HP: 15, ATK: 3, MP: 2},
			HP: 15, At: server.HexCoord{Q: -2, R: -1}},
	}
	foes = []scenario.Fighter{
		{Unit: party.Unit{Slot: 1, Name: "Goblin", Portrait: "goblin-head", AttackType: party.Melee, HP: 5, ATK: 1, MP: 4},
			HP: 5, At: server.HexCoord{Q: 3, R: 0}},
	}

	return heroes, foes
}

func TestDungeonFieldsEveryoneWhereTheyStand(t *testing.T) {
	heroes, foes := dungeonFighters()
	heroes[0].Item = &server.Item{ID: "potion", HealPercent: 30}
	heroes[0].Abilities = []ability.ID{ability.BasicMeleeAttack, ability.AdventureHeal, ability.AdventureUndyingWill}
	heroes[0].ExtraCooldown = map[ability.ID]int{ability.AdventureHeal: 1}
	sc, fielded := scenario.Dungeon(room(), nil, heroes, foes, scenario.Around{})
	units := fielded.Heroes
	if units[0].ExtraCooldown[ability.AdventureHeal] != 1 {
		t.Error("the hero does not wait longer for the skill")
	}

	if len(sc.Board.Cells) != len(room()) {
		t.Fatalf("the board has %d cells, the room %d", len(sc.Board.Cells), len(room()))
	}
	if len(units) != len(heroes) || units[0].CurrentHP != 12 || units[0].BaseHP != 20 {
		t.Fatal("the heroes are not fielded hurt as they are")
	}
	if units[0].Item != heroes[0].Item || units[1].Item != nil {
		t.Fatal("the heroes do not carry their own items")
	}
	if !units[0].HasAbility(ability.AdventureHeal) || len(units[0].Abilities) != 3 || len(units[1].Abilities) != 1 {
		t.Fatalf("the heroes have %v and %v", units[0].Abilities, units[1].Abilities)
	}
	if len(sc.P1.Units) != 0 || len(sc.P2.Units) != 0 {
		t.Fatal("someone is left in hand to place")
	}
	// The queue goes hero, foe, then the heroes left.
	want := []string{"Bas", "Goblin", "Fletch"}
	for i, u := range sc.Queue {
		if u.Name != want[i] {
			t.Fatalf("queue[%d] is %s, want %s", i, u.Name, want[i])
		}
	}
	if sc.Board.Cells[server.HexCoord{Q: 3, R: 0}].Unit == nil || !sc.Board.Cells[server.HexCoord{Q: 3, R: 0}].Unit.IsOpponent {
		t.Fatal("the goblin is not where it stands")
	}
}

func TestDungeonFoesMayGoFirst(t *testing.T) {
	heroes, foes := dungeonFighters()
	sc, _ := scenario.Dungeon(room(), nil, heroes, foes, scenario.Around{FoesFirst: true})
	want := []string{"Goblin", "Bas", "Fletch"}
	if len(sc.Queue) != len(want) {
		t.Fatalf("%d in the queue, want %d", len(sc.Queue), len(want))
	}
	for i, u := range sc.Queue {
		if u.Name != want[i] {
			t.Fatalf("queue[%d] is %s, want %s", i, u.Name, want[i])
		}
	}
}

// TestDungeonBattlePlaysToTheEnd has the bot's goblin go round the room
// and beat heroes who only wait.
func TestDungeonBattlePlaysToTheEnd(t *testing.T) {
	t.Parallel()
	for name, foesFirst := range map[string]bool{"a hero first": false, "a foe first": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			heroes, foes := dungeonFighters()
			for i := range heroes {
				heroes[i].HP = 1
			}
			sc, _ := scenario.Dungeon(room(), nil, heroes, foes, scenario.Around{FoesFirst: foesFirst})
			sc.P2.IsBot = true
			session := server.NewSessionFromSnapshot(sc.Arena())
			over := make(chan server.Result, 1)
			session.OnGameOver = func(r server.Result) { over <- r }
			go bot.NewWithSession(sc.P2.ID, session).Run()
			go func() {
				for m := range session.P1Events {
					switch m.Action {
					case api.NewGameAction:
						go session.Handle(sc.P1.ID, api.ReadyToPlay, nil)
					case api.PlayUnitAction:
						go session.Handle(sc.P1.ID, api.EndTurnAction, nil)
					default:
					}
				}
			}()
			session.Start()

			select {
			case r := <-over:
				if r.WinnerIndex != 1 {
					t.Fatalf("heroes who only wait beat the goblin: %+v", r)
				}
			case <-time.After(60 * time.Second):
				t.Fatal("the battle never ended")
			}
		})
	}
}
