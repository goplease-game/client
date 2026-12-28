package arena

import (
	"fmt"
	stdimage "image"
	"image/color"
	"math"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/backdrop"
	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/client/ws"
	"github.com/goplease-game/game-server/ability"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/colornames"
)

// Screen is the main arena game screen.
// It owns all game state visible to the local player and orchestrates
// server communication, UI layout, board rendering, and animations.
type Screen struct {
	snapshot   ds.GameSnapshot
	server     ws.Client
	ui         *ebitenui.UI
	bg         backdrop.Backdrop
	menuUI     *ebitenui.UI
	gameOverUI *ebitenui.UI

	tutorialUI      *ebitenui.UI
	tutorialOverlay *TutorialOverlay

	// Game state received from the server.
	roomID             string // todo: arenaID
	board              ds.Board
	player             ds.Player
	opponentName       string
	opponentIsBot      bool
	isMyTurn           bool
	unitsQueue         []*ds.Unit
	corpses            map[string]*ds.Unit // dead units by ID, including ones already gone from the board
	goneCorpses        map[string]bool     // IDs of corpses removed from the board
	activeUnitID       string
	prevActiveUnitID   string
	roundNumber        int
	unitPlacedThisTurn bool
	queueIn            bool
	unitPanelIn        bool

	// Board rendering.
	dropZoneCells    []*DropZoneCell     // safe-zone cells that accept unit drops
	sortedCells      []*ui.HexCellWidget // board cells sorted by (R, Q) for deterministic overlay render order
	boardCellWidgets map[ds.HexCoord]*ui.HexCellWidget
	boardMotes       *backdrop.MoteField

	// UI widget references used for dynamic updates.
	unitCards     map[string]*widget.Container // unitID:widget
	headerRef     *widget.Container
	footerRef     *widget.Container
	queuePanelRef *widget.Container
	// queueOffset is the first queue card the panel shows, and
	// queueCenteredOn the active unit it was last centred on: see queueWindow.
	queueOffset     int
	queueCenteredOn string
	// headerControlsRef holds the header's buttons, which the queue keeps
	// clear of; screenW is the screen's width.
	headerControlsRef *widget.Container
	screenW           int

	// deployIdleTicks counts ticks spent in the deploy phase without the
	// player deploying; deployReminderOn is set while the hand panel blinks
	// because of it. handDragging is set while a unit card is being dragged.
	// deployInput notices the player's input, which restarts the idle count.
	deployIdleTicks  int
	deployReminderOn bool
	handDragging     bool
	deployInput      inputActivity
	// hoveredHandCard is the hand card under the cursor; the deploy reminder
	// leaves its hover colour alone.
	hoveredHandCard *widget.Container
	unitPanelRef  *widget.Container
	statusBarRef  *widget.Container
	nextActionBtn *widget.Button
	statusLabel   *widget.Text
	statusText    string

	// Ability targeting state.
	abilityPanelRef            *widget.Container
	abilityCardsRef            *widget.Container // the ability cards' panel inside abilityPanelRef
	abilityPanelIn             bool
	moveButtonRef              *widget.Container // Move button in the ability panel, nil when hidden
	moveButtonBgColor          color.Color
	abilityHighlightCells      []ds.HexCoord // hex coords currently highlighted for ability range
	selectedAbility            *ability.Ability
	blastCenter                *ds.HexCoord // hovered target of an area ability, nil when none
	selectedAbilityCard        *widget.Container
	selectedAbilityCardColor   color.Color
	selectedAbilityIcon        *widget.Graphic
	selectedAbilityActiveColor color.Color

	// Pulse animation state.
	pulseHexWidgets       []*ui.HexCellWidget // board hex cells that pulse (active unit)
	pulseWidgets          []*widget.Container // other UI widgets that pulse (queue cards, ability card, end turn button)
	pulseTick             float64
	endTurnBtnPulseActive bool

	// Dev panel — only rendered when DevMode.Enabled.
	devPanelRef       *widget.Container
	devPanelBody      *widget.Container
	devLoadList       *widget.Container
	devScenarioList   *widget.Container
	devPanelMinimized bool

	// you can see hex coords by holding Alt
	showCellCoordinates bool

	// Movement and selection state.
	selectedUnitID    string        // unit currently selected for movement; empty means none
	reachableCells    []ds.HexCoord // precomputed reachable positions for selectedUnitID
	moveHoverCell     *ds.HexCoord  // reachable cell under the cursor, nil when none
	moveHoverPath     []ds.HexCoord // the way the unit would go to moveHoverCell
	unitMoveAnimQueue [][]unitMoveAnimAction

	activeFxAnims []*ActiveFxAnim

	// teleporting holds the IDs of the units seen on the cell they are
	// teleporting from, see playShadowStepFx.
	teleporting map[string]bool
	// delayedActions holds pending actions scheduled to run after a fixed number of frames.
	delayedActions []delayedAction

	// ready is set to true when the server responds with phase unit_placement,
	// meaning the match has started and the local player may interact.
	ready bool

	// firstDrawn is set after the first Draw call so that ready_to_play
	// is sent to the server exactly once, after the UI is fully rendered.
	firstDrawn bool

	// nextScreen is set when a screen transition should occur on the next Update.
	nextScreen game.Screen

	// roundBanner holds the state of the round announcement overlay.
	// nil when no banner is active.
	roundBanner *newRoundBannerState
	// pendingRoundBanner is the round whose banner waits for the briefing to
	// close; 0 when none waits.
	pendingRoundBanner int

	// timerBar holds the state of the turn timer progress bar.
	// nil when no timer is active.
	timerBar        *timerBarState
	turnTimeSeconds int // 0 = timer disabled

	// presence tracks the player's activity reports and connection.
	presence presence

	floatingTexts  []*floatingText
	pendingVisuals *pendingVisuals
	// autoEndTurnTicks counts the ticks the active unit has stood with
	// nothing left to do; see autoEndTurn.
	autoEndTurnTicks int
	// auto plays for the player while it is on.
	auto autoBattle
	// pendingDrawOps holds draw operations queued by ProgramFx to be executed in Draw.
	pendingDrawOps []pendingDrawOp

	menuOverlayRef  *widget.Container
	menuVisible     bool
	gameOverVisible bool
	// surrendered is set once the player surrendered from the menu: their
	// loss breaks no scenario objective.
	surrendered bool
	// exitGame closes the game on the next Update, from the menu's Exit game.
	exitGame bool
	// matchOver is set once the server ended the match.
	matchOver bool
	// leavingTo is set while a match the player left waits for the
	// server to confirm the surrender.
	leavingTo *leaving

	maxPhantomAPPerUnitPerTurn int

	OnExitScreen    func() game.Screen
	OnRestartScreen func() game.Screen
	// OnChallengesScreen returns the Challenges screen, for a challenge the
	// player started there: the game menu then offers to go back to it. nil
	// in any other game.
	OnChallengesScreen func() game.Screen
	// OnContinueScreen returns where a battle won goes on: a battle of an
	// adventure, which goes back to it at once, with no results to show.
	// nil in any other game. RestartText then names what OnRestartScreen
	// does, in the game menu and once the battle is lost.
	OnContinueScreen func() game.Screen
	// OnRestartBattle, if set, returns the screen a battle of an adventure
	// begins anew on, as it began: the game menu offers it.
	OnRestartBattle func() game.Screen
	// Escaped is set once the party has got away from a battle of an
	// adventure: it goes on with OnContinueScreen too, though nobody has won.
	Escaped     bool
	RestartText string
	// DefeatResults, if set, returns what a battle lost shows in place of the
	// scenario's results.
	DefeatResults func() *widget.Container
	// VictoryMusic, if set, is the music file played as a battle of an
	// adventure is won.
	VictoryMusic string
	// Backdrop, if set, draws what the board lies on in place of the
	// arena's backdrop and motes: the dungeon a battle of an adventure is
	// fought in. (x, y) is where on screen the middle of the board's cell
	// 0:0 is, whether the board has that cell or not.
	Backdrop func(screen *ebiten.Image, x, y float64)
	// Overlay, if set, draws over the board and its panels, under the menus.
	// board is where on it the board is, clear of the log and the bars.
	Overlay func(screen *ebiten.Image, board stdimage.Rectangle)
	// OnLesson, if set, tells the player that the player's unit in slot has got
	// better at skill: now is the ability it gives at its new level.
	OnLesson func(slot int, skill string, now ability.ID)

	// CellShown, if set, tells whether cell c of an open board is in sight:
	// the arena draws nothing on a cell out of it, as nothing is seen in the
	// dark of a dungeon.
	CellShown func(c ds.HexCoord) bool
	// CellWalkable, if set, tells whether the player's units may walk over
	// cell c of an open board: one the party does not see they may not.
	CellWalkable func(c ds.HexCoord) bool
	// ItemLook gives the picture, at most size pixels, of the item id a unit
	// carries. Without it items have no button.
	ItemLook func(id string, size int) *ebiten.Image

	// cam is where the camera looks over an open board; nil on any other.
	cam *boardCam
	// continueIn counts the ticks down to OnContinueScreen after a battle
	// won; 0 while none is.
	continueIn int
	// joinedAt is the tick a foe last joined a battle of an adventure on.
	joinedAt int64
	// fadeImg is where drawFading draws what fades out, to fade it as one.
	fadeImg *ebiten.Image

	// OnMatchOver runs when the match ends, however it ended. nil does nothing.
	OnMatchOver func()
	// OnConnectionLost returns the screen to go to when the connection to the
	// server drops during the match, to get back into it. nil stays in the
	// arena and reports the connection lost.
	OnConnectionLost func() game.Screen

	// OnShowUnitDetails opens the details window of unit u in gameUI over a
	// screen of the given size and returns a func that closes it. onClose
	// runs once the window is gone, however it was closed. nil leaves the
	// arena without details windows.
	OnShowUnitDetails func(u *ds.Unit, gameUI *ebitenui.UI, screenW, screenH int, onClose func()) (closeWindow func())

	// OnFeedback opens the feedback window in gameUI over a screen of the
	// given size and returns a func that closes it; onClose runs once it is
	// gone. nil leaves the game menu without the Feedback button.
	OnFeedback func(gameUI *ebitenui.UI, screenW, screenH int, onClose func()) (closeWindow func())

	// detailsUI holds the unit details window or the feedback window, above
	// everything else.
	detailsUI *ebitenui.UI
	// closeUnitDetails closes the open details or feedback window; nil
	// while none is open.
	closeUnitDetails func()
	// feedbackOpen is set while the feedback window is up: the player is
	// typing, so no key acts on the game.
	feedbackOpen bool
	// feedbackShot is the game as drawn when the feedback window opened,
	// for the player to send; feedbackShotWanted asks the next draw for it.
	feedbackShot       *ebiten.Image
	feedbackShotWanted bool
	// ignoreClickRelease skips the release of the click that closed the
	// details window, so it does not also act on the board under it.
	ignoreClickRelease bool

	nextActionHourglass *widget.Graphic

	logWindow   *gameLogWindow
	logPanelRef *widget.Container

	// boardContainerRef is the outer container that stretches to fill the space
	// between header and footer.
	boardContainerRef *widget.Container

	// boardWidgetRef is the inner container using HexLayout to position hex
	// cells by axial coordinate. Its Rect gives the actual bounding box of the
	// hex grid (unlike boardContainerRef, which is stretched to fill available
	// space) — used to anchor board-relative visuals like the shadow.
	boardWidgetRef *widget.Container

	leftPanelRef   *widget.Container
	infoPanelRef   *widget.Container
	infoPanelUnit  *ds.Unit
	infoPanelDirty bool

	abilitySlots []abilitySlot

	// endless is where an endless run stands; nil in any other match.
	// endlessBtnRef is its header button, endlessOverlayRef its window
	// while one was opened, see openEndless.
	endless           *ds.EndlessState
	endlessBtnRef     *widget.Container
	endlessOverlayRef *widget.Container
	// endlessPicks are the upgrades the player chose in the window, by hero
	// ID, not sent yet: see applyEndlessUpgrades.
	endlessPicks endlessPicks
	// endlessSent is set from sending the picks until the server answers.
	endlessSent bool
}

// NewScreen constructs a fully initialised arena Screen from a server snapshot.
func NewScreen(snap ds.GameSnapshot, server ws.Client) *Screen {
	conf := config.Get()

	sfx.StopAll()

	s := &Screen{
		snapshot:                   snap,
		server:                     server,
		board:                      snap.Board,
		roomID:                     snap.ArenaID,
		player:                     snap.Player,
		opponentName:               snap.OpponentName,
		opponentIsBot:              snap.OpponentIsBot,
		unitsQueue:                 snap.UnitsQueue,
		activeUnitID:               snap.ActiveUnitID,
		roundNumber:                snap.Round,
		unitCards:                  make(map[string]*widget.Container),
		turnTimeSeconds:            snap.TurnTimeSeconds,
		bg:                         backdrop.RandomOf(backdrop.ArenaScreen, conf.WindowW, conf.WindowH),
		boardMotes:                 backdrop.NewMoteField(conf.WindowW, conf.WindowH),
		maxPhantomAPPerUnitPerTurn: snap.MaxPhantomAPPerUnitPerTurn,
		endless:                    snap.Endless,
	}

	initDropPointAnim()
	initMoveWalkAnim()
	s.setupUI()
	s.setupTutorial()
	s.linkBoardUnits()
	s.restoreBoardVisuals()
	s.rebuildQueuePanel()

	return s
}

// Update processes server messages, handles input, and advances all animations.
// Implements game.Screen.
func (s *Screen) Update(_ *game.Game) (game.Screen, error) {
	keys := config.Get().Keybindings
	// Drain all pending server messages before updating game logic.
	for {
		select {
		case msg := <-s.server.Inbox():
			s.handleServerMessage(msg)
		default:
			goto done
		}
	}
done:
	s.enforceEndlessWindow()

	s.bg.Update()

	tutorialWasVisible := s.tutorialOverlay != nil && s.tutorialOverlay.IsVisible()

	// The tutorial and the game over window go over a unit details window.
	if s.unitDetailsOpen() && (tutorialWasVisible || s.gameOverVisible) {
		s.closeUnitDetails()
	}
	detailsWasOpen := s.unitDetailsOpen()
	// A window in the menu's place takes the clicks: none reaches the board,
	// even the one that closes the window.
	menuWasVisible := s.menuVisible
	inputBlocked := tutorialWasVisible || detailsWasOpen || menuWasVisible

	s.updateDelayedActions()
	s.updateNewRoundBanner()
	s.updateFloatingTexts()

	s.handleBoardClick(inputBlocked)
	s.handleHotkeys(keys, tutorialWasVisible, detailsWasOpen)

	// On an open board the coordinates would give away the cells in the dark.
	s.showCellCoordinates = !s.snapshot.OpenBoard && game.KeyPressed(keys.ShowCoordinates)

	// The target preview repaints the cells around the caster, so it goes
	// before the pulse: the active unit's cell must not lose a pulse frame.
	s.updateBlastPreview()
	s.updateMoveHover()
	s.updatePulse()
	input := s.playerInputThisTick()
	s.updateDeployReminder(input)
	s.updatePresence(input)
	s.updateDropZoneAnim()
	if s.moveHoverCell != nil {
		animMoveWalk.Update()
	}
	s.updateMoveAnimations()
	s.updateFxAnims()

	if s.tutorialOverlay != nil && s.tutorialOverlay.IsVisible() {
		s.tutorialOverlay.UI.Update()
	}

	s.updateUIs(tutorialWasVisible, detailsWasOpen, menuWasVisible)

	if s.infoPanelUnit != nil && s.infoPanelDirty {
		s.showInfoPanel(s.buildUnitInfoPanel(s.infoPanelUnit))
		s.infoPanelDirty = false
	}

	s.boardMotes.Update()
	s.updateCam()
	s.updateContinue()
	s.updateLeaving()

	if s.exitGame {
		return nil, ebiten.Termination
	}
	if s.nextScreen != nil {
		return s.nextScreen, nil
	}

	s.updateTurnTimer()
	s.updateAutoBattle()
	s.autoEndTurn()
	return s, nil
}

// Draw renders the screen. Hex cells are drawn via PostRenderHook inside
// s.ui.Draw so they appear above the UI background but below EbitenUI windows
// (drag cards, tooltips). The movement animation is drawn as the topmost layer.
// Implements game.Screen.
func (s *Screen) Draw(screen *ebiten.Image) {
	if s.Backdrop != nil {
		if x, y, ok := s.boardOrigin(); ok {
			s.Backdrop(screen, x, y)
		}
	} else {
		s.bg.Draw(screen)
	}
	s.ui.Draw(screen)
	if s.Backdrop == nil {
		s.boardMotes.Draw(screen)
	}

	if u := s.unitByID(s.activeUnitID); u != nil {
		if cell, ok := s.boardCellWidgets[u.Pos]; ok && !s.isMoving(u) {
			s.drawAPMarkers(screen, u, cell)
		}
	}

	if s.Overlay != nil {
		s.Overlay(screen, s.boardContainerRef.GetWidget().Rect)
	}

	if s.tutorialOverlay != nil && s.tutorialOverlay.IsVisible() {
		s.drawTutorialBackdrop(screen)
		s.tutorialOverlay.UI.Draw(screen)
	}

	if s.menuVisible {
		s.menuUI.Draw(screen)
	}
	if s.gameOverVisible {
		s.gameOverUI.Draw(screen)
	}

	s.drawActiveFxAnims(s.boardLayer(screen))

	// Movement animation is rendered above everything including EbitenUI windows.
	s.drawMoveAnims(s.boardLayer(screen))

	// Send ready_to_play once after the first complete draw so the server
	// knows the client is ready to receive game events.
	if !s.firstDrawn {
		s.firstDrawn = true
		s.server.Send(ws.OutMessage{Action: ws.ReadyToPlay})

		keys := config.Get().Keybindings
		if keys.ShowGameLog != nil {
			s.appendLogEntry(logMessage{
				Text: fmt.Sprintf("Press <ability>[%s]</ability> to toggle this log", game.KeyName(keys.ShowGameLog)),
			})
		}
		if keys.ShowCoordinates != nil && !s.snapshot.OpenBoard {
			s.appendLogEntry(logMessage{
				Text: fmt.Sprintf("Hold <ability>[%s]</ability> to show cell coordinates", game.KeyName(keys.ShowCoordinates)),
			})
		}

		s.appendLogEntry(logMessage{Text: ""})

		if warning := s.server.GuestWarning(); warning != "" {
			s.appendLogEntry(logMessage{Time: time.Now(), Kind: "system", Text: warning})
		}
	}

	s.drawRoundBanner(screen)
	s.drawFloatingTexts(s.boardLayer(screen))

	for _, d := range s.pendingDrawOps {
		screen.DrawImage(d.img, d.op)
	}
	s.pendingDrawOps = nil

	s.takeFeedbackShot(screen)
	if s.unitDetailsOpen() {
		s.detailsUI.Draw(screen)
	}
}

// Resize updates the backdrop dimensions when the screen or window is resized.
func (s *Screen) Resize(width, height int) {
	s.bg.Resize(width, height)
	s.boardMotes.Resize(width, height)

	// How many queue cards fit follows the width.
	if width != s.screenW {
		s.screenW = width
		s.rebuildQueuePanel()
	}
}

// updatePulse advances the sinusoidal pulse animation for highlighted hex cells
// and queue cards. Early-returns if nothing is currently pulsing.
func (s *Screen) updatePulse() {
	if len(s.pulseHexWidgets) == 0 && len(s.pulseWidgets) == 0 &&
		!s.endTurnBtnPulseActive && s.selectedAbilityCard == nil {
		return
	}

	s.pulseTick += 0.05
	t := s.pulsePhase()
	c := s.pulseColor()

	for _, w := range s.pulseHexWidgets {
		w.SetColor(c)
	}
	for _, w := range s.pulseWidgets {
		w.SetBackgroundImage(image.NewNineSliceColor(c))
	}
	if s.endTurnBtnPulseActive && s.nextActionBtn != nil {
		s.pulseEndTurnBtn(t)
	}

	// Pulse border on the selected ability card.
	if s.selectedAbilityCard != nil {
		borderColor := ui.LerpColor(abilitySelectedPulseColor1, abilitySelectedPulseColor2, t)
		s.selectedAbilityCard.SetBackgroundImage(image.NewBorderedNineSliceColor(
			s.selectedAbilityActiveColor,
			borderColor,
			3,
		))
	}
}

// pulsePhase returns where the pulse is between its two colors, in [0, 1].
func (s *Screen) pulsePhase() float64 {
	return (math.Sin(s.pulseTick) + 1) / 2
}

// pulseColor returns the active unit's background on the current frame.
func (s *Screen) pulseColor() color.Color {
	return ui.LerpColor(unitPulseColor1, unitPulseColor2, s.pulsePhase())
}

// updateDropZoneAnim advances the drop-arrow animation and syncs the current
// frame to all active drop zone cells.
func (s *Screen) updateDropZoneAnim() {
	animDropArrow.Update()
	for _, sc := range s.dropZoneCells {
		if sc.activeGraphic != nil {
			sc.activeGraphic = animDropArrow.CurrentFrame
		}
	}
}

// setupUI builds the full EbitenUI widget tree and registers the PostRenderHook
// that draws hex cells in the correct layer order.
func (s *Screen) setupUI() {
	root := widget.NewContainer(
		// widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(bodyBgColor)).
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)

	s.headerRef = s.createHeader()
	s.footerRef = s.createFooter()
	s.leftPanelRef = s.createLeftPanel()
	board := s.createBoardContainer()
	statusBar := s.createStatusBar()

	root.AddChild(board)
	root.AddChild(s.headerRef)
	root.AddChild(statusBar)
	root.AddChild(s.footerRef)
	root.AddChild(s.leftPanelRef)

	s.setupDevPanel(root)

	if config.Get().ShowGameLog {
		s.toggleGameLog()
	}

	s.ui = &ebitenui.UI{
		Container: root,
		// PostRenderHook is called after the main container renders but before
		// EbitenUI windows (drag card, tooltips), giving us the correct layer order:
		// hex fills → grid → unit portraits → drop zone FX → HUD badges → FX effects.
		PostRenderHook: func(whole *ebiten.Image) {
			// The board, an open one larger than its room, stays out of the bars.
			screen := s.boardLayer(whole)
			vacated := s.vacatedCells()
			s.drawBoard(screen, vacated)

			// the way to the cell the unit would move to, under the portraits.
			s.drawMoveHoverPath(screen)

			// unit portraits — sorted for deterministic overlap at hex borders.
			for _, cell := range s.sortedCells {
				if !vacated[cell.Coord] && !s.hidden(cell.Coord) {
					cell.RenderUnitLayer(screen)
				}
			}
			// drop zone arrow animations.
			for _, sc := range s.dropZoneCells {
				sc.RenderAnim(screen)
			}
			// move icon on the cell the unit would move to.
			s.drawMoveHoverIcon(screen)
			// HUD badges (hp, shield, move indicator).
			for _, cell := range s.sortedCells {
				if !vacated[cell.Coord] && !s.hidden(cell.Coord) {
					cell.RenderHUDLayer(screen)
				}
			}
			// the foes and the fallen fading out after a battle won.
			s.drawFading(screen)
			// FX (damage numbers, attack effects).
			for _, cell := range s.sortedCells {
				if !s.hidden(cell.Coord) {
					cell.RenderFXLayer(screen)
				}
			}

			if s.showCellCoordinates {
				s.drawCellCoordinates(screen)
			}

			// ...
			// Dev panel rendered on top of hex layer.
			if s.devPanelRef != nil {
				s.devPanelRef.Render(whole)
			}
			// Timer bar — rendered above hex layers but below EbitenUI tooltips.
			s.drawTurnTimer(whole)
		},
	}

	s.menuUI = &ebitenui.UI{Container: s.menuOverlayRef}
}

// renderGrid draws the hex grid as a single combined stroke path.
// Using one path avoids double-width edges where adjacent hex strokes overlap.
func (s *Screen) renderGrid(screen *ebiten.Image) {
	var path vector.Path
	for _, cell := range s.boardCellWidgets {
		cell.AppendHexPath(&path)
	}

	var opts vector.DrawPathOptions
	opts.AntiAlias = true
	opts.ColorScale.ScaleWithColor(boardGridColor)
	vector.StrokePath(screen, &path, &vector.StrokeOptions{Width: 1}, &opts)
}

// setStatus updates the status bar label text by recreating the widget to force layout centering.
func (s *Screen) setStatus(text string) {
	s.statusText = text
	s.refreshStatusBar()
}

func (s *Screen) refreshStatusBar() {
	if s.statusBarRef == nil {
		return
	}

	text := s.statusText
	if s.tutorialOverlay != nil && s.tutorialOverlay.IsVisible() {
		text = ""
	}

	// Clear previous text widget to reset cached MinSize dimensions.
	s.statusBarRef.RemoveChildren()

	tf := ui.TextFace(16)
	s.statusLabel = widget.NewText(
		widget.TextOpts.Text(text, &tf, statusBarTextColor),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
	)

	s.statusBarRef.AddChild(s.statusLabel)
}

// updateActiveUnitStatusLabel sets the status bar text based on what the active unit can still do.
func (s *Screen) updateActiveUnitStatusLabel() {
	u := s.unitByID(s.activeUnitID)
	if u == nil {
		return
	}

	if u.Pet && !u.IsOpponent {
		s.setStatus(u.Name + " has a mind of its own")
		return
	}
	if s.auto.on {
		s.setStatus("Auto battle is on")
		return
	}

	canAct := s.unitCanAct(u)

	var moveKey string
	if key := config.Get().Keybindings.Move; key != nil {
		moveKey = " [" + game.KeyName(key) + "] "
	}

	var status string
	switch {
	case u.CanMove() && canAct:
		status = u.Name + " can move " + moveKey + " and use an ability"
	case u.CanMove():
		status = u.Name + " can move" + moveKey
	case canAct:
		status = u.Name + " can use an ability"
	default:
		status = u.Name + " may end turn"
		if key := config.Get().Keybindings.EndTurn; key != nil {
			status += " [" + game.KeyName(key) + "]"
		}
	}

	s.setStatus(status)
}

// takeSnapshot captures the current game state into a GameSnapshot.
// Used before navigating away from the screen so state can be restored.
func (s *Screen) takeSnapshot() ds.GameSnapshot {
	return ds.GameSnapshot{
		ArenaID:       s.roomID,
		Board:         s.board,
		Player:        s.player,
		OpponentName:  s.opponentName,
		OpponentIsBot: s.opponentIsBot,
		UnitsQueue:    s.unitsQueue,
		ActiveUnitID:  s.activeUnitID,
		Round:         s.roundNumber,
		Endless:       s.endless,
	}
}

// restoreSnapshot creates a new Screen from a previously captured snapshot.
func (s *Screen) restoreSnapshot(snap ds.GameSnapshot) game.Screen {
	return NewScreen(snap, s.server)
}

// linkBoardUnits makes board cells point to the same unit objects as the queue.
// A snapshot decodes the board and the queue separately, so without this a unit
// that hasn't moved yet is two objects, and updates to one (death, HP) miss the other.
// Corpses are only on the board, so they keep the board's object.
func (s *Screen) linkBoardUnits() {
	byID := make(map[string]*ds.Unit, len(s.unitsQueue))
	for _, u := range s.unitsQueue {
		byID[u.ID] = u
	}

	for _, cell := range s.board.Cells {
		if cell == nil || cell.Unit == nil {
			continue
		}
		if u := byID[cell.Unit.ID]; u != nil {
			cell.Unit = u
		}
	}
}

// restoreBoardVisuals re-renders unit cards on the board after a snapshot restore.
// Called once during NewScreen before the first Draw.
func (s *Screen) restoreBoardVisuals() {
	for pos, cell := range s.board.Cells {
		if cell == nil || cell.Unit == nil {
			continue
		}

		u := cell.Unit

		w := s.boardCellWidgets[pos]
		if w == nil {
			continue
		}

		bg := unitCellColor(u)

		w.SetColor(bg)
		s.buildBoardCard(w, u)
	}
}

// autoEndTurnDelay is how long a unit with nothing left to do stands
// before its turn ends on its own: long enough to see what it did.
const autoEndTurnDelay = 300 * time.Millisecond

// autoEndTurn ends the player's active unit's turn once it has no MP and
// no AP left, Phantom AP included, and all it set off has played out. It
// waits autoEndTurnDelay first, and never while a tutorial step or the
// game over window is up.
func (s *Screen) autoEndTurn() {
	u := s.unitByID(s.activeUnitID)
	idle := s.ready && u != nil && !u.IsOpponent && !s.gameOverVisible &&
		!u.CanMove() && !s.unitCanAct(u) && !s.animating() &&
		(s.tutorialOverlay == nil || !s.tutorialOverlay.IsVisible())
	if !idle {
		s.autoEndTurnTicks = 0
		return
	}

	s.autoEndTurnTicks++
	if float64(s.autoEndTurnTicks) < autoEndTurnDelay.Seconds()*float64(ebiten.TPS()) {
		return
	}
	s.autoEndTurnTicks = 0
	s.endTurn()
}

// animating tells whether anything is still playing out on the board:
// effects, moves, or effects scheduled to start. It leaves out visuals
// waiting on the server (pendingVisuals): a passive set off by the
// server, Undying Will say, can keep them waiting for a batch that only
// comes once the turn moves on.
func (s *Screen) animating() bool {
	return len(s.unitMoveAnimQueue) > 0 || len(s.activeFxAnims) > 0 || len(s.delayedActions) > 0
}

type pendingDrawOp struct {
	img *ebiten.Image
	op  *ebiten.DrawImageOptions
}

// drawOnTop queues an image to be drawn on top of everything in the next Draw call.
func (s *Screen) drawOnTop(img *ebiten.Image, op *ebiten.DrawImageOptions) {
	s.pendingDrawOps = append(s.pendingDrawOps, pendingDrawOp{img: img, op: op})
}

// cellCoordinatesAlpha keeps the cell coordinates dim, so they don't compete
// with the units and highlights on the board.
const cellCoordinatesAlpha = 0.45

func (s *Screen) drawCellCoordinates(screen *ebiten.Image) {
	for coord, w := range s.boardCellWidgets {
		rect := w.GetWidget().Rect

		centerX := float64(rect.Min.X + rect.Dx()/2)
		centerY := float64(rect.Min.Y + rect.Dy()/2)

		face := ui.TextFace(16)

		op := &text.DrawOptions{}
		op.ColorScale.ScaleWithColor(colornames.Black)
		op.ColorScale.ScaleAlpha(cellCoordinatesAlpha)
		op.GeoM.Translate(centerX-16, centerY-6)

		text.Draw(screen, coord.String(), face, op)
	}
}

// this is what laziness has done to me.
func printD(str string, args ...any) {
	if config.Get().DevMode.Enabled {
		fmt.Printf(str+"\n", args...)
	}
}
