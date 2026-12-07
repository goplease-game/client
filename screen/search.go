package screen

import (
	"encoding/json"
	"fmt"
	stdImage "image"
	"image/color"
	"log"
	"math/rand/v2"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/google/uuid"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/backdrop"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/client/ws"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"golang.org/x/image/colornames"
)

// UI status labels and animation timing constants for the matchmaking screen.
const (
	ConnectingLabel   = "Connecting..."
	SearchingOppLabel = "Searching for opponent…"
	ConnErrorLabel    = "Connection error. Please try again later."

	fadeDuration = 30
	travelTicks  = 90
	spawnAt      = travelTicks / 2

	// searchContentWidth is the width of the animation strip and the most the
	// status text may take before it wraps, so the panel never has to grow.
	searchContentWidth = 360
)

// searchElapsedColor is light enough to read on the panel's blue background.
var searchElapsedColor = ui.RGBFromHex("D3DEEA")

// searchOppUnitColors is the palette used to tint the unit silhouettes
// animated across the search screen.
var searchOppUnitColors = []color.Color{
	ui.RGBFromHex("B5BAFF"),
	ui.RGBFromHex("AEE2FF"),
	ui.RGBFromHex("7AE2CF"),
	ui.RGBFromHex("FF6060"),
	ui.RGBFromHex("7288AE"),
	ui.RGBFromHex("4BB8FA"),
	ui.RGBFromHex("9FCBAD"),
	ui.RGBFromHex("FFC94D"),
	ui.RGBFromHex("A2CB8B"),
	ui.RGBFromHex("C0E1D2"),
	ui.RGBFromHex("F0FFC2"),
	ui.RGBFromHex("F08D39"),
	ui.RGBFromHex("FAACBF"),
	ui.RGBFromHex("76D2DB"),
}

// unitAnim holds the state of a single unit travelling across the placeholder container.
type unitAnim struct {
	img         *ebiten.Image
	tick        int
	alpha       float32
	x           float64
	startX      float64
	endX        float64
	centerY     float64
	spawnedNext bool
}

// init loads a random tinted unit image and resets all movement state for a new pass.
func (a *unitAnim) init(containerW, containerH float64) {
	keys := asset.Portraits()
	key := keys[rand.IntN(len(keys))]                               //nolint:gosec
	col := searchOppUnitColors[rand.IntN(len(searchOppUnitColors))] //nolint:gosec
	img := asset.TintedImage(asset.PortraitPath(key), col, 64)
	a.img = ebiten.NewImageFromImage(img)
	iw := float64(a.img.Bounds().Dx())
	ih := float64(a.img.Bounds().Dy())

	a.tick = 0
	a.alpha = 0
	a.startX = -iw
	a.endX = containerW
	a.x = a.startX
	a.centerY = (containerH - ih) / 2
	a.spawnedNext = false
}

// update advances the unit by one tick. It returns true when the unit has completed its path.
func (a *unitAnim) update() bool {
	if a.img == nil {
		return true
	}
	a.tick++

	progress := float64(a.tick) / float64(travelTicks)
	a.x = a.startX + (a.endX-a.startX)*progress

	// Fade in while entering and fade out while leaving, so a unit never
	// pops in or out at the edge of the strip.
	fadeStart := travelTicks - fadeDuration
	switch {
	case a.tick < fadeDuration:
		a.alpha = float32(a.tick) / float32(fadeDuration)
	case a.tick >= fadeStart:
		a.alpha = 1 - float32(a.tick-fadeStart)/float32(fadeDuration)
	default:
		a.alpha = 1
	}

	return a.tick >= travelTicks
}

// draw renders the unit offset by containerRect's origin, clipped to
// containerRect: a unit entering or leaving is cut at the strip's edge
// instead of being drawn over the panel border or the backdrop.
func (a *unitAnim) draw(screen *ebiten.Image, containerRect stdImage.Rectangle) {
	if a.img == nil {
		return
	}
	clip, ok := screen.SubImage(containerRect).(*ebiten.Image)
	if !ok {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(a.alpha)
	op.GeoM.Translate(
		float64(containerRect.Min.X)+a.x,
		float64(containerRect.Min.Y)+a.centerY,
	)
	clip.DrawImage(a.img, op)
}

// SearchScreen is the matchmaking screen shown while the client waits for an opponent.
type SearchScreen struct {
	ctx             *game.Context
	serverCl        *ws.ClientProvider
	prevScreen      game.Screen
	ui              *ebitenui.UI
	bg              backdrop.Backdrop
	statusLbl       *widget.Text
	elapsedLbl      *widget.Text
	animPlaceholder *widget.Container
	tick            int
	units           []*unitAnim
	animReady       bool
	// cancelRequested is set by the Cancel button; Update then leaves the
	// screen the same way as Esc.
	cancelRequested bool
}

// NewSearchScreen creates a SearchScreen and initiates a server connection.
func NewSearchScreen(ctx *game.Context, prevScreen *MainScreen) *SearchScreen {
	s := &SearchScreen{
		ctx:        ctx,
		serverCl:   ctx.Server,
		prevScreen: prevScreen,
		bg:         prevScreen.bg,
	}

	s.serverCl.Get().Connect(uuid.New().String())

	panel := ui.NewPanel(SearchingOppLabel)

	// The strip spans the content width; units are drawn clipped to it.
	animPlaceholder := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Stretch: true,
			}),
			widget.WidgetOpts.MinSize(searchContentWidth, 128),
		),
	)

	// The status wraps instead of overflowing the panel when a long message
	// (an error) replaces the short one the panel was laid out with.
	statusTF := ui.TextFace(25)
	statusLbl := widget.NewText(
		widget.TextOpts.Text(ConnectingLabel, &statusTF, colornames.Lightgray),
		widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter),
		widget.TextOpts.MaxWidth(searchContentWidth),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  true,
			}),
		),
	)

	elapsedTF := ui.TextFace(15)
	elapsedLbl := widget.NewText(
		widget.TextOpts.Text("Elapsed: 0s", &elapsedTF, searchElapsedColor),
		widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  true,
			}),
		),
	)

	panel.AddContent(animPlaceholder)
	panel.AddContent(statusLbl)
	panel.AddContent(elapsedLbl)

	panel.CenterControls()
	panel.AddControl(ui.SecondaryButton("Cancel", 14, func(_ *widget.ButtonClickedEventArgs) {
		s.cancelRequested = true
	}))

	s.ui = &ebitenui.UI{Container: panel.Build()}
	s.statusLbl = statusLbl
	s.elapsedLbl = elapsedLbl
	s.animPlaceholder = animPlaceholder
	return s
}

// Update implements game.Screen. It drives the matchmaking loop, unit animation, and input handling.
func (s *SearchScreen) Update(_ *game.Game) (game.Screen, error) {
	s.tick++
	s.bg.Update()
	s.ui.Update()

	if !s.animReady {
		rect := s.animPlaceholder.GetWidget().Rect
		if rect.Dx() > 0 {
			s.animReady = true
			s.spawnUnit()
		}
	} else {
		s.updateUnits()
	}

	s.elapsedLbl.Label = fmt.Sprintf("Elapsed: %ds", s.tick/60)

	server := s.serverCl.Get()

	if server.Status() == ws.StatusConnected && s.statusLbl.Label == ConnectingLabel {
		server.Send(ws.OutMessage{
			Action: ws.NewGameAction,
		})
		s.setStatus(SearchingOppLabel)
	}
	if server.Status() == ws.StatusError {
		s.setStatus(ConnErrorLabel)
	}

	if s.cancelRequested || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if server.Status() == ws.StatusConnected {
			server.Send(ws.OutMessage{
				Action: "cancel_match",
				Data:   nil,
			})
		}

		return s.prevScreen, nil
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

// Draw implements game.Screen. It renders the UI and all active unit animations.
func (s *SearchScreen) Draw(screen *ebiten.Image) {
	s.bg.Draw(screen)
	s.ui.Draw(screen)
	if s.animReady {
		rect := s.animPlaceholder.GetWidget().Rect
		for _, a := range s.units {
			a.draw(screen, rect)
		}
	}
}

// Resize updates the backdrop dimensions when the window is resized.
func (s *SearchScreen) Resize(width, height int) {
	s.bg.Resize(width, height)
}

// setStatus changes the status message and re-lays the panel out, since a
// longer message may wrap onto more lines.
func (s *SearchScreen) setStatus(label string) {
	if s.statusLbl.Label == label {
		return
	}
	s.statusLbl.Label = label
	s.ui.Container.RequestRelayout()
}

// spawnUnit initialises a new unitAnim from the current placeholder bounds and appends it to the active list.
func (s *SearchScreen) spawnUnit() {
	rect := s.animPlaceholder.GetWidget().Rect
	a := &unitAnim{}
	a.init(float64(rect.Dx()), float64(rect.Dy()))
	s.units = append(s.units, a)
}

// updateUnits advances all active units, spawns the next unit when the leading one reaches
// the midpoint, and removes units that have completed their path.
func (s *SearchScreen) updateUnits() {
	var spawned []*unitAnim

	alive := s.units[:0]
	for _, a := range s.units {
		done := a.update()

		if !a.spawnedNext && a.tick >= spawnAt {
			a.spawnedNext = true
			rect := s.animPlaceholder.GetWidget().Rect
			next := &unitAnim{}
			next.init(float64(rect.Dx()), float64(rect.Dy()))
			spawned = append(spawned, next)
		}

		if !done {
			alive = append(alive, a)
		}
	}

	s.units = append(alive, spawned...) //nolint:gocritic
}

// handleMessage dispatches an incoming server message and returns the next screen if a transition is required.
func (s *SearchScreen) handleMessage(msg ws.InMessage) game.Screen {
	fmt.Printf("[search] received: %v\n", msg.Action)
	if msg.Data != nil {
		fmt.Printf("JSON: %s\n", string(msg.Data))
	}

	switch msg.Action {
	case ws.SearchingOppAction:
		s.setStatus(SearchingOppLabel)
	case ws.NewGameAction:
		var data ds.NewGamePayload
		err := json.Unmarshal(msg.Data, &data)
		if err != nil {
			log.Fatalf("new game: failed to unmarshal: %v", err)
		}
		snap := ds.GameSnapshot{
			ArenaID:                    data.ArenaID,
			Board:                      data.Board,
			Player:                     *data.Player,
			OpponentName:               data.Opponent,
			Round:                      1,
			TurnTimeSeconds:            data.TurnTimeSeconds,
			MaxPhantomAPPerUnitPerTurn: data.MaxPhantomAPPerUnitPerTurn,
		}
		return NewArenaScreen(s.ctx, snap, nil)
	case ws.ErrorAction:
		var e ds.ErrorResponse
		_ = json.Unmarshal(msg.Data, &e)
		s.setStatus("Error: " + e.Message)
	}
	return nil
}
