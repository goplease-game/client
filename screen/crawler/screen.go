// Package crawler is the screen of the dungeon crawl adventure: the hero
// walks the levels of the dungeon in real time, looking for the stairs
// down. The dungeon itself is package crawler at the root of the client.
package crawler

import (
	"fmt"
	"image"
	"image/color"
	"slices"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/backdrop"
	"github.com/goplease-game/client/config"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	// cameraFollow is how much of the way to the hero the camera moves each
	// tick: it trails a step behind, which smooths the walk.
	cameraFollow = 0.15
	// bannerTime is how many seconds the level's name shows on arrival.
	bannerTime = 2.2
	hudPadding = 12
)

// Screen is the dungeon crawl: the level the hero is on, as far as they
// have seen it, with the hero walking where the player clicks.
type Screen struct {
	run       *dungeon.Run
	portraits []string     // the heroes' portraits, by hero
	seed      func() int64 // the seed of a new adventure

	// cells holds the level's floor and walls, in drawing order.
	cells  []ds.HexCoord
	reveal reveal // fades cells in as the hero first sees them
	mini   minimap

	// bg is the arena's backdrop: it shows wherever the hero has not seen
	// the level, and stays put as the camera moves over it.
	bg backdrop.Backdrop
	// motes drift over the level, under the HUD, as over the arena's board.
	motes      *backdrop.MoteField
	camX, camY float64 // the world point at the middle of the screen
	w, h       int

	hover     ds.HexCoord   // the cell under the cursor
	hoverOK   bool          // the cursor is over the level, not the HUD
	hoverPath []ds.HexCoord // the walk to hover, while the hero can go there
	pathFrom  []ds.HexCoord // the heroes' cells hoverPath was planned from
	// target is the cell last clicked: holding the button down sends the
	// hero on to each new cell the cursor moves to.
	target ds.HexCoord

	banner  string  // the level's name, shown on arrival
	bannerT float64 // seconds the banner still shows

	hud     *ebitenui.UI
	menuBtn *widget.Button
	menu    *ebitenui.UI // the pause or the victory window, while open
	paused  bool

	next game.Screen
	// OnExit returns the screen leaving the adventure goes to.
	OnExit func() game.Screen
}

// NewScreen starts an adventure for a party of heroes with portraits. seed gives each
// adventure its dungeon: a new one is asked for each time the player
// starts over.
func NewScreen(portraits []string, seed func() int64) *Screen {
	conf := config.Get()
	s := &Screen{
		portraits: portraits,
		seed:      seed,
		bg:        backdrop.RandomOf(backdrop.ArenaScreen, conf.WindowW, conf.WindowH),
		motes:     backdrop.NewMoteField(conf.WindowW, conf.WindowH),
		w:         conf.WindowW,
		h:         conf.WindowH,
	}
	s.hud = s.buildHUD()
	s.start()

	return s
}

// Update walks the hero, follows them with the camera and handles the
// player's clicks.
func (s *Screen) Update(_ *game.Game) (game.Screen, error) {
	if s.next != nil {
		return s.next, nil
	}
	s.bg.Update()
	s.motes.Update()

	if s.menu != nil {
		s.menu.Update()
		if s.paused && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			s.resume()
		}

		return s.nextOr(), nil
	}

	s.hud.Update()
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		s.pause()
		return s, nil
	}

	s.handleMouse()

	dt := 1 / float64(ebiten.TPS())
	switch s.run.Update(dt) {
	case dungeon.EventDescended:
		sfx.Play("swoosh.ogg")
		s.enterLevel()
	case dungeon.EventWon:
		sfx.Play("new_round.ogg")
		s.showVictory()
	case dungeon.EventNone:
	}

	hx, hy := s.partyWorld()
	s.camX += (hx - s.camX) * cameraFollow
	s.camY += (hy - s.camY) * cameraFollow
	s.bannerT = max(0, s.bannerT-dt)
	s.reveal.update(s.run, dt)
	s.mini.update(s.run, s.partyCells(), s.cells, &s.reveal)

	return s.nextOr(), nil
}

// Draw renders the level, the hero and the HUD.
func (s *Screen) Draw(screen *ebiten.Image) {
	s.bg.Draw(screen)
	s.drawLevel(screen)
	s.motes.Draw(screen)
	s.drawHUD(screen)
	s.mini.draw(screen, s.heroesWorld(), s.camX, s.camY)
	s.hud.Draw(screen)

	if s.menu != nil {
		w, h := screen.Bounds().Dx(), screen.Bounds().Dy()
		dimRect(screen, w, h, color.NRGBA{A: 150}) //nolint:mnd
		s.menu.Draw(screen)
	}
}

// Resize keeps the screen's size, for centering the camera, and fits the
// backdrop and the motes to it.
func (s *Screen) Resize(width, height int) {
	s.w, s.h = width, height
	s.bg.Resize(width, height)
	s.motes.Resize(width, height)
}

// start begins a new adventure on the first level.
func (s *Screen) start() {
	s.run = dungeon.NewRun(s.seed())
	s.menu = nil
	s.paused = false
	s.enterLevel()
}

// enterLevel shows the level the hero has just come down to.
func (s *Screen) enterLevel() {
	l := s.run.Level
	s.cells = append(s.cells[:0], l.Walls()...)
	for c := range l.Floor {
		s.cells = append(s.cells, c)
	}
	s.hoverPath = nil
	s.camX, s.camY = s.partyWorld()

	s.banner = fmt.Sprintf("Level %d", l.Depth)
	if l.IsLast() {
		s.banner = fmt.Sprintf("Level %d: the last", l.Depth)
	}
	s.bannerT = bannerTime
}

// nextOr returns the screen a button asked for, or this one.
func (s *Screen) nextOr() game.Screen {
	if s.next != nil {
		return s.next
	}

	return s
}

// handleMouse sends the hero where the player clicks, or holds the
// button: the hero follows the cursor. A right click stops them.
func (s *Screen) handleMouse() {
	mx, my := ebiten.CursorPosition()
	cell := s.cellAt(float64(mx), float64(my))
	s.hoverOK = !s.overHUD(mx, my)

	if party := s.partyCells(); cell != s.hover || !slices.Equal(party, s.pathFrom) || s.run.Walking() {
		s.hover = cell
		s.pathFrom = party
		s.hoverPath = nil
		if s.run.CanWalkTo(cell) {
			s.hoverPath = s.run.PlanPath(cell)
		}
	}

	if !s.hoverOK {
		return
	}

	switch {
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight):
		s.run.Stop()
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && cell != s.target:
		s.target = cell
		s.run.WalkTo(cell)
	}
}

// overHUD reports whether the cursor is over a HUD button or the
// mini-map, where a click does not send the hero.
func (s *Screen) overHUD(mx, my int) bool {
	r := s.menuBtn.GetWidget().Rect
	return image.Pt(mx, my).In(r) || s.mini.contains(mx, my, s.w, s.h)
}

// buildHUD makes the buttons over the level: Menu, top right.
func (s *Screen) buildHUD() *ebitenui.UI {
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout(
		widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(hudPadding)),
	)))
	s.menuBtn = ui.SecondaryButton("Menu", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.pause()
	})
	s.menuBtn.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionEnd,
		VerticalPosition:   widget.AnchorLayoutPositionStart,
	}
	root.AddChild(s.menuBtn)

	return &ebitenui.UI{Container: root}
}

// pause stops the adventure and opens its menu.
func (s *Screen) pause() {
	s.paused = true
	s.run.Stop()

	panel := ui.NewPanel("Paused")
	panel.AddContent(panelText(fmt.Sprintf(
		"Level %d of %d. Leaving the dungeon ends the adventure.", s.run.Depth(), dungeon.MaxDepth)))
	panel.AddControl(
		ui.SecondaryButton("Leave", 16, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			s.leave()
		}),
		ui.PrimaryButton("Resume", 16, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			s.resume()
		}),
	)
	s.menu = &ebitenui.UI{Container: panel.Build()}
}

// resume closes the pause menu.
func (s *Screen) resume() {
	s.paused = false
	s.menu = nil
}

// showVictory opens the window that says the hero got out.
func (s *Screen) showVictory() {
	panel := ui.NewPanel("Victory!")
	panel.AddContent(panelText(fmt.Sprintf(
		"You found the way through all %d levels of the dungeon.", dungeon.MaxDepth)))
	panel.AddControl(
		ui.SecondaryButton("Main menu", 16, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			s.leave()
		}),
		ui.PrimaryButton("New adventure", 16, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			s.start()
		}),
	)
	s.menu = &ebitenui.UI{Container: panel.Build()}
}

// leave goes back to the screen the adventure was started from.
func (s *Screen) leave() {
	if s.OnExit != nil {
		s.next = s.OnExit()
	}
}

// panelText is a line of text for a window's content.
func panelText(str string) *widget.Text {
	face := ui.TextFace(16) //nolint:mnd
	return widget.NewText(widget.TextOpts.Text(str, &face, textColor))
}
