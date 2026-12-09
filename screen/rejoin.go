package screen

import (
	"encoding/json"
	"log"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/google/uuid"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/backdrop"
	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/client/ws"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"golang.org/x/image/colornames"
)

const (
	// rejoinWindow is how long the screen keeps trying: as long as the
	// server waits for a player who dropped the connection.
	rejoinWindow = 60 * time.Second
	// rejoinRetryEvery is the pause between two connection attempts.
	rejoinRetryEvery = 3 * time.Second
)

// RejoinScreen connects to the game server and gets the player back into
// the match their rejoin token is for, or, when abandoning, leaves that
// match (the player loses). It retries while the server would still wait
// for the player.
type RejoinScreen struct {
	ctx     *game.Context
	token   string
	abandon bool

	ui         *ebitenui.UI
	bg         backdrop.Backdrop
	statusLbl  *widget.Text
	nextScreen game.Screen

	started     time.Time
	lastAttempt time.Time
	// sent is set once the rejoin request went out on the current connection.
	sent bool
	// done is set once the screen has nothing left to try.
	done bool
}

// NewRejoinScreen starts getting back into the match of token, or leaving
// it when abandon is set.
func NewRejoinScreen(ctx *game.Context, token string, abandon bool) *RejoinScreen {
	conf := config.Get()
	s := &RejoinScreen{
		ctx:     ctx,
		token:   token,
		abandon: abandon,
		bg:      backdrop.RandomOf(backdrop.MainScreen, conf.WindowW, conf.WindowH),
		started: time.Now(),
	}

	title := "Getting back into the match"
	if abandon {
		title = "Leaving the match"
	}
	panel := ui.NewPanel(title)

	tf := ui.TextFace(20) //nolint:mnd
	s.statusLbl = widget.NewText(
		widget.TextOpts.Text("Connecting to the server…", &tf, colornames.Lightgray),
		widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter),
		widget.TextOpts.MaxWidth(searchContentWidth),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  true,
			}),
			widget.WidgetOpts.MinSize(searchContentWidth, 0),
		),
	)
	panel.AddContent(s.statusLbl)

	panel.CenterControls()
	panel.AddControl(ui.SecondaryButton("Main menu", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.nextScreen = NewMainScreen(ctx)
	}))

	s.ui = &ebitenui.UI{Container: panel.Build()}
	s.connect()

	return s
}

// Update implements game.Screen: it connects, sends the rejoin request and
// waits for the server's answer, connecting again when an attempt fails.
func (s *RejoinScreen) Update(_ *game.Game) (game.Screen, error) {
	s.bg.Update()
	s.ui.Update()

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return NewMainScreen(s.ctx), nil
	}
	if s.nextScreen != nil {
		return s.nextScreen, nil
	}
	if s.done {
		return s, nil
	}

	server := s.ctx.Server.Get()
	switch server.Status() {
	case ws.StatusConnected:
		if !s.sent {
			s.sent = true
			server.Send(ws.OutMessage{
				Action: ws.RejoinMatchAction,
				Data:   ds.RejoinMatchPayload{Token: s.token, Abandon: s.abandon},
			})
		}
	case ws.StatusError, ws.StatusDisconnected:
		switch {
		case time.Since(s.started) > rejoinWindow:
			// The server no longer waits for the player: the match is lost.
			forgetActiveMatch()
			s.finish("Could not reach the server in time. The match is over.")
		case time.Since(s.lastAttempt) > rejoinRetryEvery:
			s.setStatus("No connection to the server, trying again…")
			s.connect()
		}
	case ws.StatusConnecting:
	}

	for {
		select {
		case msg := <-server.Inbox():
			if next := s.handleMessage(msg); next != nil {
				return next, nil
			}
		default:
			return s, nil
		}
	}
}

// Draw implements game.Screen.
func (s *RejoinScreen) Draw(screen *ebiten.Image) {
	s.bg.Draw(screen)
	s.ui.Draw(screen)
}

// Resize implements game.Screen.
func (s *RejoinScreen) Resize(width, height int) {
	s.bg.Resize(width, height)
}

// connect starts a new connection: a client whose connection dropped
// cannot connect again.
func (s *RejoinScreen) connect() {
	s.ctx.Server.Renew()
	s.ctx.Server.Get().Connect(uuid.New().String())
	s.lastAttempt = time.Now()
	s.sent = false
}

// handleMessage reacts to the server's answer and returns the next screen,
// if any.
func (s *RejoinScreen) handleMessage(msg ws.InMessage) game.Screen {
	switch msg.Action {
	case ws.NewGameAction:
		var data ds.NewGamePayload
		err := json.Unmarshal(msg.Data, &data)
		if err != nil || data.Player == nil {
			log.Printf("[rejoin] bad new game: %v", err)
			s.finish("The server sent a broken match. Try again later.")
			return nil
		}
		return NewArenaScreen(s.ctx, onlineSnapshot(data), nil)

	case ws.RejoinFailedAction:
		forgetActiveMatch()
		s.finish("The match has already ended.")

	case ws.YouLose:
		// The answer to leaving the match.
		forgetActiveMatch()
		return NewMainScreen(s.ctx)

	case ws.ErrorAction:
		var e ds.ErrorResponse
		_ = json.Unmarshal(msg.Data, &e)
		log.Printf("[rejoin] server error: %s", e.Message)
		s.finish("Could not get back into the match.")
	}

	return nil
}

// finish shows the final message; only Main menu is left to do.
func (s *RejoinScreen) finish(message string) {
	s.done = true
	s.setStatus(message)
}

// setStatus changes the status message and re-lays the panel out, since a
// longer message may wrap onto more lines.
func (s *RejoinScreen) setStatus(label string) {
	if s.statusLbl.Label == label {
		return
	}
	s.statusLbl.Label = label
	s.ui.Container.RequestRelayout()
}

// forgetActiveMatch drops the saved match once it cannot be rejoined.
func forgetActiveMatch() {
	err := config.ClearActiveMatch()
	if err != nil {
		log.Printf("forget the active match: %v", err)
	}
}
