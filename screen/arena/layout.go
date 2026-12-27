package arena

import (
	"image/color"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/client/ws"
)

const (
	abilityCardSize = 64 // ability card size in the footer panel
	unitCardSize    = 64 // unit card size in the hand and queue panel
	unitIconSize    = 54 // unit portrait size rendered on the board hex
	moveButtonSize  = 40

	headerH = 80
	statusH = 32
	footerH = 90
)

// createHeader builds the top bar container that holds the unit queue panel.
// The queue panel is stored in s.queuePanelRef for later population.
func (s *Screen) createHeader() *widget.Container {
	h := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(headerBgColor)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{StretchHorizontal: true}),
			widget.WidgetOpts.MinSize(0, headerH),
		),
	)

	bg := ui.NewTiledBackground(
		ui.NoiseBg(),
		headerBgColor,
		nil,
		widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true,
			StretchVertical:   true,
		}),
	)
	h.AddChild(bg)

	s.queuePanelRef = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(unitPanelBgColor)),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(4)),
			widget.RowLayoutOpts.Spacing(4),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
	)

	controls := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(4)),
			widget.RowLayoutOpts.Spacing(4),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionEnd,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
				Padding:            &widget.Insets{Right: 8},
			}),
		),
	)

	hambImage := asset.Image("hamburger-menu.png", 24)
	menuBtn := ui.ImageButton(hambImage, func(_ *widget.ButtonClickedEventArgs) {
		s.toggleGameMenu()
	})

	// A scenario's objectives are a click away for the whole game.
	if len(s.snapshot.Tutorial.Objectives) > 0 {
		bookImage := asset.Icon(asset.IconBook, 24, color.White) //nolint:mnd // as the menu's icon
		controls.AddChild(ui.ImageButton(bookImage, func(_ *widget.ButtonClickedEventArgs) {
			s.openObjectives()
		}))
	}
	if s.endless != nil {
		controls.AddChild(s.createEndlessButton())
	}
	controls.AddChild(menuBtn)
	s.headerControlsRef = controls

	h.AddChild(controls)

	h.AddChild(s.queuePanelRef)
	h.AddChild(menuBtn)

	return h
}

// createFooter builds the bottom bar container with the Next button anchored
// to the right. The ability panel is added dynamically via showAbilityPanel.
func (s *Screen) createFooter() *widget.Container {
	footer := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(footerBgColor)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				VerticalPosition:  widget.AnchorLayoutPositionEnd,
				StretchHorizontal: true,
			}),
			widget.WidgetOpts.MinSize(0, footerH),
		),
	)

	bg := ui.NewTiledBackground(
		asset.Image("footer-bg.png"),
		footerBgColor,
		nil,
		widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true,
			StretchVertical:   true,
		}),
	)
	footer.AddChild(bg)

	actionWidget := s.buildNextActionWidget()
	actionWidget.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionEnd,
		VerticalPosition:   widget.AnchorLayoutPositionCenter,
		Padding:            &widget.Insets{Right: 12},
	}
	footer.AddChild(actionWidget)

	return footer
}

// buildNextActionWidget builds a fixed-size container that holds both the Next
// button and the hourglass graphic. Only one is visible at a time; use
// showNextActionBtn and showNextActionHourglass to switch between them.
func (s *Screen) buildNextActionWidget() *widget.Container {
	const size = 80

	wrapper := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(size, size),
		),
	)

	s.buildNextMoveButton()
	s.nextActionBtn.GetWidget().LayoutData = widget.AnchorLayoutData{
		StretchHorizontal: true,
		StretchVertical:   true,
	}
	wrapper.AddChild(s.nextActionBtn)

	hourglassImg := asset.Image("hourglass.png", size)
	s.nextActionHourglass = widget.NewGraphic(
		widget.GraphicOpts.Image(hourglassImg),
		widget.GraphicOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
	)
	s.nextActionHourglass.GetWidget().SetVisibility(widget.Visibility_Hide)
	wrapper.AddChild(s.nextActionHourglass)

	return wrapper
}

// hideNextAction hides both the Next button and the hourglass graphic.
// Call this during phases where no action widget should be visible,
// such as the unit placement phase.
func (s *Screen) hideNextAction() {
	s.stopEndTurnPulse()
	s.disableNextActionBtn()
	s.nextActionBtn.GetWidget().SetVisibility(widget.Visibility_Hide)
	s.nextActionHourglass.GetWidget().SetVisibility(widget.Visibility_Hide)
}

// createStatusBar builds the thin bar above the footer that shows game
// status text in the middle and the game log button on the left, right
// under the log.
func (s *Screen) createStatusBar() *widget.Container {
	bar := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(statusBarBgColor)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				VerticalPosition:  widget.AnchorLayoutPositionEnd,
				StretchHorizontal: true,
				Padding:           &widget.Insets{Bottom: footerH},
			}),
			widget.WidgetOpts.MinSize(0, statusH),
		),
	)

	// The status text gets a container of its own: refreshStatusBar
	// replaces everything in it, which would take the log button too.
	s.statusBarRef = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				StretchHorizontal: true,
				StretchVertical:   true,
			}),
		),
	)
	bar.AddChild(s.statusBarRef)

	logBtn := ui.FlatButton("LOG", 16, func(_ *widget.ButtonClickedEventArgs) {
		s.toggleGameLog()
	})
	logBtn.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionStart,
		VerticalPosition:   widget.AnchorLayoutPositionStart,
		Padding:            &widget.Insets{Left: 12, Top: 4},
	}
	if !s.snapshot.HideGameLog {
		bar.AddChild(logBtn)
	}

	s.setStatus("Waiting for opponent...")

	return bar
}

// buildNextMoveButton creates the Next/End Turn button and stores it in s.nextActionBtn.
// The button starts disabled and is enabled when it becomes the player's turn.
func (s *Screen) buildNextMoveButton() {
	const size = 80
	tf := ui.TextFace(18)

	btn := widget.NewButton(
		widget.ButtonOpts.Image(&widget.ButtonImage{
			Idle:     endTurnBtnIdle(),
			Hover:    endTurnBtnHover(),
			Pressed:  endTurnBtnPressed(),
			Disabled: endTurnBtnDisabled(),
		}),
		widget.ButtonOpts.Text("Next", &tf, &widget.ButtonTextColor{
			Idle:     color.NRGBA{0xff, 0xff, 0xff, 0xff},
			Disabled: color.NRGBA{0xaa, 0xaa, 0xaa, 0xff},
		}),
		widget.ButtonOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(size, size),
		),
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			if !s.botPlays() {
				s.endTurn()
			}
		}),
	)

	btn.GetWidget().Disabled = true
	s.nextActionBtn = btn
}

// showNextActionBtn switches the action widget to show the Next button,
// hiding the hourglass. Call this when it becomes the player's turn.
func (s *Screen) showNextActionBtn() {
	s.nextActionHourglass.GetWidget().SetVisibility(widget.Visibility_Hide)
	s.nextActionBtn.GetWidget().SetVisibility(widget.Visibility_Show)
}

// showNextActionHourglass switches the action widget to show the hourglass
// graphic, hiding the Next button. Call this while waiting for the opponent.
func (s *Screen) showNextActionHourglass() {
	s.stopEndTurnPulse()
	s.disableNextActionBtn()
	s.nextActionBtn.GetWidget().SetVisibility(widget.Visibility_Hide)
	s.nextActionHourglass.GetWidget().SetVisibility(widget.Visibility_Show)
}

// pulseEndTurnBtn updates the Next button border colour for the current pulse frame.
// t is a normalised value in [0, 1] driven by the pulse sine wave.
func (s *Screen) pulseEndTurnBtn(t float64) {
	borderColor := ui.LerpColor(
		color.RGBA{0x11, 0x55, 0x11, 0xff},
		color.RGBA{0x88, 0xFF, 0x88, 0xff},
		t,
	)
	s.nextActionBtn.Image().Idle = image.NewBorderedNineSliceColor(
		color.NRGBA{0x22, 0x8B, 0x22, 0xff},
		borderColor,
		3,
	)
}

// stopEndTurnPulse cancels the pulse animation and restores the button's idle image.
func (s *Screen) stopEndTurnPulse() {
	s.endTurnBtnPulseActive = false
	s.nextActionBtn.Image().Idle = endTurnBtnIdle()
}

// endTurnBtnIdle returns the default nine-slice image for the Next button.
func endTurnBtnIdle() *image.NineSlice {
	return image.NewBorderedNineSliceColor(
		color.NRGBA{0x22, 0x8B, 0x22, 0xff},
		color.NRGBA{0x11, 0x55, 0x11, 0xff},
		3,
	)
}

// endTurnBtnHover returns the hovered nine-slice image for the Next button.
func endTurnBtnHover() *image.NineSlice {
	return image.NewBorderedNineSliceColor(
		color.NRGBA{0x32, 0xAB, 0x32, 0xff},
		color.NRGBA{0x11, 0x55, 0x11, 0xff},
		3,
	)
}

// endTurnBtnPressed returns the pressed nine-slice image for the Next button.
func endTurnBtnPressed() *image.NineSlice {
	return image.NewBorderedNineSliceColor(
		color.NRGBA{0x12, 0x6B, 0x12, 0xff},
		color.NRGBA{0x11, 0x55, 0x11, 0xff},
		3,
	)
}

// endTurnBtnDisabled returns the disabled nine-slice image for the Next button.
func endTurnBtnDisabled() *image.NineSlice {
	return image.NewBorderedNineSliceColor(
		color.NRGBA{0x88, 0x88, 0x88, 0xff},
		color.NRGBA{0x55, 0x55, 0x55, 0xff},
		3,
	)
}

// setNextActionLabel updates the label text on the Next button.
func (s *Screen) setNextActionLabel(label string) {
	if s.nextActionBtn != nil {
		s.nextActionBtn.Text().Label = label
	}
}

// enableNextActionBtn enables the Next button so the player can end their turn,
// unless the bot plays for them.
func (s *Screen) enableNextActionBtn() {
	if s.nextActionBtn != nil && !s.botPlays() {
		s.nextActionBtn.GetWidget().Disabled = false
	}
}

// disableNextActionBtn disables the Next button: it is not the player's turn.
func (s *Screen) disableNextActionBtn() {
	if s.nextActionBtn != nil {
		s.nextActionBtn.GetWidget().Disabled = true
	}
}

// updateNextActionLabel sets the Next button label and pulse state based on
// what the active unit has done this turn. Must be called after any action
// that changes activeUnitMoved or the unit's AP.
func (s *Screen) updateNextActionLabel() {
	u := s.unitByID(s.activeUnitID)
	if u == nil {
		return
	}

	canAct := s.unitCanAct(u)

	switch {
	case !u.CanMove() && !canAct:
		// Unit has both moved and spent all AP — pulse to signal the turn is fully done.
		s.setNextActionLabel("END\nTURN")
		if !s.endTurnBtnPulseActive {
			s.endTurnBtnPulseActive = true
		}
	case !u.CanMove() || !canAct:
		// Unit has done something but not exhausted all actions — END TURN without pulse.
		s.setNextActionLabel("END\nTURN")
		s.stopEndTurnPulse()
	default:
		// Unit has not acted yet this turn — offer SKIP TURN without pulse.
		s.setNextActionLabel("SKIP\nTURN")
		s.stopEndTurnPulse()
	}
}

// createGameMenu builds a full-screen semi-transparent overlay with a centered
// menu window: Return to game, Restart (in a battle of an adventure, Restart
// battle and New adventure), Surrender, Back to challenges (in a
// challenge), Feedback, Exit to main
// screen and, outside the browser, Exit game. The window's × closes it. Hidden by default.
func (s *Screen) createGameMenu() *widget.Container {
	overlay := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0, 0, 0, 160})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				StretchHorizontal: true,
				StretchVertical:   true,
			}),
		),
	)

	dialog := ui.NewDialog("go, please", s.closeGameMenu)
	// The main menu's buttons, filling the window's width one under another.
	add := func(label string, onClick widget.ButtonClickedHandlerFunc) {
		dialog.AddContent(ui.MenuButton(label, gameMenuTextSize, nil, nil, onClick))
	}

	add("Return to game", func(_ *widget.ButtonClickedEventArgs) {
		s.closeGameMenu()
	})

	if s.OnRestartBattle != nil {
		add("Restart battle", func(_ *widget.ButtonClickedEventArgs) {
			s.closeGameMenu()
			s.leave(s.OnRestartBattle)
		})
	}
	if s.OnRestartScreen != nil {
		label := "Restart"
		if s.RestartText != "" {
			label = s.RestartText
		}
		add(label, func(_ *widget.ButtonClickedEventArgs) {
			s.closeGameMenu()
			s.leave(s.OnRestartScreen)
		})
	}

	add("Surrender", func(_ *widget.ButtonClickedEventArgs) {
		s.closeGameMenu()
		s.surrendered = true
		s.server.Send(ws.OutMessage{
			Action: ws.Surrender,
		})
	})
	// Leaving a challenge surrenders it, as leaving any match does.
	if s.OnChallengesScreen != nil {
		add("Back to challenges", func(_ *widget.ButtonClickedEventArgs) {
			s.closeGameMenu()
			s.leave(s.OnChallengesScreen)
		})
	}
	// Feedback stands out, so players find where to tell us what they think.
	if s.OnFeedback != nil {
		label := ui.InlineIcon(asset.IconMessage) + " Feedback"
		dialog.AddContent(ui.AccentMenuButton(label, gameMenuTextSize, func(_ *widget.ButtonClickedEventArgs) {
			s.closeGameMenu()
			s.showFeedback()
		}))
	}
	// Leaving a match surrenders it, so the opponent wins at once.
	add("Exit to main screen", func(_ *widget.ButtonClickedEventArgs) {
		s.closeGameMenu()
		s.leave(s.OnExitScreen)
	})
	// A browser tab cannot be closed by the game, as on the main screen.
	if !config.IsWASM() {
		add("Exit game", func(_ *widget.ButtonClickedEventArgs) {
			s.closeGameMenu()
			s.leave(nil)
		})
	}

	overlay.AddChild(dialog.Build())

	return overlay
}

// openGameMenu shows the game menu overlay.
func (s *Screen) openGameMenu() {
	s.openMenuOverlay(s.createGameMenu())
}

// openMenuOverlay shows overlay, a window over the game such as the game
// menu, in place of the one shown before.
func (s *Screen) openMenuOverlay(overlay *widget.Container) {
	s.menuOverlayRef = overlay
	s.menuUI = &ebitenui.UI{Container: overlay}
	s.menuVisible = true
}

// closeGameMenu hides the game menu overlay, or whichever window is in its place.
func (s *Screen) closeGameMenu() {
	s.menuVisible = false
	s.menuOverlayRef.GetWidget().SetVisibility(widget.Visibility_Hide)
}

// toggleGameMenu opens or closes the game menu.
func (s *Screen) toggleGameMenu() {
	if s.menuVisible {
		if s.endlessOpen() {
			s.closeEndless() // it may stay up, see closeEndless
			return
		}
		s.closeGameMenu()
	} else {
		s.openGameMenu()
	}
}

// gameMenuTextSize is the text size of the game menu's buttons, as of the
// main menu's.
const gameMenuTextSize = 16
