package arena

import (
	"slices"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ws"
	"github.com/goplease-game/game-server/ability"
	"github.com/hajimehoshi/ebiten/v2"
)

// autoScreen is an arena on the turn of own, the bot advising what advice returns.
func autoScreen(own *ds.Unit, advice func() Advice) (*Screen, *sentServer) {
	server := &sentServer{}
	s := &Screen{
		server:        server,
		ready:         true,
		board:         ds.Board{Cells: ds.BoardCells{own.Pos: {Coord: own.Pos, Unit: own}}},
		unitsQueue:    []*ds.Unit{own},
		activeUnitID:  own.ID,
		footerRef:     widget.NewContainer(),
		statusBarRef:  widget.NewContainer(),
		queuePanelRef: widget.NewContainer(),
		unitCards:     map[string]*widget.Container{},
	}
	s.buildNextActionWidget()
	s.nextActionBtn.Validate()
	s.enableNextActionBtn()
	s.EnableAutoBattle(func(string) (Advice, error) { return advice(), nil }, false, func(bool) {})
	s.auto.btn.Validate()

	return s, server
}

// waitAuto has the bot do its next thing.
func waitAuto(s *Screen) {
	for range int(autoBattleDelay.Seconds()*float64(ebiten.TPS())) + 1 {
		s.updateAutoBattle()
	}
}

// Switched on, the bot ends the turn with nothing to do; the player cannot meanwhile.
func TestAutoBattlePlaysForThePlayer(t *testing.T) {
	own := &ds.Unit{ID: "own", Name: "Bas", CurrentAP: 1, CurrentMP: 3, Abilities: []ability.ID{ability.Heal}}
	s, server := autoScreen(own, func() Advice { return Advice{} })
	waitAuto(s)
	if len(server.sent) != 0 {
		t.Fatalf("switched off it does %v", server.sent)
	}

	s.toggleAutoBattle()
	s.selectUnit(own)
	s.enableNextActionBtn()
	if s.selectedUnitID != "" || !s.nextActionBtn.GetWidget().Disabled {
		t.Error("the player still commands the unit")
	}
	s.updateAutoBattle()
	if len(server.sent) != 0 {
		t.Error("it does not wait for the player to follow")
	}
	waitAuto(s)
	if len(server.sent) != 1 || server.sent[0].Action != ws.EndTurnAction {
		t.Fatalf("it does %v, not end the turn", server.sent)
	}
}

// Switched off in the middle of a turn, it leaves the rest of it to the player.
func TestAutoBattleIsSwitchedOffAtOnce(t *testing.T) {
	own := &ds.Unit{ID: "own", Name: "Bas", CurrentAP: 1, CurrentMP: 3, Abilities: []ability.ID{ability.Heal}}
	s, server := autoScreen(own, func() Advice { return Advice{} })
	s.toggleAutoBattle()
	s.auto.plan, s.auto.unitID = &Advice{Ability: ability.Heal}, own.ID
	s.toggleAutoBattle()
	waitAuto(s)
	if len(server.sent) != 0 || s.auto.plan != nil {
		t.Fatalf("it goes on: %v", server.sent)
	}
	if s.nextActionBtn.GetWidget().Disabled {
		t.Error("the player cannot end the turn")
	}
	s.endTurn()
	if len(server.sent) != 1 {
		t.Error("the turn is not the player's")
	}
}

// What the server refuses is not tried over and over: the turn ends.
func TestAutoBattleGivesUpWhatIsRefused(t *testing.T) {
	own := &ds.Unit{ID: "own", Name: "Bas", CurrentAP: 1, CurrentMP: 3, Abilities: []ability.ID{ability.Heal}}
	s, server := autoScreen(own, func() Advice { return Advice{Ability: ability.Heal} })
	s.toggleAutoBattle()
	s.auto.plan, s.auto.unitID = &Advice{Ability: ability.Heal}, own.ID
	s.autoBattleRefused()
	waitAuto(s)
	if len(server.sent) != 1 || server.sent[0].Action != ws.EndTurnAction {
		t.Fatalf("it does %v, not end the turn", server.sent)
	}
}

// The bot has a unit with half its HP or less drink what it carries, once, and go on.
func TestAutoBattleDrinksAtHalfHP(t *testing.T) {
	for hp, drinks := range map[int]bool{11: false, 10: true, 3: true} {
		own := &ds.Unit{
			ID: "own", Name: "Bas", CurrentAP: 1, CurrentMP: 3, Abilities: []ability.ID{ability.Heal},
			CurrentHP: hp, BaseHP: 20, Item: &ds.Item{ID: "potion", HealPercent: 25},
		}
		s, server := autoScreen(own, func() Advice { return Advice{} })
		s.toggleAutoBattle()
		waitAuto(s)
		if drank := server.sent[0].Action == ws.UseItem; drank != drinks {
			t.Errorf("with %d of 20 HP it drinks: %v", hp, drank)
		}
		waitAuto(s)
		if last := server.sent[len(server.sent)-1]; last.Action != ws.EndTurnAction {
			t.Errorf("with %d of 20 HP the turn does not go on: %v", hp, server.sent)
		}
	}
}

// Left on in the last battle, it plays from the first turn of the next one, and tells once
// the player switches it off.
func TestAutoBattleGoesOnInTheNextBattle(t *testing.T) {
	own := &ds.Unit{ID: "own", Name: "Bas", CurrentAP: 1, CurrentMP: 3, Abilities: []ability.ID{ability.Heal}}
	s, server := autoScreen(own, func() Advice { return Advice{} })
	var told []bool
	s.EnableAutoBattle(func(string) (Advice, error) { return Advice{}, nil }, true, func(on bool) { told = append(told, on) })
	s.auto.btn.Validate()
	waitAuto(s)
	if len(server.sent) != 1 || server.sent[0].Action != ws.EndTurnAction || len(told) != 0 {
		t.Fatalf("it does %v and tells %v", server.sent, told)
	}
	s.toggleAutoBattle()
	s.toggleAutoBattle()
	if !slices.Equal(told, []bool{false, true}) {
		t.Errorf("it tells %v", told)
	}
}
