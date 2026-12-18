package arena

import (
	"encoding/json"
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/client/ws"
	server "github.com/goplease-game/game-server"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// endlessServer records what an endless arena sends.
type endlessServer struct{ sent []ws.OutMessage }

func (f *endlessServer) Inbox() <-chan ws.InMessage { return nil }
func (f *endlessServer) Status() ws.ConnStatus      { return ws.StatusConnected }
func (f *endlessServer) Send(m ws.OutMessage)       { f.sent = append(f.sent, m) }
func (f *endlessServer) Connect(string)             {}
func (f *endlessServer) Disconnect()                {}
func (f *endlessServer) GuestWarning() string       { return "" }

// The run's state reads as the server writes it.
func TestEndlessStateMatchesServer(t *testing.T) {
	want := server.EndlessState{Round: 5, Points: 3, NextUpgradeRound: 7, Score: 450, Kills: 3, TopKillLevel: 2,
		HeroesLost: 1, DamageDealt: 40, DamageTaken: 25, ShieldApplied: 6, HealingDone: 9}
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}

	var got ds.EndlessState
	err = json.Unmarshal(data, &got)
	if err != nil {
		t.Fatal(err)
	}
	if got != (ds.EndlessState(want)) {
		t.Errorf("read %+v, want %+v", got, want)
	}
}

// New upgrade points open the endless window, and an upgrade asks the
// server for it in the shape the server reads.
func TestEndlessUpgrade(t *testing.T) {
	srv := &endlessServer{}
	hero := &ds.Unit{ID: "0b6f2a1e-3c4d-4e5f-8a9b-1c2d3e4f5a6b", Name: "Bas", BaseHP: 20, CurrentHP: 20, BaseMP: 3}
	enemy := &ds.Unit{ID: "e1", Name: "Rat", IsOpponent: true}
	s := &Screen{
		server:     srv,
		endless:    &ds.EndlessState{Round: 5},
		unitsQueue: []*ds.Unit{hero, enemy},
	}
	// The header button is left out: its icon is tinted by reading pixels,
	// which needs the game running.

	data, err := json.Marshal(ds.EndlessState{Round: 6, Points: 3})
	if err != nil {
		t.Fatal(err)
	}
	s.handleEndlessState(data)

	if !s.endlessOpen() {
		t.Fatal("the endless window did not open on new points")
	}
	if s.endless.Points != 3 {
		t.Fatalf("points = %d, want 3", s.endless.Points)
	}

	// A choice can be taken back; nothing goes out until every hero has one
	// and the choices are applied.
	s.pickEndlessUpgrade(hero, server.UpgradeHP)
	s.pickEndlessUpgrade(hero, "")
	s.applyEndlessUpgrades()
	if len(srv.sent) != 0 {
		t.Fatalf("sent %+v with no upgrade chosen, want nothing", srv.sent)
	}

	s.pickEndlessUpgrade(hero, server.UpgradeATK)
	s.applyEndlessUpgrades()
	if len(srv.sent) != 1 || srv.sent[0].Action != ws.EndlessUpgradeAction {
		t.Fatalf("sent %+v, want one endless upgrade", srv.sent)
	}
	raw, err := json.Marshal(srv.sent[0].Data)
	if err != nil {
		t.Fatal(err)
	}
	var req server.EndlessUpgradePayload
	err = json.Unmarshal(raw, &req)
	if err != nil {
		t.Fatal(err)
	}
	if len(req.Upgrades) != 1 || req.Upgrades[0].UnitID.String() != hero.ID || req.Upgrades[0].Upgrade != server.UpgradeATK {
		t.Errorf("asked for %+v, want ATK for %s", req, hero.ID)
	}
	if s.endlessRequired() {
		t.Error("the window is still required once the upgrades are sent")
	}

	// The points spent drop the choices.
	data, err = json.Marshal(ds.EndlessState{Round: 6})
	if err != nil {
		t.Fatal(err)
	}
	s.handleEndlessState(data)
	if len(s.endlessPicks) != 0 {
		t.Errorf("choices left after the points were spent: %v", s.endlessPicks)
	}
}

func TestEndlessNextUpgrade(t *testing.T) {
	for rounds, want := range map[int]string{1: "Next upgrade in 1 round", 3: "Next upgrade in 3 rounds"} {
		if got := endlessNextUpgrade(rounds); got != want {
			t.Errorf("%d round(s) left: %q, want %q", rounds, got, want)
		}
	}
}

func TestEndlessFallTitle(t *testing.T) {
	first := func(int) int { return 0 }
	last := func(n int) int { return n - 1 }

	cases := []struct {
		round int
		want  string
	}{
		{0, "The Granny Did Better"},
		{1, "The Granny Did Better"},
		{5, "The Granny Did Better"},
		{6, "Overrun!"},
		{14, "Overrun!"},
		{15, "A Glorious Fall"},
		{24, "A Glorious Fall"},
		{25, "Legends Fall Too"},
		{100, "Legends Fall Too"},
	}
	for _, c := range cases {
		if got := endlessFallTitle(c.round, first); got != c.want {
			t.Errorf("round %d: got %q, want %q", c.round, got, c.want)
		}
	}

	if got := endlessFallTitle(30, last); got != "Richard Is Sweating" {
		t.Errorf("last title of the top tier: got %q", got)
	}
}

// TestEndlessFallTitlesFit keeps every title within the width of the
// longest of them, The Granny Did Better, which fits an 800 wide screen.
func TestEndlessFallTitlesFit(t *testing.T) {
	const maxWidth = 520
	tf := ui.TextFaceBold(gameOverTitleSize)
	for _, tier := range endlessFallTitles {
		for _, title := range tier.titles {
			if w, _ := text.Measure(title, tf, 0); w > maxWidth {
				t.Errorf("%q is %.0f wide, over %d", title, w, maxWidth)
			}
		}
	}
}
