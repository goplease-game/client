package screen

import (
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/scenario"
	"github.com/goplease-game/client/ws"
	"github.com/hajimehoshi/ebiten/v2"
)

// endlessStartTimeout is how long an endless run waits for the game server
// before it is played offline instead.
const endlessStartTimeout = 5 * time.Second

// EndlessStartScreen starts an endless run. A run is played alone; it goes
// through the game server only so that its score counts on the leaderboard
// and cannot be forged. So there is no search: the main menu stays on screen
// while the run starts on the server, and with no server to reach it starts
// offline, on the server built into the client, counted nowhere.
type EndlessStartScreen struct {
	ctx  *game.Context
	main *MainScreen
	// asked is set once the server has been asked for the run.
	asked   bool
	started time.Time
}

// NewEndlessStartScreen connects to the game server to start an endless
// run there, drawing main meanwhile.
func NewEndlessStartScreen(ctx *game.Context, main *MainScreen) *EndlessStartScreen {
	ctx.Server.ConnectFresh(uuid.New().String())

	return &EndlessStartScreen{ctx: ctx, main: main, started: time.Now()}
}

// Update asks the server for the run once connected and opens it once it
// is there; it plays the run offline when the server cannot be reached,
// refuses it or takes too long.
func (s *EndlessStartScreen) Update(_ *game.Game) (game.Screen, error) {
	s.main.bg.Update()

	server := s.ctx.Server.Get()
	switch server.Status() {
	case ws.StatusConnected:
		if !s.asked {
			server.Send(ws.OutMessage{Action: ws.NewEndlessGameAction})
			s.asked = true
		}
	case ws.StatusError:
		return s.offline("no connection"), nil
	case ws.StatusConnecting:
	}

	for {
		select {
		case msg := <-server.Inbox():
			if next := s.handleMessage(msg); next != nil {
				return next, nil
			}
		default:
			if time.Since(s.started) > endlessStartTimeout {
				return s.offline("timed out"), nil
			}
			return s, nil
		}
	}
}

// Draw keeps the main menu on screen while the run starts.
func (s *EndlessStartScreen) Draw(screen *ebiten.Image) {
	s.main.Draw(screen)
}

// Resize resizes the main menu drawn underneath.
func (s *EndlessStartScreen) Resize(width, height int) {
	s.main.Resize(width, height)
}

// handleMessage opens the run the server started, or plays it offline if
// the server refused it; nil for any other message.
func (s *EndlessStartScreen) handleMessage(msg ws.InMessage) game.Screen {
	switch msg.Action {
	case ws.NewGameAction:
		var data ds.NewGamePayload
		err := json.Unmarshal(msg.Data, &data)
		if err != nil {
			return s.offline("bad new game: " + err.Error())
		}
		return NewArenaScreen(s.ctx, onlineSnapshot(data), nil)
	case ws.ErrorAction:
		return s.offline("refused: " + string(msg.Data))
	default:
		return nil
	}
}

// offline plays the run on the server built into the client.
func (s *EndlessStartScreen) offline(why string) game.Screen {
	log.Printf("[endless] playing offline: %s", why)

	return startPractice(s.ctx, practiceGame{scenario: scenario.Endless, lineup: s.ctx.User.Lineup()})
}
