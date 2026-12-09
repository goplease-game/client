package arena_test

import (
	"testing"

	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/client/ws"
	"github.com/hajimehoshi/ebiten/v2"
)

// fakeServer records what the arena sends.
type fakeServer struct{ sent []ws.Action }

func (f *fakeServer) Inbox() <-chan ws.InMessage { return nil }
func (f *fakeServer) Status() ws.ConnStatus     { return ws.StatusConnected }
func (f *fakeServer) Send(m ws.OutMessage)      { f.sent = append(f.sent, m.Action) }
func (f *fakeServer) Connect(string)            {}
func (f *fakeServer) Disconnect()               {}
func (f *fakeServer) GuestWarning() string      { return "" }

// menuScreen is the screen the player goes to.
type menuScreen struct{}

func (menuScreen) Update(*game.Game) (game.Screen, error) { return nil, nil }
func (menuScreen) Draw(*ebiten.Image)                     {}
func (menuScreen) Resize(int, int)                        {}

// Leaving a match still going surrenders it, then goes where the player
// asked once the server confirms: no results screen in between.
func TestLeaveSurrenders(t *testing.T) {
	for _, tc := range []struct {
		name string
		next func() game.Screen
	}{
		{name: "exit to menu", next: func() game.Screen { return menuScreen{} }},
		{name: "exit game"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := &fakeServer{}
			p := arena.NewLeaveProbe(server)

			p.Leave(tc.next)
			p.Leave(tc.next) // clicked twice: surrendered once
			if len(server.sent) != 1 || server.sent[0] != ws.Surrender {
				t.Fatalf("sent %v, want one surrender", server.sent)
			}
			if next, exit := p.Next(); next != nil || exit {
				t.Fatal("left before the server confirmed the surrender")
			}

			p.Answer(ws.YouLose)
			next, exit := p.Next()
			if tc.next == nil {
				if !exit {
					t.Error("the game did not close")
				}
			} else if next == nil || exit {
				t.Errorf("went to %v (exit %v), want the menu", next, exit)
			}
		})
	}
}

// Without the server's answer, as when the connection is gone, the
// player leaves anyway once the wait is over.
func TestLeaveWithoutAnswer(t *testing.T) {
	p := arena.NewLeaveProbe(&fakeServer{})
	p.Leave(func() game.Screen { return menuScreen{} })

	p.Wait()
	if next, _ := p.Next(); next == nil {
		t.Error("the player is stuck in the match")
	}
}

// Leaving a match that is already over sends nothing.
func TestLeaveAfterMatchOver(t *testing.T) {
	server := &fakeServer{}
	p := arena.NewLeaveProbe(server)
	p.Answer(ws.YouWin)

	p.Leave(func() game.Screen { return menuScreen{} })
	if len(server.sent) != 0 {
		t.Errorf("sent %v after the match was over, want nothing", server.sent)
	}
	if next, _ := p.Next(); next == nil {
		t.Error("the player did not leave")
	}
}
