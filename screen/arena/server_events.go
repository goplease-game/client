package arena

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/tutorial"
	"github.com/goplease-game/client/ws"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/ability"
	"golang.org/x/image/colornames"
)

// handleServerMessage dispatches an incoming server message to the appropriate handler.
func (s *Screen) handleServerMessage(msg ws.InMessage) {
	if dev := config.Get().DevMode; dev.Enabled && dev.LogProtocol {
		fmt.Printf("[arena] received: %v %s\n", msg.Action, msg.Data)
	}

	switch msg.Action {
	case ws.ErrorAction:
		s.endlessSent = false // refused upgrades are chosen again
		s.handleServerError(msg.Data)
	case ws.YouWin, ws.YouLose, ws.OpponentSurrendered, ws.OppDisconnectedAction:
		s.handleGameOver(msg)
	case ws.EscapedAction:
		s.handleEscaped()
	case ws.PlaceUnitAction:
		s.handlePlaceUnit()
	case ws.EndTurnAction:
		s.handleEndTurn()
	case ws.PlayUnitAction:
		s.handlePlayUnit(msg.Data)
	case ws.WaitingForOpponent:
		s.handleWaitingForOpponent()
	case ws.UnitPlacedAction:
		s.handleOpponentUnitPlaced(msg.Data)
	case ws.NewRound:
		s.handleNewRound()
	case ws.UnitMovedAction:
		s.handleUnitMoved(msg.Data)
	case ws.ApplyState:
		s.handleApplyState(msg.Data)
	case ws.ActiveUnitChangedAction:
		s.handleActiveUnitChanged(msg.Data)
	case ws.UseAbility:
		var payload ds.UseAbilityPayload
		err := json.Unmarshal(msg.Data, &payload)
		if err != nil {
			log.Fatal("handleUseAbility unmarshal:", err)
		}
		s.handleUseAbility(payload)
	case ws.GameLogAction:
		s.handleGameLog(msg.Data)
	case ws.EndlessStateAction:
		s.handleEndlessState(msg.Data)
	default:
		fmt.Printf("[arena] unhandled action: %v\n", msg.Action)
	}

	s.markInfoPanelDirty()

	// The upgrades a hero can take follow its stats and who is on the board.
	switch msg.Action {
	case ws.ApplyState, ws.UnitPlacedAction, ws.NewRound:
		s.refreshEndless()
	}
}

// handlePlaceUnit is called when the server enters the unit-placement phase.
// It marks the screen as ready and prompts the player to deploy a unit.
func (s *Screen) handlePlaceUnit() {
	s.ready = true
	s.unitPlacedThisTurn = false
	s.activeUnitID = ""
	s.highlightActiveUnit()
	s.hideAbilityPanel()
	s.setupUnitPanel()

	if len(s.player.Units) == 1 {
		s.setStatus(s.player.Units[0].Name + " is ready to be deployed")
	} else {
		s.setStatus("Deploy a unit to the board")
	}

	s.hideNextAction()
	s.startTurnTimer()
}

func (s *Screen) handleServerError(data json.RawMessage) {
	var msg ds.ErrorResponse
	err := json.Unmarshal(data, &msg)
	if err != nil {
		log.Fatal("handleServerError unmarshal:", err)
	}

	s.autoBattleRefused()
	s.setStatus("ERROR: " + msg.Message)
}

func (s *Screen) handleGameOver(msg ws.InMessage) {
	var stats server.Stats
	err := json.Unmarshal(msg.Data, &stats)
	if err != nil {
		log.Fatal("handleGameOver unmarshal:", err)
	}

	s.matchOver = true
	s.stopTurnTimer()
	if s.OnMatchOver != nil {
		s.OnMatchOver()
	}

	// The player left the match: no results, straight where they went.
	if s.leavingTo != nil {
		s.finishLeaving(s.leavingTo.next)
		return
	}

	switch msg.Action {
	case ws.YouWin, ws.OpponentSurrendered, ws.OppDisconnectedAction:
		if msg.Action == ws.YouWin && s.snapshot.Tutorial.Briefing {
			markTutorialCompleted(s.snapshot.Tutorial.ID)
		}
		var explain string
		switch msg.Action {
		case ws.OpponentSurrendered:
			explain = "Your opponent surrendered"
		case ws.OppDisconnectedAction:
			explain = "Your opponent left the game"
		}
		s.showGameOverOverlay(true, explain, &stats, s.player.ID)
	case ws.YouLose:
		s.showGameOverOverlay(false, "", &stats, s.player.ID)
	}
}

// handleEndTurn is called when the server signals the player may end their turn.
func (s *Screen) handleEndTurn() {
	s.setNextActionLabel("END\nTURN")
	s.enableNextActionBtn()
	s.endTurnBtnPulseActive = true
	s.activeUnitID = ""
	s.highlightActiveUnit()
}

// handlePlayUnit is called when it is a specific unit's turn to act.
// It shows the unit's ability panel, highlights it on the board, and enables the Next button.
func (s *Screen) handlePlayUnit(data json.RawMessage) {
	var payload ds.PlayUnitPayload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		log.Fatal("handlePlayUnit unmarshal:", err)
	}

	unit := s.unitByID(payload.UnitID)
	if unit == nil {
		log.Fatal("handlePlayUnit: unit not found:", payload.UnitID)
		return
	}

	if s.unitPanelIn {
		s.footerRef.RemoveChild(s.unitPanelRef)
		s.unitPanelIn = false
	}

	unit.CurrentAP = unit.BaseAP
	unit.PhantomAPUsedThisTurn = 0
	unit.ItemUsedThisTurn = false
	unit.MovedThisTurn = false

	s.auto.plan = nil // it is another turn
	s.activeUnitID = payload.UnitID
	s.deselectUnit()
	s.highlightActiveUnit()
	s.showAbilityPanel(unit)
	if s.botPlays() {
		s.disableNextActionBtn()
	}
	s.enableNextActionBtn()
	s.updateActiveUnitStatusLabel()

	s.showNextActionBtn()
	s.updateNextActionLabel()

	s.startTurnTimer()
	s.ready = true

	if config.Get().AutoShowInfoPanel {
		s.infoPanelUnit = unit
		s.showInfoPanel(s.buildUnitInfoPanel(unit))
	}

	if s.tutorialOverlay != nil {
		s.tutorialOverlay.Trigger(tutorial.TriggerPlayUnit)
	}
}

// handleWaitingForOpponent is called when the local player is waiting for the opponent.
func (s *Screen) handleWaitingForOpponent() {
	s.activeUnitID = ""
	s.hideAbilityPanel()
	s.hideUnitPanel()
	s.showNextActionHourglass()
	s.setStatus("Waiting for opponent...")
}

// handleOpponentUnitPlaced is called when the opponent places a unit on the board.
// It renders the unit card on the destination cell and adds it to the turn queue.
func (s *Screen) handleOpponentUnitPlaced(data json.RawMessage) {
	var payload ds.PlaceUnitPayload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		log.Fatal("handleOpponentUnitPlaced unmarshal:", err)
	}

	if s.cam != nil {
		s.openCell(payload.Coord)
	}
	cellWidget := s.boardCellWidgets[payload.Coord]
	if cellWidget == nil {
		return
	}

	cellWidget.SetColor(unitEnemyBgColor)
	s.buildBoardCard(cellWidget, payload.Unit)

	u := *payload.Unit
	u.Pos = payload.Coord
	u.IsOpponent = true

	s.board.Cells[payload.Coord].Unit = &u
	s.addUnitToQueue(&u)
	if s.cam != nil {
		s.foeJoined(&u)
		return
	}
	s.playDropFx(&u) // an enemy always drops in from above
}

func (s *Screen) handleNewRound() {
	s.roundNumber++
	s.showNewRoundBanner(s.roundNumber)

	if s.activeUnitID == "" {
		return
	}

	if u := s.unitByID(s.activeUnitID); u != nil {
		s.showAbilityPanel(u)
	}
}

// handleUnitMoved is called when any unit (friendly or opponent) moves on the board.
// It starts the movement animation; finishMove is called when the animation completes.
func (s *Screen) handleUnitMoved(data json.RawMessage) {
	var payload ds.UnitMovedPayload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		log.Fatal("handleUnitMoved unmarshal:", err)
	}

	u := s.unitByID(payload.UnitID)
	if u == nil {
		log.Printf("[warn] handleUnitMoved: unit %s not found", payload.UnitID)
		return
	}

	from := u.Pos
	to := payload.Coord

	if s.selectedUnitID == u.ID {
		s.deselectUnit()
	}

	if w := s.boardCellWidgets[from]; w != nil {
		w.RemoveChildren()
	}

	s.addMoveAnim(s.walkUnitAnim(u, to))
}

// handleApplyState processes a batch of atomic state mutations from the server.
// Each ApplyState is applied sequentially to the target unit.
func (s *Screen) handleApplyState(data json.RawMessage) {
	var payload []ds.ApplyState
	err := json.Unmarshal(data, &payload)
	if err != nil {
		log.Fatal("handleApplyState unmarshal:", err)
	}

	// Apply state data immediately (HP, AP, statuses etc).
	var moveAnims []unitMoveAnimAction
	for _, st := range payload {
		if st.SetPhantomAP != nil {
			s.player.PhantomAP = *st.SetPhantomAP
		}

		target := s.unitByID(st.ToUnitID)
		if target == nil {
			continue
		}
		s.applyStateImmediate(target, st)

		if st.MoveTo != nil {
			moveAnims = append(moveAnims, s.moveUnitAnim(target, *st.MoveTo))
		}
	}

	if len(moveAnims) > 0 {
		s.addMoveAnim(moveAnims...)
	}

	// Visual feedback waits for fx to finish.
	if s.pendingVisuals != nil {
		s.pendingVisuals.applyStates = append(s.pendingVisuals.applyStates, payload...)
		s.pendingVisuals.serverDone = true
		s.tryFlushPendingVisuals(s.pendingVisuals)
		return
	}

	// No pending fx — show visuals immediately.
	for _, st := range payload {
		if target := s.unitByID(st.ToUnitID); target != nil {
			s.applyStateVisuals(target, st)
		}
	}
}

// handleApplyState processes a batch of atomic state mutations from the server.
// Each ApplyState is applied sequentially to the target unit.
func (s *Screen) handleActiveUnitChanged(data json.RawMessage) {
	var payload ds.ActiveUnitChangedPayload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		log.Fatal("handleActiveUnitChanged unmarshal:", err)
	}

	s.activeUnitID = payload.UnitID

	s.deselectUnit()
	if s.activeUnitID != "" {
		s.highlightActiveUnit()
	}

	s.rebuildQueuePanel()
}

func (s *Screen) handleUseAbility(load ds.UseAbilityPayload) {
	unit := s.unitByID(load.UnitID)
	if unit == nil {
		log.Fatalf("handleUseAbility: unit %s not found", load.UnitID)
	}

	pending := &pendingVisuals{}
	s.pendingVisuals = pending

	var fxTarget ds.HexCoord
	if load.Target != nil {
		fxTarget = *load.Target
	}
	s.playAbilityFx(load.AbilityID, unit, fxTarget, func() {
		pending.fxDone = true
		s.tryFlushPendingVisuals(pending)
	})

	ab := ability.ByID(load.AbilityID)
	unit.SetCooldown(ab.ID, unit.CooldownOf(ab))
}

// applyStateImmediate applies data mutations to the unit (no visuals).
// Called as soon as ApplyState arrives from the server.
func (s *Screen) applyStateImmediate(target *ds.Unit, st ds.ApplyState) {
	// --- Absolute values ---
	if st.SetHP != nil {
		target.CurrentHP = *st.SetHP
	}
	if st.SetBaseHP != nil {
		target.BaseHP = *st.SetBaseHP
	}
	if st.SetAP != nil {
		target.CurrentAP = *st.SetAP
		if target.ID == s.activeUnitID && !target.IsOpponent {
			s.showAbilityPanel(target)
			s.updateNextActionLabel()
		}
	}
	if st.SetMP != nil {
		target.CurrentMP = *st.SetMP
		// The move button shows the move points and is off without them.
		if target.ID == s.activeUnitID && !target.IsOpponent {
			s.showAbilityPanel(target)
			s.updateNextActionLabel()
		}
	}
	if st.SetBaseMP != nil {
		target.BaseMP = *st.SetBaseMP
	}
	if st.SetShield != nil {
		target.CurrentShield = *st.SetShield
	}
	if st.SetAtk != nil {
		target.CurrentAtk = *st.SetAtk
	}
	if st.SetCooldown != nil {
		for abID, cd := range *st.SetCooldown {
			target.SetCooldown(abID, cd)
		}
	}
	if st.SetAbility != nil {
		target.SetAbility(*st.SetAbility)
		if target.ID == s.activeUnitID && !target.IsOpponent {
			s.showAbilityPanel(target)
		}
	}

	if st.ItemUsed {
		s.itemUsed(target, st.NextItem)
	}

	// --- Status effects ---
	if st.AddStatus != nil {
		s.addUnitStatus(target, *st.AddStatus, st.AddStatusMeta)
	}
	if st.RemoveStatus != nil {
		s.removeUnitStatus(target, *st.RemoveStatus)
	}

	if st.SetStatusDuration != nil {
		s.updateUnitStatusDuration(target, st.SetStatusDuration)
	}
	for t, value := range st.SetStatusValue {
		if sv, ok := target.Statuses[t]; ok {
			sv.Value = value
			target.Statuses[t] = sv
		}
	}
	for t, gained := range st.SetStatusGained {
		if sv, ok := target.Statuses[t]; ok {
			sv.Gained = gained
			target.Statuses[t] = sv
		}
	}

	// --- Death ---
	if st.IsDead {
		s.killUnit(target)
	}
	if st.RemoveCorpse {
		s.removeCorpse(target)
	}
	if st.Raised {
		s.raiseUnit(target)
	}
}

// applyStateVisuals shows floating text and refreshes board card.
// Called only after fx animation has finished.
func (s *Screen) applyStateVisuals(target *ds.Unit, st ds.ApplyState) {
	if st.IsDead || st.RemoveCorpse {
		return // handled in killUnit / removeCorpse
	}

	if st.ShowText != nil {
		s.showFloatingText(target.Pos, *st.ShowText, colornames.Gold)
	}
	if st.Lesson != "" && st.SetAbility != nil && s.OnLesson != nil {
		s.OnLesson(target.TemplateID, st.Lesson, *st.SetAbility)
	}

	// --- Floating text for delta changes ---
	if st.ChangeHP != nil {
		s.showFloatingStat(target.Pos, *st.ChangeHP, "HP")
	}
	if st.ChangeShield != nil {
		s.showFloatingStat(target.Pos, *st.ChangeShield, "Shield")
	}
	if st.ChangeAtk != nil {
		s.showFloatingStat(target.Pos, *st.ChangeAtk, "ATK")
	}
	if st.ChangeAP != nil {
		s.showFloatingStat(target.Pos, *st.ChangeAP, "AP")
	}
	if st.UseAbility != nil {
		pl := *st.UseAbility
		ab := ability.ByID(pl.AbilityID)
		s.showFloatingText(target.Pos, ab.Name, colornames.Gold)
		s.handleUseAbility(pl)
	}

	if !s.isGoneCorpse(target) {
		s.showUnitOnBoard(target)
	}
	s.rebuildQueuePanel()
	if target.ID == s.activeUnitID {
		s.showAbilityPanel(target)
	}
}

// endTurn ends the turn of the player's acting unit. Does nothing when it
// is not the player's turn.
func (s *Screen) endTurn() {
	u := s.unitByID(s.activeUnitID)
	if !s.ready || u == nil || u.IsOpponent {
		return
	}
	s.stopEndTurnPulse()
	s.disableNextActionBtn()

	if bc := s.boardCellWidget(u); bc != nil {
		bc.RemoveChildren()
		s.buildBoardCard(bc, u)
	}
	s.activeUnitID = ""

	s.setPulseHexTargets(nil)
	s.stopTurnTimer()
	s.sendEndTurn(u.ID)
}

// sendEndTurn asks the server to end unitID's turn.
func (s *Screen) sendEndTurn(unitID string) {
	s.server.Send(ws.OutMessage{Action: ws.EndTurnAction, Data: ds.EndTurnPayload{UnitID: unitID}})
}
