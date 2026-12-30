package arena

import (
	"fmt"
	"image/color"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ws"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/ability/status"
)

// onAbilityCardClicked is called when the player clicks an ability card.
// Instant abilities fire immediately; others enter targeting mode.
func (s *Screen) onAbilityCardClicked(ab ability.Ability, card *widget.Container, bgColor color.Color) {
	if ab.IsPassive || s.botPlays() {
		return
	}

	// Another ability is already in targeting mode — ignore.
	if s.selectedAbility != nil && s.selectedAbility.ID != ab.ID {
		return
	}

	// Second click on the same ability — cancel targeting mode.
	if s.selectedAbility != nil && s.selectedAbility.ID == ab.ID {
		s.cancelAbilitySelection()
		return
	}

	if ab.Activation == ability.Instant {
		s.sendUseAbility(ab.ID, nil)
		return
	}

	s.clearAbilityHighlight()
	s.highlightAbilityRange(ab)

	s.selectedAbility = &ab
	s.selectedAbilityCard = card
	s.selectedAbilityCardColor = bgColor
	s.selectedAbilityActiveColor = activeAbilityBgColor
	s.setStatus(fmt.Sprintf("Select target to use %s (Press ESC to cancel)", ab.Name))
}

// onCellClickedWithAbility checks if a selected ability can be applied to coord.
// Returns true if the click was consumed by ability activation.
func (s *Screen) onCellClickedWithAbility(coord ds.HexCoord) bool {
	if s.selectedAbility == nil {
		return false
	}

	ab := *s.selectedAbility
	if !s.isValidAbilityTarget(ab, coord) {
		sfx.Play(selectError)
		// Clicked invalid target — cancel ability selection.
		s.cancelAbilitySelection()
		return true
	}

	s.sendUseAbility(ab.ID, &coord)
	s.cancelAbilitySelection()
	return true
}

// forcedTargetID returns the ID of the unit caster must aim ab at: its
// provoker, while the provoker is alive and ab deals direct damage. Empty
// means caster may pick any target, as the server sees it (provokedSH).
func (s *Screen) forcedTargetID(caster *ds.Unit, ab ability.Ability) string {
	if !ab.IsDirectDamage() {
		return ""
	}

	provokerID := getProvokingUnitID(caster)
	if provokerID == "" {
		return ""
	}

	if p := s.unitByID(provokerID); p == nil || p.IsDead {
		return "" // the provoker died or is gone: the provocation is over
	}

	return provokerID
}

// isValidCorpseTarget reports whether caster can use ab on a corpse, friendly or enemy.
// A provoked unit still has to aim its direct damage at the provoker.
func (s *Screen) isValidCorpseTarget(ab ability.Ability, caster *ds.Unit) bool {
	if !ab.TargetsCorpses {
		return false
	}

	return s.forcedTargetID(caster, ab) == ""
}

// isValidAbilityTarget checks whether coord is a valid target for ab.
func (s *Screen) isValidAbilityTarget(ab ability.Ability, coord ds.HexCoord) bool {
	cell := s.board.Cells[coord]
	hasUnit := cell != nil && cell.Unit != nil

	// Haste does not stack.
	if ab.ID.Is(ability.Haste) && hasUnit && cell.Unit.HasStatus(status.Hasted) {
		return false
	}

	// Corpse-only abilities ignore living units and empty cells.
	if ab.TargetMode == ability.TargetCorpses && (!hasUnit || !cell.Unit.IsDead) {
		return false
	}

	return s.isValidTargetFor(ab, coord)
}

// isValidTargetFor checks range and target mode of ab against coord.
func (s *Screen) isValidTargetFor(ab ability.Ability, coord ds.HexCoord) bool {
	caster := s.unitByID(s.activeUnitID)
	if caster == nil {
		return false
	}

	// Must be within range and in sight.
	if ab.Range > 0 && (grid.Distance(caster.Pos, coord) > ab.Range || !s.board.ClearSight(caster.Pos, coord)) {
		return false
	}

	cell, ok := s.board.Cells[coord]
	if !ok || cell == nil {
		return false
	}

	if ab.Activation == ability.SelectAny {
		return true
	}

	u := cell.Unit
	if u == nil {
		return ab.Activation == ability.SelectFreeCell
	}

	if u.IsDead {
		return s.isValidCorpseTarget(ab, caster)
	}

	// Only alive units left in here
	switch ab.TargetMode {
	case ability.TargetSelf:
		return u.ID == caster.ID

	case ability.TargetAllies:
		return u.IsAlly(caster) && u.ID != caster.ID

	case ability.TargetAlliesAndSelf:
		return u.ID == caster.ID || u.IsAlly(caster)

	case ability.TargetEnemies:
		if u.IsEnemy(caster) {
			if forcedID := s.forcedTargetID(caster, ab); forcedID != "" {
				return u.ID == forcedID
			}
			return true
		}
		return false

	case ability.TargetEnemiesAndSelf:
		if u.ID == caster.ID || u.IsEnemy(caster) {
			if forcedID := s.forcedTargetID(caster, ab); forcedID != "" {
				return u.ID == forcedID
			}
			return true
		}
		return false

	case ability.TargetAny:
		return u.ID != caster.ID

	case ability.TargetAnyAndSelf:
		return true
	}

	switch ab.Activation {
	case ability.SelectEnemy:
		if forcedID := s.forcedTargetID(caster, ab); forcedID != "" {
			return u.ID == forcedID
		}
		return u.IsEnemy(caster)
	case ability.SelectAlly:
		return u.IsAlly(caster) && u.ID != caster.ID
	case ability.SelectAllyOrSelf:
		return u.IsAlly(caster)
	case ability.SelectAnyUnit:
		return true
	}

	return false
}

// cancelAbilitySelection clears the selected ability and restores board highlights.
func (s *Screen) cancelAbilitySelection() {
	if s.selectedAbilityCard != nil {
		s.selectedAbilityCard.SetBackgroundImage(
			image.NewNineSliceColor(s.selectedAbilityCardColor),
		)
		s.selectedAbilityCard = nil
		s.selectedAbilityCardColor = nil
		s.selectedAbilityActiveColor = nil
	}

	if s.selectedAbilityIcon != nil && s.selectedAbility != nil {
		s.selectedAbilityIcon.Image = abilityImage(string(s.selectedAbility.ID))
		s.selectedAbilityIcon = nil
	}

	s.selectedAbility = nil
	s.clearAbilityHighlight()
	s.updateActiveUnitStatusLabel()
}

// sendUseAbility sends the UseAbility message to the server.
func (s *Screen) sendUseAbility(abilityID ability.ID, target *ds.HexCoord) {
	u := s.unitByID(s.activeUnitID)
	if u == nil {
		return
	}

	s.server.Send(ws.OutMessage{
		Action: ws.UseAbility,
		Data: ds.UseAbilityPayload{
			UnitID:    s.activeUnitID,
			AbilityID: abilityID,
			Target:    target,
		},
	})

	ab := ability.ByID(abilityID)
	u.SetCooldown(ab.ID, u.CooldownOf(ab))

	if u.CurrentAP > 0 {
		u.CurrentAP--
	} else {
		u.PhantomAPUsedThisTurn++
		s.player.PhantomAP--
	}
	if abilityID.Is(ability.ShadowStep) || abilityID.Is(ability.Translocation) {
		u.MovedThisTurn = true
	}

	s.clearAbilityHighlight()
	s.showAbilityPanel(u)
	s.updateNextActionLabel()
	s.updateActiveUnitStatusLabel()
	s.showUnitOnBoard(u)

	pending := &pendingVisuals{}
	s.pendingVisuals = pending

	var fxTarget ds.HexCoord
	if target != nil {
		fxTarget = *target
	}
	s.playAbilityFx(abilityID, u, fxTarget, func() {
		pending.fxDone = true
		s.tryFlushPendingVisuals(pending)
	})
}
