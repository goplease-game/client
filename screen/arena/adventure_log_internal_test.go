package arena

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/goplease-game/client/scenario"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/api"
	"github.com/goplease-game/game-server/party"
)

// TestAdventureLogLeavesOutOnlineLines checks adventureLogText against what
// the server really writes as a battle starts.
func TestAdventureLogLeavesOutOnlineLines(t *testing.T) {
	fighter := func(name string, q int) scenario.Fighter {
		return scenario.Fighter{Unit: party.Unit{Slot: 1, Name: name, HP: 5, ATK: 1, MP: 2}, HP: 5, At: server.HexCoord{Q: q}}
	}
	sc, _ := scenario.Dungeon([]server.HexCoord{{Q: 0}, {Q: 1}, {Q: 2}}, nil,
		[]scenario.Fighter{fighter("Bas", 0)}, []scenario.Fighter{fighter("Goblin", 2)}, scenario.Around{})
	session := server.NewSessionFromSnapshot(sc.Arena())
	defer session.Close()
	session.Handle(sc.P1.ID, api.ReadyToPlay, nil)
	session.Handle(sc.P2.ID, api.ReadyToPlay, nil)

	begins := false
	for _, m := range session.Log.All() {
		// The client gets the text in JSON, as here.
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		var msg logMessage
		err = json.Unmarshal(data, &msg)
		if err != nil {
			t.Fatal(err)
		}
		text, ok := adventureLogText(msg.Text)
		if ok && (strings.Contains(text, "connected") || strings.Contains(text, "Game started")) {
			t.Errorf("the log still says %q", text)
		}
		begins = begins || text == "Battle begins"
	}
	if !begins {
		t.Error("the log does not say the battle begins")
	}
}
