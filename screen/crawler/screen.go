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
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	// cameraFollow is how much of the way to the hero the camera moves each
	// tick: it trails a step behind, which smooths the walk.
	cameraFollow = 0.15
	// stairSteps is how many steps sound as the party goes down the stairs.
	stairSteps = 3
	// stepGap is how many seconds apart the steps down the stairs sound.
	stepGap = 0.28
	// bannerTime is how many seconds the level's name shows on arrival.
	bannerTime = 2.2
	hudPadding = 12
)

// Hero is a hero who sets out, and the weapon they set out with.
type Hero struct {
	party.Unit

	Weapon dungeon.ItemID
}

// Screen is the dungeon crawl: the level the hero is on, as far as they
// have seen it, with the hero walking where the player clicks.
type Screen struct {
	run    *dungeon.Run
	heroes []Hero       // who the heroes are, by hero
	seed   func() int64 // the seed of a new adventure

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

	// stepAgain is how many seconds are left until the next step down the
	// stairs sounds; 0 when none is to. stepsLeft is how many more are to.
	stepAgain float64
	stepsLeft int

	banner  string  // the level's name, shown on arrival
	bannerT float64 // seconds the banner still shows

	hud     *ebitenui.UI
	menuBtn *widget.Button
	gearBtn *widget.Button
	menu    *ebitenui.UI // the pause, gear or victory window, while open
	gear    *gearView    // the gear window, while open
	paused  bool
	// pending is the battle about to begin, while the camera moves to its
	// board; field is the board of the battle on, which DrawBattle draws
	// the level round, without the fighters while underArena; fought says who
	// the heroes among them are.
	pending    *Battle
	field      dungeon.Battlefield
	fought     []bool // by hero, whether they stood in the battle
	underArena bool

	next game.Screen
	// OnExit returns the screen leaving the adventure goes to.
	OnExit func() game.Screen
	// OnBattle returns the screen battle b is fought on: the arena, which
	// gives this one back by EndBattle, or by NewAdventure once the party
	// has fallen.
	OnBattle func(b Battle) game.Screen
}

// NewScreen starts an adventure for a party of heroes. seed gives each
// adventure its dungeon: a new one is asked for each time the player
// starts over.
func NewScreen(heroes []Hero, seed func() int64) *Screen {
	conf := config.Get()
	s := &Screen{
		heroes: heroes,
		seed:   seed,
		bg:     backdrop.RandomOf(backdrop.ArenaScreen, conf.WindowW, conf.WindowH),
		motes:  backdrop.NewMoteField(conf.WindowW, conf.WindowH),
		w:      conf.WindowW,
		h:      conf.WindowH,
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
		if s.paused && (inpututil.IsKeyJustPressed(ebiten.KeyEscape) ||
			s.gear != nil && inpututil.IsKeyJustPressed(ebiten.KeyI)) {
			s.resume()
		}

		return s.nextOr(), nil
	}

	s.hud.Update()
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		s.pause()
		return s, nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyI) {
		s.openGear(0)
		return s, nil
	}

	dt := 1 / float64(ebiten.TPS())
	if s.stepAgain > 0 {
		if s.stepAgain -= dt; s.stepAgain <= 0 {
			s.stepAgain = 0
			sfx.Play("walk_step.ogg")
			if s.stepsLeft--; s.stepsLeft > 0 {
				s.stepAgain = stepGap
			}
		}
	}
	if s.pending != nil {
		if s.panToBattle() {
			s.next = s.OnBattle(*s.pending)
			s.pending = nil
		}

		return s.nextOr(), nil
	}

	s.handleMouse()
	switch s.run.Update(dt) {
	case dungeon.EventEncounter:
		s.hoverPath = nil
		// The arena rings its bell and shows ROUND 1 once the camera is there.
		s.fight()
	case dungeon.EventDescended:
		sfx.Play("walk_step.ogg")
		s.stepAgain, s.stepsLeft = stepGap, stairSteps-1
		s.enterLevel()
	case dungeon.EventWon:
		sfx.Play("new_round.ogg")
		s.showVictory()
	case dungeon.EventNone:
	}

	s.follow(dt)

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

// follow moves the camera on towards the party, and the fog and the
// mini-map with it.
func (s *Screen) follow(dt float64) {
	hx, hy := s.partyWorld()
	s.camX += (hx - s.camX) * cameraFollow
	s.camY += (hy - s.camY) * cameraFollow
	s.bannerT = max(0, s.bannerT-dt)
	s.reveal.update(s.run, dt)
	s.mini.update(s.run, s.partyCells(), s.cells, &s.reveal)
}

// start begins a new adventure on the first level.
func (s *Screen) start() {
	s.run = dungeon.NewRun(s.seed(), len(s.heroes))
	for i, h := range s.heroes {
		s.run.Give(i, h.Weapon)
		s.run.SetStats(i, h.HP, h.ATK, h.MP)
	}
	s.pending = nil
	s.field = dungeon.Battlefield{}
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
	p := image.Pt(mx, my)
	return p.In(s.menuBtn.GetWidget().Rect) || p.In(s.gearBtn.GetWidget().Rect) || s.mini.contains(mx, my, s.w, s.h)
}

// buildHUD makes the buttons over the level: Menu, top right, and Gear, bottom right.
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

	s.gearBtn = ui.SecondaryButton("Gear", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.openGear(0)
	})
	s.gearBtn.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionEnd,
		VerticalPosition:   widget.AnchorLayoutPositionEnd,
	}
	root.AddChild(s.gearBtn)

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
	s.gear = nil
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

// portrait returns hero i's portrait.
func (s *Screen) portrait(i int) string {
	if i >= 0 && i < len(s.heroes) {
		return s.heroes[i].Portrait
	}

	return ""
}

// heroName returns hero i's name.
func (s *Screen) heroName(i int) string {
	if i >= 0 && i < len(s.heroes) {
		return s.heroes[i].Name
	}

	return ""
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
