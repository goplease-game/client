package arena

import (
	"fmt"
	stdImg "image"
	"image/color"
	"log"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/client/ws"
	"github.com/goplease-game/game-server/ability/status"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/colornames"
)

// setupUnitPanel builds the hand panel in the footer showing the player's
// undeployed units. No-ops if the panel is already shown or there are no units.
func (s *Screen) setupUnitPanel() {
	if s.unitPanelIn || len(s.player.Units) == 0 {
		return
	}

	s.unitPanelRef = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(unitPanelBgColor)),
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(len(s.player.Units)),
			widget.GridLayoutOpts.Padding(widget.NewInsetsSimple(5)),
			widget.GridLayoutOpts.Spacing(4, 4),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
	)

	for _, u := range s.player.Units {
		card := s.buildUnitCard(&u)
		s.unitPanelRef.AddChild(card)
		s.unitCards[u.ID] = card
	}

	s.footerRef.AddChild(s.unitPanelRef)
	s.unitPanelIn = true
	s.refreshTutorialStep()
}

// buildUnitCard creates a draggable unit card for the hand panel.
// The card shows hover and drag-and-drop behaviour and includes a tooltip.
func (s *Screen) buildUnitCard(u *ds.Unit) *widget.Container {
	dnd := &dndHandler{
		dndUnit:   &dndUnit{unit: u},
		safeCells: s.dropZoneCells,
		canDrag:   func() bool { return s.ready && !s.unitPlacedThisTurn },
		// The deploy reminder stays quiet while the player drags a unit.
		onDragStart: s.onHandDragStart,
		onDragEnd:   s.onHandDragEnd,
	}

	var refs UnitCardRefs
	var card *widget.Container

	card = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(unitCardBgColor)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(unitCardSize, unitCardSize),
			widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
				sfx.Play(unitHoverSound)
				s.hoveredHandCard = card
				card.SetBackgroundImage(image.NewNineSliceColor(unitCardHoverBgColor))
				refs.Icon.Image = refs.HoverIcon
			}),
			widget.WidgetOpts.CursorExitHandler(func(_ *widget.WidgetCursorExitEventArgs) {
				if s.hoveredHandCard == card {
					s.hoveredHandCard = nil
				}
				card.SetBackgroundImage(image.NewNineSliceColor(s.handCardBgColor()))
				refs.Icon.Image = refs.NormIcon
			}),
			widget.WidgetOpts.EnableDragAndDrop(widget.NewDragAndDrop(
				widget.DragAndDropOpts.ContentsCreater(dnd),
				widget.DragAndDropOpts.MinDragStartDistance(10),
				widget.DragAndDropOpts.ContentsOriginVertical(widget.DND_ANCHOR_START),
				widget.DragAndDropOpts.ContentsOriginHorizontal(widget.DND_ANCHOR_START),
				widget.DragAndDropOpts.Offset(stdImg.Point{-5, -5}),
			)),
			widget.WidgetOpts.ToolTip(
				widget.NewToolTip(
					widget.ToolTipOpts.Content(s.buildUnitToolTip(u)),
					widget.ToolTipOpts.Position(widget.TOOLTIP_POS_WIDGET),
					widget.ToolTipOpts.Offset(stdImg.Point{X: 0, Y: -8}),
					widget.ToolTipOpts.AnchorOriginHorizontal(widget.TOOLTIP_ANCHOR_MIDDLE),
					widget.ToolTipOpts.AnchorOriginVertical(widget.TOOLTIP_ANCHOR_START),
					widget.ToolTipOpts.ContentOriginHorizontal(widget.TOOLTIP_ANCHOR_MIDDLE),
					widget.ToolTipOpts.ContentOriginVertical(widget.TOOLTIP_ANCHOR_END),
				),
			),
		),
	)

	refs = buildHandCard(card, u)
	return card
}

// onUnitPlaced is called after a successful drop onto a safe-zone cell.
// It removes the unit from the player's hand, updates the board state,
// adds the unit to the turn queue, and notifies the server.
func (s *Screen) onUnitPlaced(u *ds.Unit, coord ds.HexCoord) {
	sfx.Play(unitPlacedSound)
	s.removeUnitCard(u.ID)

	for i, pu := range s.player.Units {
		if pu.ID == u.ID {
			s.player.Units = append(s.player.Units[:i], s.player.Units[i+1:]...)
			break
		}
	}

	u.Pos.Q = coord.Q
	u.Pos.R = coord.R
	u.IsOpponent = false

	if cell := s.board.Cells[coord]; cell != nil {
		cell.Unit = u
	}

	s.addUnitToQueue(u)

	s.server.Send(ws.OutMessage{
		Action: ws.UnitPlacedAction,
		Data: ds.UnitPlacedPayload{
			TemplateID: u.TemplateID,
			Coord:      coord,
		},
	})
}

// removeUnitCard removes the card for unitID from the hand panel.
// If the panel becomes empty it is also removed from the footer.
func (s *Screen) removeUnitCard(unitID string) {
	card, ok := s.unitCards[unitID]
	if !ok {
		return
	}
	s.unitPanelRef.RemoveChild(card)
	delete(s.unitCards, unitID)

	if len(s.unitCards) == 0 && s.unitPanelIn {
		s.footerRef.RemoveChild(s.unitPanelRef)
		s.unitPanelIn = false
	}
}

// addUnitToQueue appends unit to the turn queue if not already present,
// then rebuilds the queue panel in the header.
func (s *Screen) addUnitToQueue(unit *ds.Unit) {
	for _, u := range s.unitsQueue {
		if u.ID == unit.ID {
			return
		}
	}
	s.unitsQueue = append(s.unitsQueue, unit)
	s.rebuildQueuePanel()
}

// rebuildQueuePanel clears and repopulates the queue panel in the header.
// The queue is displayed newest-first. The panel is hidden when the queue is empty.
func (s *Screen) rebuildQueuePanel() {
	if s.queuePanelRef == nil || s.headerRef == nil {
		return
	}
	s.queuePanelRef.RemoveChildren()

	if len(s.unitsQueue) == 0 {
		if s.queueIn {
			s.headerRef.RemoveChild(s.queuePanelRef)
			s.queueIn = false
		}
		return
	}

	if !s.queueIn {
		s.headerRef.AddChild(s.queuePanelRef)
		s.queueIn = true
	}

	from, to := s.queueWindow()
	scrolls := to-from < len(s.unitsQueue)
	if scrolls {
		s.queuePanelRef.AddChild(s.queueScrollButton("<", from > 0, -1))
	}
	for _, u := range s.unitsQueue[from:to] {
		s.queuePanelRef.AddChild(s.buildQueueCard(u, u.ID == s.activeUnitID))
	}
	if scrolls {
		s.queuePanelRef.AddChild(s.queueScrollButton(">", to < len(s.unitsQueue), 1))
	}
}

const (
	// queueMaxCards is how many cards the queue panel shows at most. A
	// longer queue, as an endless run's, scrolls with the arrows beside it.
	queueMaxCards = 12
	// queueArrowSize is the diameter of an arrow, and queueArrowsW the room
	// the two take, with their spacing.
	queueArrowSize = 32
	queueArrowsW   = 2 * (queueArrowSize + 4)
	// queueCardStep is a card's width with the spacing after it.
	queueCardStep = unitCardSize + 4
)

// queueCapacity returns how many cards the queue panel shows at most: up to
// queueMaxCards, as many as fit between the header's buttons. The panel is
// centred, so it keeps clear of the buttons' width on both sides.
func (s *Screen) queueCapacity() int {
	w := s.screenW
	if w == 0 {
		w = config.Get().WindowW
	}
	ctrlW := 0
	if s.headerControlsRef != nil {
		ctrlW, _ = s.headerControlsRef.PreferredSize()
	}

	room := w - 2*ctrlW - queueArrowsW - 8 //nolint:mnd // the panel's padding
	return max(1, min(queueMaxCards, room/queueCardStep))
}

// queueWindow returns the part of the queue the panel shows, as
// s.unitsQueue[from:to]. When the active unit changes, the window centres
// on it where it can; otherwise it stays where the player scrolled it.
func (s *Screen) queueWindow() (from, to int) {
	n := len(s.unitsQueue)
	size := s.queueCapacity()
	if n <= size {
		s.queueOffset = 0
		return 0, n
	}

	if s.activeUnitID != s.queueCenteredOn {
		s.queueCenteredOn = s.activeUnitID
		for i, u := range s.unitsQueue {
			if u.ID == s.activeUnitID {
				s.queueOffset = i - size/2
				break
			}
		}
	}

	s.queueOffset = max(0, min(s.queueOffset, n-size))

	return s.queueOffset, s.queueOffset + size
}

// queueScrollButton is an arrow beside the queue panel that scrolls the
// queue by step cards; it is disabled at the queue's end.
func (s *Screen) queueScrollButton(label string, enabled bool, step int) *widget.Button {
	btn := ui.RoundButton(label, 20, queueArrowSize, //nolint:mnd
		func(_ *widget.ButtonClickedEventArgs) {
			s.queueOffset += step
			s.rebuildQueuePanel()
		})
	btn.GetWidget().LayoutData = widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}
	btn.GetWidget().Disabled = !enabled

	return btn
}

// buildQueueCard creates a unit card for the turn queue panel in the header.
// The active unit's card is added to pulseWidgets so it pulses.
// Hovering a card also highlights the corresponding hex cell on the board.
func (s *Screen) buildQueueCard(u *ds.Unit, isActive bool) *widget.Container {
	bgColor := unitFriendlyBgColor
	if u.IsOpponent {
		bgColor = unitEnemyBgColor
	}

	restoreColor := bgColor
	var card *widget.Container

	widgetOpts := []widget.WidgetOpt{
		widget.WidgetOpts.MinSize(unitCardSize, unitCardSize),
		widget.WidgetOpts.MouseButtonPressedHandler(func(args *widget.WidgetMouseButtonPressedEventArgs) {
			if args.Button == ebiten.MouseButtonLeft {
				if unit := s.unitByID(u.ID); s.isDetailsTarget(unit) {
					s.showUnitDetails(unit)
				} else if unit != nil {
					s.infoPanelUnit = unit
					s.showInfoPanel(s.buildUnitInfoPanel(unit))
				}
			}
		}),
		widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
			sfx.Play(unitHoverSound)
			card.SetBackgroundImage(image.NewNineSliceColor(unitCardHighlightColor))
			if current := s.unitByID(u.ID); s.standsOnBoard(current) {
				if bc := s.boardCellWidget(current); bc != nil {
					bc.SetColor(unitCardHighlightColor)
				}
			}
		}),
		widget.WidgetOpts.CursorExitHandler(func(_ *widget.WidgetCursorExitEventArgs) {
			card.SetBackgroundImage(image.NewNineSliceColor(restoreColor))
			s.restoreCellColor(s.unitByID(u.ID))
		}),
		widget.WidgetOpts.ToolTip(
			widget.NewToolTip(
				widget.ToolTipOpts.Content(buildStatusTooltip(u)),
				widget.ToolTipOpts.Position(widget.TOOLTIP_POS_WIDGET),
				widget.ToolTipOpts.Offset(stdImg.Point{X: 0, Y: 8}),
				widget.ToolTipOpts.AnchorOriginHorizontal(widget.TOOLTIP_ANCHOR_MIDDLE),
				widget.ToolTipOpts.AnchorOriginVertical(widget.TOOLTIP_ANCHOR_END),
				widget.ToolTipOpts.ContentOriginHorizontal(widget.TOOLTIP_ANCHOR_MIDDLE),
				widget.ToolTipOpts.ContentOriginVertical(widget.TOOLTIP_ANCHOR_START),
			),
		),
	}

	card = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(bgColor)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(widgetOpts...),
	)

	if isActive {
		s.pulseWidgets = append(s.pulseWidgets, card)
	}

	s.buildQueueUnitCard(NewContainerChildAdder(card), u)

	if isActive {
		card.AddChild(s.buildActiveUnitMarker())
	}

	return card
}

// highlightActiveUnit updates board visuals when the active unit changes.
// It restores the previous unit's cell, sets the new active unit,
// starts the pulse on its hex cell, and rebuilds the queue panel.
func (s *Screen) highlightActiveUnit() {
	if s.prevActiveUnitID != "" {
		if prev := s.unitByID(s.prevActiveUnitID); prev != nil && s.standsOnBoard(prev) {
			if bc := s.boardCellWidget(prev); bc != nil {
				bc.SetColor(unitCellColor(prev))
				bc.RemoveChildren()
				s.buildBoardCard(bc, prev)
			}
		}
	}

	s.setPulseTargets(nil)
	s.prevActiveUnitID = s.activeUnitID

	if s.activeUnitID != "" {
		if u := s.unitByID(s.activeUnitID); u != nil {
			if bc := s.boardCellWidget(u); bc != nil {
				s.setPulseHexTargets([]*ui.HexCellWidget{bc})
				bc.RemoveChildren()
				s.buildBoardCard(bc, u)
			}
		}
	}

	s.rebuildQueuePanel()
}

// setPulseTargets replaces the queue card pulse list and resets the tick.
func (s *Screen) setPulseTargets(widgets []*widget.Container) {
	s.pulseWidgets = widgets
	s.pulseTick = 0
}

// setPulseHexTargets replaces the hex cell pulse list and resets the tick.
// Before clearing, it restores each cell's base color so no pulse frame is frozen.
func (s *Screen) setPulseHexTargets(widgets []*ui.HexCellWidget) {
	for _, w := range s.pulseHexWidgets {
		restoreColor := boardCellBgColor
		if cell := s.board.Cells[w.Coord]; cell != nil && cell.Unit != nil {
			restoreColor = unitCellColor(cell.Unit)
		}
		w.SetColor(restoreColor)
	}
	s.pulseHexWidgets = widgets
	s.pulseTick = 0
}

// unitByID finds a unit in the queue or a corpse. Corpses already gone from the
// board are still found, so visuals pending for them have a target.
func (s *Screen) unitByID(id string) *ds.Unit {
	for _, u := range s.unitsQueue {
		if u.ID == id {
			return u
		}
	}

	if u := s.corpses[id]; u != nil {
		return u
	}

	// Corpses restored from a snapshot are only on the board.
	for _, cell := range s.board.Cells {
		if cell != nil && cell.Unit != nil && cell.Unit.IsDead && cell.Unit.ID == id {
			s.addCorpse(cell.Unit)
			return cell.Unit
		}
	}

	return nil
}

func (s *Screen) addCorpse(u *ds.Unit) {
	if s.corpses == nil {
		s.corpses = map[string]*ds.Unit{}
	}
	s.corpses[u.ID] = u
}

// isGoneCorpse reports whether the unit is a corpse already removed from the board.
func (s *Screen) isGoneCorpse(u *ds.Unit) bool {
	return s.goneCorpses[u.ID]
}

// standsOnBoard reports whether u is on the board where it thinks it is.
// A corpse that is gone keeps its last position, which may be another
// unit's cell by now.
func (s *Screen) standsOnBoard(u *ds.Unit) bool {
	if u == nil {
		return false
	}
	cell := s.board.Cells[u.Pos]
	return cell != nil && cell.Unit != nil && cell.Unit.ID == u.ID
}

// restoreCellColor paints the cell u stands on in the color of the unit
// that is on it now, as a highlight leaves it. Does nothing if u is not on
// the board.
func (s *Screen) restoreCellColor(u *ds.Unit) {
	if !s.standsOnBoard(u) {
		return
	}
	if bc := s.boardCellWidget(u); bc != nil {
		bc.SetColor(unitCellColor(u))
	}
}

// unitCellColor returns the board cell background for a cell occupied by u.
func unitCellColor(u *ds.Unit) color.Color {
	switch {
	case u.IsDead:
		return unitKilledBgColor
	case u.IsOpponent:
		return unitEnemyBgColor
	default:
		return unitFriendlyBgColor
	}
}

// unitImage loads the unit's portrait at the specified size.
// Size defaults to 64px if not provided.
func unitImage(u *ds.Unit, sizeOpt ...int) *ebiten.Image {
	size := 64
	if len(sizeOpt) > 0 {
		size = sizeOpt[0]
	}

	return asset.Image(unitImagePath(u), size)
}

// unitImagePath returns the asset path of the unit's portrait. A server
// that predates parties sends no portrait; its units are the default
// heroes, whose template ID picks the picture.
func unitImagePath(u *ds.Unit) string {
	return ui.PortraitPath(u.Portrait, u.TemplateID)
}

// buildUnitToolTip constructs the tooltip content for a unit card,
// including icon, name, description, and a stat row (HP, ATK, Move).
func (s *Screen) buildUnitToolTip(u *ds.Unit) *widget.Container {
	c := buildToolTipBase(unitImage(u, 28), u.Name, "")

	c.AddChild(widget.NewText(
		widget.TextOpts.Text(u.Description, &toolTipTextTF, ttTextColor),
		widget.TextOpts.MaxWidth(350),
	))

	stats := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(12),
		)),
	)
	stats.AddChild(tooltipStatRow("heart.png", fmt.Sprintf("HP: %d", u.CurrentHP), &toolTipTextTF, hpColor))
	stats.AddChild(tooltipStatRow("hit.png", fmt.Sprintf("ATK: %d", u.CurrentAtk), &toolTipTextTF, atkColor))
	stats.AddChild(tooltipStatRow("walk.png", fmt.Sprintf("Move: %d", u.CurrentMP), &toolTipTextTF, mpColor))
	c.AddChild(stats)

	return c
}

// tooltipStatRow returns a horizontal row with a small icon and a coloured label.
// Used inside unit tooltips to display individual stat values.
func tooltipStatRow(iconPath, label string, tf *text.Face, c color.Color) *widget.Container {
	row := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(4),
		)),
	)
	row.AddChild(widget.NewGraphic(
		widget.GraphicOpts.Image(asset.Image(iconPath, 18)),
		widget.GraphicOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
		),
	))
	row.AddChild(widget.NewText(
		widget.TextOpts.Text(label, tf, c),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
		),
	))
	return row
}

func (s *Screen) activeUnitAP() int {
	if u := s.unitByID(s.activeUnitID); u != nil {
		return u.CurrentAP
	}
	return 0
}

// hideUnitOnBoard removes the unit portrait from its board cell visually.
// The unit remains in unitsQueue and board state — only the visual is hidden.
// Does nothing if the cell is another unit's by now.
func (s *Screen) hideUnitOnBoard(unit *ds.Unit) {
	w := s.boardCellWidgets[unit.Pos]

	if w == nil || !s.standsOnBoard(unit) {
		return
	}

	w.SetColor(boardCellBgColor)
	w.RemoveChildren()
}

// showUnitOnBoard redraws the unit portrait on its current board cell.
// Does nothing if the cell is another unit's by now.
func (s *Screen) showUnitOnBoard(unit *ds.Unit) {
	w := s.boardCellWidgets[unit.Pos]
	if w == nil || !s.standsOnBoard(unit) {
		return
	}
	w.RemoveChildren()
	s.buildBoardCard(w, unit)
}

// unitAtCoord returns the unit at the given hex coord, or nil if the cell is empty.
func (s *Screen) unitAtCoord(coord ds.HexCoord) *ds.Unit {
	cell := s.board.Cells[coord]
	if cell == nil || cell.Unit == nil {
		return nil
	}
	return s.unitByID(cell.Unit.ID)
}

// killUnit marks the unit as dead, removes it from the queue,
// and updates the board cell to show the dead overlay.
func (s *Screen) killUnit(u *ds.Unit) {
	u.IsDead = true

	// The server moves the turn on by itself when the acting unit dies.
	if u.ID == s.activeUnitID {
		s.activeUnitID = ""
		s.hideAbilityPanel()
		s.stopTurnTimer()
	}

	// Remove from queue.
	for i, qu := range s.unitsQueue {
		if qu.ID == u.ID {
			s.unitsQueue = append(s.unitsQueue[:i], s.unitsQueue[i+1:]...)
			break
		}
	}

	// The unit stays on the board as a corpse until its HP runs out.
	u.CurrentShield = 0
	u.Statuses = nil
	s.addCorpse(u)

	// Update board cell — replace unit card with the corpse card.
	if w := s.boardCellWidgets[u.Pos]; w != nil && s.standsOnBoard(u) {
		w.RemoveChildren()
		w.SetColor(unitCellColor(u))
		s.buildBoardCard(w, u)
	}

	s.rebuildQueuePanel()
}

// removeCorpse clears the corpse's board cell. The corpse stays in s.corpses
// so visuals still pending for it (floating damage) can find it.
func (s *Screen) removeCorpse(u *ds.Unit) {
	if s.goneCorpses == nil {
		s.goneCorpses = map[string]bool{}
	}
	s.goneCorpses[u.ID] = true

	cell := s.board.Cells[u.Pos]
	if cell == nil || cell.Unit == nil || cell.Unit.ID != u.ID {
		return
	}
	cell.Unit = nil

	if s.infoPanelUnit != nil && s.infoPanelUnit.ID == u.ID {
		s.hideInfoPanel()
	}

	if w := s.boardCellWidgets[u.Pos]; w != nil {
		w.RemoveChildren()
		w.SetColor(boardCellBgColor)
	}
}

// addUnitStatus adds a status effect to the unit and refreshes its board card.
func (s *Screen) addUnitStatus(u *ds.Unit, statusType status.Type, meta map[string]any) {
	st := status.ByType(statusType)
	if st == nil {
		log.Printf("addUnitStatus: unknown status type %s", statusType)
		return
	}
	if u.Statuses == nil {
		u.Statuses = make(map[status.Type]status.Value)
	}

	u.Statuses[statusType] = status.Value{
		Duration: st.Duration,
		Value:    st.InitialValue,
		Status:   st,
		Meta:     meta,
	}

	col := colornames.Gold
	if st.Alignment == status.Negative {
		col = colornames.Red
	}
	s.showFloatingText(u.Pos, "+ "+st.Name, col)

	// s.showUnitOnBoard(u)
}

func (s *Screen) updateUnitStatusDuration(u *ds.Unit, statusDur map[status.Type]int) {
	for st, dur := range statusDur {
		sv, ok := u.Statuses[st]
		if !ok {
			continue
		}

		sv.Duration = dur
		u.Statuses[st] = sv
	}
}

// removeUnitStatus removes a status effect from the unit and refreshes its board card.
func (s *Screen) removeUnitStatus(u *ds.Unit, statusType status.Type) {
	st := status.ByType(statusType)
	if st != nil {
		delete(u.Statuses, statusType)
		s.showFloatingText(u.Pos, "- "+st.Name, colornames.White)
	}
}

// getProvokingUnitID returns the ID of the unit that provoked this unit, or empty string.
func getProvokingUnitID(u *ds.Unit) string {
	us, ok := u.Statuses[status.Provoked]
	if !ok {
		return ""
	}

	provoker, ok := us.Meta["provoker"].(string)
	if !ok {
		return ""
	}

	return provoker
}

// hideUnitPanel removes the unit panel from the footer if it is currently shown.
func (s *Screen) hideUnitPanel() {
	if !s.unitPanelIn || s.unitPanelRef == nil {
		return
	}
	s.footerRef.RemoveChild(s.unitPanelRef)
	s.unitPanelRef = nil
	s.unitPanelIn = false
}

func (s *Screen) buildActiveUnitMarker() *widget.Graphic {
	img := asset.Image("active_unit_marker.png")

	return widget.NewGraphic(
		widget.GraphicOpts.Image(img),
		widget.GraphicOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(21, 15),
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				//VerticalPosition:   widget.AnchorLayoutPositionEnd,
				Padding: &widget.Insets{Top: unitCardSize - 5},
				// Stretch: false,
			}),
		),
	)
}
