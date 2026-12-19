package arena

import (
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ws"
)

// sentServer records what the arena sends.
type sentServer struct {
	ws.Client

	sent []ws.OutMessage
}

func (f *sentServer) Send(m ws.OutMessage) { f.sent = append(f.sent, m) }

// END TURN, the button or its key, works on the player's own turn only, and
// once: the button is disabled until the next one.
func TestEndTurnOnlyOnOwnTurn(t *testing.T) {
	own := &ds.Unit{ID: "own"}
	enemy := &ds.Unit{ID: "enemy", IsOpponent: true}

	for _, tc := range []struct {
		name   string
		active string
		want   int
	}{
		{name: "own turn", active: own.ID, want: 1},
		{name: "opponent's turn", active: enemy.ID},
		{name: "nobody's turn"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := &sentServer{}
			s := &Screen{
				server:       server,
				ready:        true,
				unitsQueue:   []*ds.Unit{own, enemy},
				activeUnitID: tc.active,
			}
			s.buildNextActionWidget()
			s.nextActionBtn.Validate() // as the UI does before the first draw
			s.enableNextActionBtn()

			s.endTurn()
			s.endTurn()

			if len(server.sent) != tc.want {
				t.Fatalf("sent %v, want %d messages", server.sent, tc.want)
			}
			if tc.want > 0 && !s.nextActionBtn.GetWidget().Disabled {
				t.Error("the button is still enabled after the turn ended")
			}
		})
	}
}

func TestEndTurnButtonIsDisabledWhileWaiting(t *testing.T) {
	s := &Screen{}
	s.buildNextActionWidget()
	s.nextActionBtn.Validate()
	s.enableNextActionBtn()

	s.showNextActionHourglass()
	if !s.nextActionBtn.GetWidget().Disabled {
		t.Error("the button is enabled on the opponent's turn")
	}
}
