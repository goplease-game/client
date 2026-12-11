package arena_test

import (
	"reflect"
	"testing"
	"time"

	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/screen/arena"
)

// The game log sent with feedback holds the server's lines as they are,
// names and IDs included, but no chat.
func TestGameLog(t *testing.T) {
	at := time.Date(2026, 12, 10, 15, 2, 3, 0, time.UTC)
	got := arena.GameLogOf("me", at,
		arena.LogLine{Kind: "system", Text: `<player id="me">Ann</player> connected`},
		arena.LogLine{Kind: "chat", Text: "my email is ann@example.com"},
		arena.LogLine{Kind: "action", Text: `<player id="bot">Richard</player>: <unit id="u1">Bas</unit> hits`},
	)

	want := []contentclient.GameLogEntry{
		{Time: at, Kind: "system", Text: `<player id="me">Ann</player> connected`},
		{Time: at, Kind: "action", Text: `<player id="bot">Richard</player>: <unit id="u1">Bas</unit> hits`},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("game log =\n%v\nwant\n%v", got, want)
	}
}
