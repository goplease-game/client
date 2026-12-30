// Package crawler is the screen of the dungeon crawl adventure: the hero
// walks the levels of the dungeon in real time, looking for the stairs
// down. The dungeon itself is package crawler at the root of the client.
package crawler

import (
	"image"
	"image/color"
	"slices"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/asset"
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
	// stairsBtnGap is how far under the mini-map the button is.
	stairsBtnGap = 9
)

// Hero is a hero who sets out, and the weapon they set out with.
type Hero struct {
	party.Unit

	Weapon dungeon.ItemID
	// Personality is one of dungeon.Personalities, theirs for good.
	Personality dungeon.SkillID

	// own is whether the player set out with them: they never stay behind.
	own bool
	// back is set for one who has been in the party and stayed behind.
	back *dungeon.Companion
}

func (h *Hero) recruit() dungeon.Recruit {
	return dungeon.Recruit{Unit: h.Unit, Weapon: h.Weapon, Personality: h.Personality}
}

func recruits(heroes []Hero) []dungeon.Recruit {
	out := make([]dungeon.Recruit, 0, len(heroes))
	for i := range heroes {
		out = append(out, heroes[i].recruit())
	}

	return out
}

// Screen is the dungeon crawl: the level the hero is on, as far as they
// have seen it, with the hero walking where the player clicks.
type Screen struct {
	run    *dungeon.Run
	heroes []Hero // who the heroes are, by hero
	turns  []turn // what became of them on the way, see tell
	party  []Hero // those who set out
	others []Hero // those who may be met on the way
	// strangers are those of others not met yet, the next to meet first.
	strangers []Hero
	seed      func() int64 // the seed of a new adventure

	// cells holds the level's floor and walls, in drawing order.
	cells   []ds.HexCoord
	reveal  reveal  // fades cells in as the hero first sees them
	pockets pockets // the fog in what they have only seen round
	mini    minimap
	// mapHidden is whether the player has put the mini-map away, and what is under it.
	mapHidden bool
	// leaving are those fading away where they stood, for leavingFor seconds more.
	leaving    []leaver
	leavingFor float64
	dice       *throw // the dice tumbling in the gambler's window; nil if none do
	// lit and dim are the level on screen as if all of it were in sight, and
	// as if none were: see drawGround.
	lit, dim *ebiten.Image

	// bg is the arena's backdrop: it shows wherever the hero has not seen
	// the level, and stays put as the camera moves over it.
	bg backdrop.Backdrop
	// motes drift over the level, under the HUD, as over the arena's board.
	motes      *backdrop.MoteField
	camX, camY float64 // the world point at the middle of the screen
	w, h       int

	hover     ds.HexCoord // the cell under the cursor
	hoverOK   bool        // the cursor is over the level, not the HUD
	foeTip    foeTip
	hoverPath []ds.HexCoord // the walk to hover, while the hero can go there
	pathFrom  []ds.HexCoord // the heroes' cells hoverPath was planned from
	// target is the cell last clicked: holding the button down sends the
	// hero on to each new cell the cursor moves to.
	target ds.HexCoord
	lead   lead
	wind   wind

	// stepAgain is how many seconds are left until the next step down the
	// stairs sounds; 0 when none is to. stepsLeft is how many more are to.
	stepAgain float64
	stepsLeft int

	banner  string  // the level's name, shown large on arrival
	bannerT float64 // seconds the banner still shows

	loot []lootNote // the things found a moment ago

	hud *ebitenui.UI
	bar bar
	// cardsBox holds the heroes' cards and the row of tools under them;
	// cardsShown and toolsShown are what they show.
	cardsBox    *widget.Container
	cardsShown  []heroCardState
	friendShown heroCardState // the card under theirs, empty for none
	toolsShown  []dungeon.ItemID
	drag        cardDrag // the card the player holds
	// stairsBtn, under the mini-map, sends the party back to the stairs down;
	// it shows while they are found and off the screen.
	stairsBtn *widget.Button
	stairsBox *widget.Container // keeps stairsBtn in its place
	greeting  int               // which of greetings the whisperer said last
	reasons   map[string]string // why those to meet on this level are here, once told, by name
	menu      *ebitenui.UI      // the pause, gear or victory window, while open
	gear      *gearView         // the gear window, while open
	paused    bool
	feedback  feedback
	// pending is the battle about to begin, while the camera moves to its
	// board; field is the board of the battle on, which DrawBattle draws
	// the level round, without the fighters while underArena; fought says who
	// the heroes among them are.
	pending    *Battle
	field      dungeon.Battlefield
	fought     []bool // by hero, whether they stood in the battle
	underArena bool
	before     []byte // the adventure as that battle began, see BeforeBattle
	// theft is the chalk being stolen; it is on for a moment.
	theft theft
	// hunted is whether the player has been told that the avenger is there.
	hunted bool

	// unsaved is set once something has happened that is to be saved now; sinceSave is
	// how many seconds ago the adventure was last saved, and walked, whether the party
	// was on the way by the last Update. saveFailed is set while it cannot be saved.
	unsaved    bool
	sinceSave  float64
	walked     bool
	saveFailed bool
	// over is set once the adventure has ended. rejoinBattle is set for one loaded in the
	// middle of a battle, until that begins.
	over         bool
	rejoinBattle bool
	// heardBoss is set once the boss of the level has said what they had to say.
	// afterTalk runs once the talk open is over, if set.
	heardBoss bool
	afterTalk func()

	// begun is set for an adventure begun a moment ago, until its preamble is shown.
	begun bool

	next game.Screen
	// OnExit returns the screen leaving the adventure goes to.
	OnExit func() game.Screen
	// OnFeedback opens the feedback window in gameUI over a screen of the given size, and
	// returns what closes it; onClose runs once it is gone. Without it none is asked for.
	OnFeedback func(gameUI *ebitenui.UI, screenW, screenH int, onClose func()) (closeWindow func())
	// OnSave keeps the adventure so far, written out for LoadScreen, in place of what it
	// was given before; OnForget removes that, once the adventure is over.
	OnSave   func(data []byte) error
	OnForget func()
	// OnRecord keeps what there is to tell of the adventure, once it is over. One the party
	// goes on with after that is told of again.
	OnRecord func(r *Record)
	// OnBattle returns the screen battle b is fought on: the arena, which
	// gives this one back by EndBattle, or by NewAdventure once the party
	// has fallen.
	OnBattle func(b Battle) game.Screen
}

// NewScreen starts an adventure for a party of heroes; others are those who
// may join them on the way. seed gives each
// adventure its dungeon: a new one is asked for each time the player
// starts over.
func NewScreen(heroes, others []Hero, seed func() int64) *Screen {
	s := newScreen(heroes, others, seed)
	s.start()

	return s
}

// newScreen returns a screen with no adventure on it yet.
func newScreen(heroes, others []Hero, seed func() int64) *Screen {
	conf := config.Get()
	s := &Screen{
		party:  heroes,
		others: others,
		seed:   seed,
		bg:     backdrop.RandomOf(backdrop.ArenaScreen, conf.WindowW, conf.WindowH),
		motes:  backdrop.NewMoteField(conf.WindowW, conf.WindowH),
		w:      conf.WindowW,
		h:      conf.WindowH,
	}
	s.hud = s.buildHUD()

	return s
}

// Update walks the hero, follows them with the camera and handles the
// player's clicks.
func (s *Screen) Update(_ *game.Game) (game.Screen, error) { //nolint:gocyclo // a list of what goes on
	if s.next != nil {
		return s.next, nil
	}
	s.bg.Update()
	s.motes.Update()

	if s.begun {
		s.begun = false
		s.showPreamble()
	}
	if s.menu != nil {
		s.menu.Update()
		if s.gear != nil {
			s.gear.handleDrag()
		}
		if s.dice != nil {
			s.dice.update(1 / float64(ebiten.TPS()))
		}
		s.autosave(1 / float64(ebiten.TPS()))
		// A secret bought in it takes the button's place under the mini-map.
		s.updateStairsBtn()
		if s.gear != nil && inpututil.IsKeyJustPressed(ebiten.KeyTab) {
			s.gear.next()
		}
		if s.feedback.close != nil {
			if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
				s.feedback.close()
			}

			return s.nextOr(), nil
		}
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
	if inpututil.IsKeyJustPressed(ebiten.KeyI) || inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		s.openGear(0)
		return s, nil
	}
	if game.KeyJustPressed(config.Get().Keybindings.UseChalk) {
		s.useChalk()
	}
	if game.KeyJustPressed(config.Get().Keybindings.ToggleMinimap) {
		s.toggleMap()
	}
	if game.KeyJustPressed(config.Get().Keybindings.AutoBattle) {
		s.toggleAutoBattle()
	}

	dt := 1 / float64(ebiten.TPS())
	s.fadeLeaving(dt)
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

	if s.rejoinBattle {
		s.rejoinBattle = false
		s.fight()

		return s, nil
	}

	s.handleDrag()
	s.handleMouse()
	hadMap := s.run.HasMap()
	event := s.run.Tick()
	if hadMap && !s.run.HasMap() && event != dungeon.EventDescended {
		s.robbed()
	}
	s.tellHunter()
	s.showFound()
	s.unsaved = s.unsaved || event != dungeon.EventNone
	switch event {
	case dungeon.EventEncounter:
		s.hoverPath = nil
		// The arena rings its bell and shows ROUND 1 once the camera is there.
		s.meetPack()
	case dungeon.EventMet:
		s.meet()
	case dungeon.EventWhisper:
		s.whisper()
	case dungeon.EventCat:
		s.catch()
	case dungeon.EventFarm:
		s.hearFarm(0)
	case dungeon.EventUnlocked:
		s.unlocked()
	case dungeon.EventSecret:
		s.foundSecret()
	case dungeon.EventLocked:
		s.locked()
	case dungeon.EventMerchant:
		s.trade()
	case dungeon.EventSmith:
		s.smith()
	case dungeon.EventTeacher:
		s.teach()
	case dungeon.EventHealer:
		s.heal()
	case dungeon.EventGambler:
		s.gamble()
	case dungeon.EventDescended:
		s.descended()
	case dungeon.EventWon:
		sfx.Play("new_round.ogg")
		s.finish()
		s.showReport("Victory!")
	case dungeon.EventNone:
	}

	s.follow(dt)

	if s.pending == nil {
		s.autosave(dt)
	}

	return s.nextOr(), nil
}

// Draw renders the level, the hero and the HUD.
func (s *Screen) Draw(screen *ebiten.Image) {
	s.bg.Draw(screen)
	s.drawLevel(screen)
	s.motes.Draw(screen)
	s.drawHUD(screen)
	s.drawLoot(screen, lootArea(s.w, s.h))
	if s.mapShown() {
		s.mini.draw(screen, s.heroesWorld(), s.camX, s.camY)
	}
	s.drawSecrets(screen)
	s.drawBarShadow(screen)
	s.hud.Draw(screen)
	s.drawDrag(screen)

	s.takeFeedbackShot(screen)
	if s.menu != nil {
		if s.feedback.close == nil { // the feedback window dims all by itself
			w, h := screen.Bounds().Dx(), screen.Bounds().Dy()
			dimRect(screen, w, h, color.NRGBA{A: 150}) //nolint:mnd
		}
		s.menu.Draw(screen)
		if s.gear != nil {
			s.gear.drawDrag(screen)
		}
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
	s.updateLoot(dt)
	s.updateTheft(dt)
	s.updateFog(dt)
	s.mini.update(s.run, s.partyCells(), s.cells, &s.reveal, dt)
	s.wind.update(s.run, s.partyCells(), s.mini.idle, dt)
	s.updateCards()
	s.updateStairsBtn()
	s.updateBar()
}

// start begins a new adventure on the first level.
func (s *Screen) start() {
	s.heroes = slices.Clone(s.party)
	s.turns = nil
	s.run = dungeon.NewRun(s.seed(), len(s.heroes))
	s.strangers = nil
	for _, n := range dungeon.MeetingOrder(s.run.Seed, len(s.others)) {
		s.strangers = append(s.strangers, s.others[n])
	}
	s.run.SetOut(recruits(s.party), len(s.others))
	for i := range s.heroes {
		s.heroes[i].own = true
	}
	s.drag = cardDrag{}
	s.pending = nil
	s.field = dungeon.Battlefield{}
	s.menu = nil
	s.loot = nil
	s.paused = false
	s.over, s.unsaved, s.rejoinBattle = false, true, false
	s.afterTalk, s.begun = nil, true
	s.enterLevel()
}

// listCells lists the cells of the level to draw: its walls and its floor.
func (s *Screen) listCells() {
	l := s.run.Level
	s.cells = append(s.cells[:0], l.Walls()...)
	for c := range l.Floor {
		s.cells = append(s.cells, c)
	}
}

// descended shows the level the party has just taken the stairs to, their steps sounding.
func (s *Screen) descended() {
	sfx.Play("walk_step.ogg")
	s.stepAgain, s.stepsLeft = stepGap, stairSteps-1
	s.enterLevel()
}

// enterLevel shows the level the hero has just come down to.
func (s *Screen) enterLevel() {
	s.reasons = make(map[string]string)
	s.leaving = nil
	s.heardBoss = false
	s.theft = theft{}
	s.hunted = false
	s.listCells()
	s.hoverPath = nil
	s.camX, s.camY = s.partyWorld()

	s.banner = s.run.Level.Name()
	s.bannerT = bannerTime
	s.updateCards()
	s.stairsBtn.SetText(stairsLabel(s.run.Level))
	s.updateStairsBtn()
	s.updateBar()
}

// nextOr returns the screen a button asked for, or this one.
func (s *Screen) nextOr() game.Screen {
	if s.next != nil {
		return s.next
	}

	return s
}

// handleMouse sends the hero where the player clicks, or holds the
// button: the hero follows the cursor, into the dark too. A right click stops them. The
// mini-map is clicked too, see handleMap.
func (s *Screen) handleMouse() {
	mx, my := ebiten.CursorPosition()
	if s.mapShown() && s.mini.contains(mx, my, s.w, s.h) && !s.drag.held {
		s.hoverOK = false
		s.handleMap(image.Pt(mx, my))

		return
	}
	cell := s.cellAt(float64(mx), float64(my))
	onCat := s.overCat(float64(mx), float64(my))
	if onCat {
		cell, _, _, _ = s.run.Cat()
	}
	s.hoverOK = !s.overHUD(mx, my) && !s.drag.held

	if party := s.partyCells(); cell != s.hover || !slices.Equal(party, s.pathFrom) || s.run.Walking() {
		s.hover = cell
		s.pathFrom = party
		s.hoverPath = nil
		if s.run.CanWalkTo(cell) || s.overSomeone() || s.overDoor() || s.overHiddenWay() {
			s.hoverPath = s.run.PlanPath(cell)
		}
	}

	if !s.hoverOK {
		return
	}
	if _, _, onThing := s.thingUnderCursor(); onThing || s.overSomeone() || s.overHiddenWay() {
		// The HUD resets the cursor every Update, so this has to come after it.
		input.SetCursorShape(input.CURSOR_POINTER)
	}

	switch {
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight):
		s.run.Stop()
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		s.beginLead(cell)
		// The cat runs from under the cursor, and the camera moves a chest from under it: that
		// would lead the party elsewhere.
		s.lead.off = onCat || s.run.ShutChestAt(cell)
		s.send(cell, true)
	case ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && !s.overSomeone() && !s.overDoor() && !s.overHiddenWay():
		s.leadOn(cell, image.Pt(mx, my), inpututil.MouseButtonPressDuration(ebiten.MouseButtonLeft))
	}
}

// stairsOffScreen reports whether the mini-map shows, and the party has found the
// stairs down, and the screen does not show them now.
func (s *Screen) stairsOffScreen() bool {
	exit := s.run.Level.Exit
	if !s.mapShown() || !s.run.OnMap(exit) {
		return false
	}
	x, y := s.cellScreen(exit)

	return x < 0 || y < 0 || x > float64(s.w) || y > float64(s.h)
}

// backToStairs sends the party to the stairs down. On a cleared level they
// are there at once: nothing is left to meet on the way.
func (s *Screen) backToStairs() {
	if !s.run.JumpToStairs() {
		s.run.WalkToStairs()
		return
	}
	sfx.Play("teleport_in.ogg")
	s.hoverPath = nil
	s.camX, s.camY = s.partyWorld()
}

// updateStairsBtn shows the button back to the stairs only while it is of use.
func (s *Screen) updateStairsBtn() {
	v := widget.Visibility_Hide
	if s.stairsOffScreen() {
		v = widget.Visibility_Show
	}

	// The secrets the party knows go between the mini-map and the button.
	_, btnH := s.stairsBtn.PreferredSize()
	h := minimapH + 2*(secretsHeight(len(s.knownSecrets()))+stairsBtnGap+btnH) //nolint:mnd
	btn, box := s.stairsBtn.GetWidget(), s.stairsBox.GetWidget()
	if btn.GetVisibility() != v || box.MinHeight != h {
		btn.SetVisibility(v)
		box.MinHeight = h
		s.hud.Container.RequestRelayout()
	}
}

// overHUD reports whether the cursor is over a HUD button, a hero's card, a tool
// or the mini-map, where a click is not for the level under it.
func (s *Screen) overHUD(mx, my int) bool {
	p := image.Pt(mx, my)
	return p.In(s.bar.box.GetWidget().Rect) ||
		s.overCards(p) ||
		s.mapShown() && s.mini.contains(mx, my, s.w, s.h) ||
		s.stairsOffScreen() && p.In(s.stairsBtn.GetWidget().Rect)
}

// overCards reports whether p is over the heroes' cards or a tool under them. What
// is between and beside the tools is the level.
func (s *Screen) overCards(p image.Point) bool {
	if !p.In(s.cardsBox.GetWidget().Rect) {
		return false
	}
	rows := s.cardsBox.Children()
	tools, ok := rows[len(rows)-1].(*widget.Container)
	if !ok || len(s.toolsShown) == 0 || p.Y < tools.GetWidget().Rect.Min.Y {
		return true
	}

	return slices.ContainsFunc(tools.Children(), func(t widget.PreferredSizeLocateableWidget) bool {
		return p.In(t.GetWidget().Rect)
	})
}

// buildHUD makes what is over the level: the bar of buttons at the bottom right and the
// heroes' cards at the left.
func (s *Screen) buildHUD() *ebitenui.UI {
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout(
		widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(hudPadding)),
	)))
	root.AddChild(s.buildBar())
	s.cardsBox = cardsColumn(0, cardsTop-hudPadding)
	root.AddChild(s.cardsBox)
	root.AddChild(s.buildStairsBtn())

	return &ebitenui.UI{Container: root, DisableDefaultFocus: true} // Tab opens the gear
}

// stairsLabel is what the button back to the exit of level l says; l is nil before there is one.
func stairsLabel(l *dungeon.Level) string {
	if l != nil && l.IsLast() {
		return "Back to the way out"
	}

	return "Back to the stairs"
}

// buildStairsBtn makes the button back to the stairs, as wide as the mini-map
// and right under it, or under the secrets the party knows. It returns the box that keeps it there: as the mini-map
// is, in the middle of the screen's right edge.
func (s *Screen) buildStairsBtn() *widget.Container {
	s.stairsBtn = ui.FlatButton(stairsLabel(nil), 12, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.backToStairs()
	})
	s.stairsBtn.GetWidget().LayoutData = widget.AnchorLayoutData{
		VerticalPosition:  widget.AnchorLayoutPositionEnd,
		StretchHorizontal: true,
	}
	s.stairsBtn.Validate() // it knows its size only then

	s.stairsBox = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(minimapW, 0), // updateStairsBtn sets the height
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionEnd,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
	)
	s.stairsBox.AddChild(s.stairsBtn)

	return s.stairsBox
}

// pause stops the adventure and opens its menu, which looks as the arena's.
func (s *Screen) pause() {
	const size = 16
	s.paused = true
	s.run.Stop()

	dialog := ui.NewDialog("go, please", s.resume)
	add := func(label string, onClick func()) {
		dialog.AddContent(ui.MenuButton(label, size, nil, nil, func(_ *widget.ButtonClickedEventArgs) { onClick() }))
	}
	add("Return to game", s.resume)
	add("Statistics", s.showStats)
	add("End adventure", func() {
		s.finish()
		s.showReport("The adventure is over")
	})
	// It stands out, as in the arena's menu.
	if s.OnFeedback != nil {
		label := ui.InlineIcon(asset.IconMessage) + " Feedback"
		dialog.AddContent(ui.AccentMenuButton(label, size, func(_ *widget.ButtonClickedEventArgs) { s.openFeedback() }))
	}
	add("Save & exit to main screen", s.saveAndLeave)
	s.menu = &ebitenui.UI{Container: dialog.Build()}
}

// resume closes the pause menu, or a talk: whoever has nothing more to offer
// leaves after it.
func (s *Screen) resume() {
	s.paused = false
	s.menu = nil
	s.gear = nil
	s.dice = nil
	s.letGo()
	s.unsaved = true
	if after := s.afterTalk; after != nil {
		s.afterTalk = nil
		after()
	}
}

// portrait returns hero i's portrait.
func (s *Screen) portrait(i int) string {
	if i >= 0 && i < len(s.heroes) {
		return s.heroes[i].Portrait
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
