package arena

import (
	"github.com/ebitenui/ebitenui/input"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/config"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// handleBoardClick handles a click on the board. Hex cells are hit tested
// here, as HexCellWidget does its own hit testing. A click that missed every
// cell (e.g. landed on empty board space) while a unit was selected for
// movement cancels the selection, as a click on any other cell does.
func (s *Screen) handleBoardClick(inputBlocked bool) {
	released := inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft)
	if released && s.ignoreClickRelease {
		s.ignoreClickRelease = false
		return
	}
	if inputBlocked || !released {
		return
	}

	mx, my := ebiten.CursorPosition()
	for coord, cell := range s.boardCellWidgets {
		if cell.HitTest(mx, my) {
			s.onCellClicked(coord)
			return
		}
	}

	if s.selectedUnitID != "" {
		u := s.unitByID(s.selectedUnitID)
		s.deselectUnit()
		s.showAbilityPanel(u)
	}
}

// handleHotkeys handles the game's keys. Game hotkeys are ignored while the
// tutorial or a details window is up: the player is reading it, and a stray
// key would act out of their sight. Esc closes a details window.
func (s *Screen) handleHotkeys(keys *config.Keybindings, tutorialWasVisible, detailsWasOpen bool) {
	inputBlocked := tutorialWasVisible || detailsWasOpen

	if !inputBlocked {
		for slot, as := range s.abilitySlots {
			if game.KeyJustPressed(abilityKeyForSlot(slot)) {
				s.activateAbilitySlot(as.ability, as.card, as.bgColor, as.iconGraphic)
				break
			}
		}

		// A right click drops the ability the player is aiming, as Esc does,
		// or the move they are picking a cell for.
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
			switch {
			case s.selectedAbility != nil:
				s.cancelAbilitySelection()
			case s.selectedUnitID != "":
				u := s.unitByID(s.selectedUnitID)
				s.deselectUnit()
				s.showAbilityPanel(u)
			}
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		switch {
		case detailsWasOpen:
			if s.unitDetailsOpen() {
				s.closeUnitDetails()
			}
		case tutorialWasVisible:
			// Esc does nothing under the tutorial.
		case s.selectedAbility != nil:
			s.cancelAbilitySelection()
		default:
			s.toggleGameMenu()
		}
	}

	// The log key is a letter the player may be typing into feedback.
	if !s.feedbackOpen && game.KeyJustPressed(keys.ShowGameLog) {
		s.toggleGameLog()
	}

	if inputBlocked {
		return
	}

	if !s.botPlays() && game.KeyJustPressed(keys.EndTurn) {
		s.endTurn()
	}

	if s.auto.btn != nil && !s.menuVisible && !s.feedbackOpen && game.KeyJustPressed(keys.AutoBattle) {
		s.toggleAutoBattle()
	}

	if game.KeyJustPressed(keys.Move) {
		if u := s.unitByID(s.activeUnitID); u != nil {
			s.onMoveButtonClicked(u)
		}
	}
}

// updateUIs updates the UI that takes the input this tick: the details
// window, or else, unless the tutorial is up, the game over window and the
// arena under it, or the menu (or the window in its place) alone.
func (s *Screen) updateUIs(tutorialWasVisible, detailsWasOpen, menuWasVisible bool) {
	switch {
	case detailsWasOpen:
		// The window takes the input; the arena under it stays as it is.
		s.detailsUI.Update()
		s.ui.Container.RequestRelayout()
	case tutorialWasVisible:
		// s.ui.Update is skipped to block input under the tutorial, but it is
		// also where ebitenui resizes containers whose children changed. Without
		// it a panel filled meanwhile (e.g. the queue getting its last unit as
		// the tutorial opens) keeps its old size, so ask for a fresh layout,
		// which the next Draw applies.
		s.ui.Container.RequestRelayout()
	case menuWasVisible && !s.gameOverVisible:
		// The arena under the menu takes no clicks: the unit cards under an
		// endless window's buttons would answer them too. It still needs a
		// fresh layout for what changed meanwhile, as under the tutorial.
		s.menuUI.Update()
		s.ui.Container.RequestRelayout()
	default:
		if s.gameOverVisible {
			s.gameOverUI.Update()
		}
		s.ui.Update()
		// The dragged unit shows where the pointer is. ebitenui resets the
		// cursor every Update, so this has to come after it.
		if s.handDragging {
			input.SetCursorShape(input.CURSOR_NONE)
		}
	}
}
