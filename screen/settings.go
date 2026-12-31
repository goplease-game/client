package screen

import (
	"fmt"
	stdimage "image"
	"image/color"
	"log"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/backdrop"
	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// SettingsScreen shows game settings, split into a "General" tab (display,
// sound, gameplay toggles) and a "Keybinding" tab (placeholder for now).
type SettingsScreen struct {
	previous   game.Screen
	ui         *ebitenui.UI
	bg         backdrop.Backdrop
	nextScreen game.Screen

	volumes []volumeSetting

	fullscreenCheckbox        *widget.Checkbox
	showGameLogCheckbox       *widget.Checkbox
	autoShowInfoPanelCheckbox *widget.Checkbox

	// tutorialRow holds the Tutorial reset row and its separator line.
	tutorialRow []*widget.Widget

	// Holds references to buttons mapped by their config key pointers
	bindingButtons map[**ebiten.Key]*widget.Button
}

// volumeSetting is one sound volume slider, its label, and the config value it edits.
type volumeSetting struct {
	slider *widget.Slider
	label  *widget.Text
	value  *float64
	apply  func(float64)
}

// NewSettingsScreen creates the settings screen. previous is the screen
// to return to when the player presses Save.
func NewSettingsScreen(prevScreen *MainScreen) *SettingsScreen {
	s := &SettingsScreen{
		previous: prevScreen,
		bg:       prevScreen.bg,
	}

	root := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)

	panel := ui.NewPanel("Settings: General")
	panel.AddContent(s.buildTabs(panel))
	// The config file, to edit by hand what the screen does not offer: for
	// developers only. A browser keeps the config in localStorage: it has
	// no file to open.
	if config.Get().DevMode.Enabled && !config.IsWASM() {
		panel.TitleAside(ui.FlatButton("Edit raw", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd // as the roster's party buttons
			err := config.OpenFile()
			if err != nil {
				log.Printf("settings: %v", err)
			}
		}))
	}

	// --- Save / Reset settings ---
	panel.AddControl(ui.SecondaryButton("Save", 14, func(_ *widget.ButtonClickedEventArgs) {
		err := config.Save()
		if err != nil {
			log.Printf("settings: failed to save config: %v", err)
		}
		s.nextScreen = s.previous
	}))
	panel.AddControl(ui.SecondaryButton("Return", 14, func(_ *widget.ButtonClickedEventArgs) {
		s.nextScreen = s.previous
	}))
	panel.AddControl(ui.SecondaryButton("Reset settings", 14, func(_ *widget.ButtonClickedEventArgs) {
		s.resetToDefaults()
	}))

	root.AddChild(panel.Build())

	s.ui = &ebitenui.UI{Container: root}
	return s
}

// Update advances the settings UI.
func (s *SettingsScreen) Update(_ *game.Game) (game.Screen, error) {
	// 1. Handle Escape key logic first
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if activeBindingKey != nil {
			// Cancel active rebinding, revert button text, and clear listening state
			activeButton.Text().Label = game.KeyName(*activeBindingKey)
			activeBindingKey = nil
			activeButton = nil
		} else {
			// Exit the settings menu and return to the previous screen
			s.nextScreen = s.previous
		}
		return s, nil
	}

	// 2. Handle active key re-binding state
	if activeBindingKey != nil {
		for k := range ebiten.KeyMax {
			// Skip Escape here since it's already caught above as a cancel action
			if k == ebiten.KeyEscape {
				continue
			}

			if inpututil.IsKeyJustPressed(k) {
				for keyRef := range s.bindingButtons {
					if keyRef == nil || *keyRef == nil || keyRef == activeBindingKey ||
						!config.Get().Keybindings.Clash(keyRef, activeBindingKey) {
						continue
					}
					if **keyRef == k {
						*keyRef = nil
					}
				}

				kk := k
				*activeBindingKey = &kk

				activeBindingKey = nil
				activeButton = nil

				s.refreshKeyLabels()
				break
			}
		}
	}

	s.bg.Update()
	s.ui.Update()

	if s.nextScreen != nil {
		next := s.nextScreen
		s.nextScreen = nil
		return next, nil
	}

	return s, nil
}

// Draw renders the settings UI to screen.
func (s *SettingsScreen) Draw(screen *ebiten.Image) {
	s.bg.Draw(screen)
	s.ui.Draw(screen)
}

// Resize updates the backdrop dimensions when the screen or window is resized.
func (s *SettingsScreen) Resize(width, height int) {
	s.bg.Resize(width, height)
}

// buildGeneralTab builds the General tab.
func (s *SettingsScreen) buildGeneralTab() *widget.Container {
	cfg := config.Get()
	labelFace := ui.TextFace(16)
	descFace := ui.TextFace(14)

	wrapper := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(20),
		)),
	)

	table := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
			widget.WidgetOpts.MinSize(400, 0),
		),
	)

	// addRow appends an option row and returns the widgets it added (the row
	// and, except for the first row, the separator above it), so a row can
	// be hidden later together with its line.
	addRow := func(name, desc string, control widget.PreferredSizeLocateableWidget) []*widget.Widget {
		var added []*widget.Widget
		if len(table.Children()) > 0 {
			sep := settingsRowSeparator()
			table.AddChild(sep)
			added = append(added, sep.GetWidget())
		}

		row := widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewGridLayout(
				widget.GridLayoutOpts.Columns(2),
				widget.GridLayoutOpts.Stretch([]bool{true, false}, nil),
				widget.GridLayoutOpts.Spacing(50, 0),
				widget.GridLayoutOpts.Padding(&widget.Insets{Top: settingsRowPadding, Bottom: settingsRowPadding}),
			)),
			widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Stretch: true,
			})),
		)
		table.AddChild(row)
		added = append(added, row.GetWidget())

		label := widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionVertical),
				widget.RowLayoutOpts.Spacing(2),
			)),
			widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.GridLayoutData{
				HorizontalPosition: widget.GridLayoutPositionStart,
				VerticalPosition:   widget.GridLayoutPositionCenter,
			})),
		)
		label.AddChild(widget.NewText(widget.TextOpts.Text(name, &labelFace, color.White)))
		if desc != "" {
			label.AddChild(widget.NewText(widget.TextOpts.Text(desc, &descFace, ui.RGBFromHex("#8B98A5"))))
		}
		row.AddChild(label)

		controlCell := widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
			widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.GridLayoutData{
				HorizontalPosition: widget.GridLayoutPositionEnd,
				VerticalPosition:   widget.GridLayoutPositionCenter,
			})),
		)
		controlCell.AddChild(control)
		row.AddChild(controlCell)
		return added
	}

	// --- Fullscreen ---
	s.fullscreenCheckbox = settingsCheckbox(cfg.Fullscreen, func(checked bool) {
		ebiten.SetFullscreen(checked)
		config.Get().Fullscreen = checked
	})
	addRow("Fullscreen", "", s.fullscreenCheckbox)

	// --- Sound volumes ---
	s.volumes = nil
	for _, v := range []struct {
		name  string
		value *float64
		apply func(float64)
	}{
		{"General volume", &cfg.SoundVolume.General, sfx.SetVolume},
		{"Music volume", &cfg.SoundVolume.Music, sfx.SetMusicVolume},
		{"Effects volume", &cfg.SoundVolume.Effects, sfx.SetEffectsVolume},
	} {
		setting := volumeSetting{value: v.value, apply: v.apply}
		setting.label = widget.NewText(
			widget.TextOpts.Text(volumeLabelText(*v.value), &labelFace, color.White),
		)
		setting.slider = widget.NewSlider(
			widget.SliderOpts.Orientation(widget.DirectionHorizontal),
			widget.SliderOpts.MinMax(0, 100),
			widget.SliderOpts.Images(sliderTrackImage(), sliderHandleImage()),
			// The slider's height is MinHandleSize plus the track padding.
			widget.SliderOpts.MinHandleSize(8),
			widget.SliderOpts.FixedHandleSize(14),
			widget.SliderOpts.TrackPadding(widget.NewInsetsSimple(2)),
			widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(180, 0)),
			widget.SliderOpts.ChangedHandler(func(args *widget.SliderChangedEventArgs) {
				volume := float64(args.Current) / 100
				setting.apply(volume)
				setting.label.Label = volumeLabelText(volume)
				*setting.value = volume
			}),
		)
		setting.slider.Current = int(*v.value * 100)

		volumeControl := widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionVertical),
				widget.RowLayoutOpts.Spacing(4),
			)),
		)
		volumeControl.AddChild(setting.label)
		volumeControl.AddChild(setting.slider)
		addRow(v.name, "", volumeControl)
		s.volumes = append(s.volumes, setting)
	}

	// --- Show game log ---
	s.showGameLogCheckbox = settingsCheckbox(cfg.ShowGameLog, func(checked bool) {
		config.Get().ShowGameLog = checked
	})
	addRow("Show game log", "Display the game log panel on the left side of the screen.", s.showGameLogCheckbox)

	// --- Auto show info panel ---
	s.autoShowInfoPanelCheckbox = settingsCheckbox(cfg.AutoShowInfoPanel, func(checked bool) {
		config.Get().AutoShowInfoPanel = checked
	})
	addRow("Auto show info panel", "Open the unit details panel automatically for active unit.", s.autoShowInfoPanelCheckbox)

	// --- Tutorial ---
	// Shown only while there is something to reset: hidden for a player who
	// has not skipped or finished any chapter, and after a reset.
	tutorialResetButton := ui.SecondaryButton("Reset", 12, func(_ *widget.ButtonClickedEventArgs) {
		resetTutorial(config.Get())
		s.refreshTutorialRow()
	})
	s.tutorialRow = addRow("Tutorial", "Show the tutorial again next time you start a practice match.", tutorialResetButton)

	// Pin the width to what it is with every row shown, so the window does
	// not shrink when a row (the Tutorial one) is hidden.
	tableW, _ := table.PreferredSize()
	table.GetWidget().MinWidth = tableW
	s.refreshTutorialRow()

	wrapper.AddChild(table)
	return wrapper
}

// settingsRowPadding is the space above and below each option row; the
// separator line sits in the middle of the gap between two rows.
const settingsRowPadding = 14

// settingsRowSeparatorColor is the thin line between General options.
var settingsRowSeparatorColor = ui.RGBFromHex("#FFFFFF", 9)

// settingsRowSeparator is a 1px full-width line placed between option rows.
func settingsRowSeparator() *widget.Container {
	return widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(settingsRowSeparatorColor)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(0, 1),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	)
}

var (
	activeBindingKey **ebiten.Key   // Pointer to the key currently being rebound
	activeButton     *widget.Button // Pointer to the button currently waiting for input
)

// keyCellW is how wide the column of keys is at least.
const keyCellW = 90

// buildKeybindingTab constructs the grid of actions and their corresponding key buttons.
func (s *SettingsScreen) buildKeybindingTab() *widget.Container {
	cfg := config.Get()
	labelFace := ui.TextFace(16)

	// Initialize or clear the buttons map
	s.bindingButtons = make(map[**ebiten.Key]*widget.Button)

	// Side by side: one under another they are higher than the smallest screen.
	wrapper := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Spacing(50),
		)),
	)
	addColumn := func(children ...widget.PreferredSizeLocateableWidget) {
		column := widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionVertical),
				widget.RowLayoutOpts.Spacing(14),
			)),
		)
		column.AddChild(children...)
		wrapper.AddChild(column)
	}

	newTable := func() *widget.Container {
		return widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewGridLayout(
				widget.GridLayoutOpts.Columns(2),
				widget.GridLayoutOpts.Stretch([]bool{true, false}, nil),
				widget.GridLayoutOpts.Spacing(30, 10),
			)),
			widget.ContainerOpts.WidgetOpts(
				widget.WidgetOpts.LayoutData(widget.RowLayoutData{
					Position: widget.RowLayoutPositionCenter,
				}),
				widget.WidgetOpts.MinSize(260, 0),
			),
		)
	}
	heading := func(name string) *widget.Text {
		return widget.NewText(widget.TextOpts.Text(name, &labelFace, tabAccentColor))
	}
	table := newTable()

	// Helper function to insert a row into the grid
	addKeyRow := func(actionName string, keyRef **ebiten.Key) {
		// Left column: Action Label
		label := widget.NewText(
			widget.TextOpts.Text(actionName, &labelFace, color.White),
			widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionCenter),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.GridLayoutData{
				HorizontalPosition: widget.GridLayoutPositionStart,
				VerticalPosition:   widget.GridLayoutPositionCenter,
			})),
		)
		table.AddChild(label)

		// Right column: Key Assignment Button
		var btn *widget.Button
		btn = ui.FlatButton(game.KeyName(*keyRef), 14, func(_ *widget.ButtonClickedEventArgs) {
			// If another button was waiting, revert its text before switching
			if activeButton != nil {
				activeButton.Text().Label = game.KeyName(*activeBindingKey)
			}

			// Enter waiting state for the clicked row
			activeBindingKey = keyRef
			activeButton = btn
			btn.Text().Label = "[...]"
		})

		s.bindingButtons[keyRef] = btn

		controlCell := widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
			widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(keyCellW, 0), widget.WidgetOpts.LayoutData(widget.GridLayoutData{
				HorizontalPosition: widget.GridLayoutPositionEnd,
				VerticalPosition:   widget.GridLayoutPositionCenter,
			})),
		)
		controlCell.AddChild(btn)
		table.AddChild(controlCell)
	}

	addKeyRow("Move", &cfg.Keybindings.Move)
	addKeyRow("Ability 1", &cfg.Keybindings.Ability1)
	addKeyRow("Ability 2", &cfg.Keybindings.Ability2)
	addKeyRow("Ability 3", &cfg.Keybindings.Ability3)
	addKeyRow("Ability 4", &cfg.Keybindings.Ability4)
	addKeyRow("Ability 5", &cfg.Keybindings.Ability5)
	addKeyRow("Ability 6", &cfg.Keybindings.Ability6)
	addKeyRow("Show game log", &cfg.Keybindings.ShowGameLog)
	addKeyRow("Show coordinates", &cfg.Keybindings.ShowCoordinates)
	addKeyRow("End Turn", &cfg.Keybindings.EndTurn)
	addColumn(heading("Battle"), table)

	table = newTable()
	addKeyRow("Toggle auto battle", &cfg.Keybindings.AutoBattle)
	addKeyRow("Use chalk", &cfg.Keybindings.UseChalk)
	addKeyRow("Toggle minimap", &cfg.Keybindings.ToggleMinimap)
	addColumn(heading("Adventure"), table)

	return wrapper
}

// refreshKeyLabels updates the rendered labels on every binding button to match the current configuration state.
func (s *SettingsScreen) refreshKeyLabels() {
	if s.bindingButtons == nil {
		return
	}
	for keyRef, button := range s.bindingButtons {
		if button != nil && button.Text() != nil {
			button.Text().Label = game.KeyName(*keyRef)
		}
	}
}

// buildTabs constructs the General | Keybinding tab book.
func (s *SettingsScreen) buildTabs(panel *ui.Panel) *widget.TabBook {
	generalTab := settingsTabPage("General")
	generalTab.AddChild(s.buildGeneralTab())

	keybindingTab := settingsTabPage("Keybinding")
	keybindingTab.AddChild(s.buildKeybindingTab())

	tabTitles := map[*widget.TabBookTab]string{
		generalTab:    "Settings: General",
		keybindingTab: "Settings: Keybinding",
	}

	tabFace := ui.TextFace(16)

	// The selected tab and the page under it share one colour, with no gap
	// between them, so they read as a single sheet rather than a button.
	return widget.NewTabBook(
		widget.TabBookOpts.TabButtonImage(tabButtonImage()),
		widget.TabBookOpts.TabButtonText(&tabFace, &widget.ButtonTextColor{
			Idle:     tabIdleTextColor,
			Hover:    ui.MenuButtonTextColor,
			Pressed:  ui.MenuButtonTextColor,
			Disabled: ui.DisabledButtonTextColor,
		}),
		widget.TabBookOpts.TabButtonSpacing(2),
		widget.TabBookOpts.ContentPadding(&widget.Insets{}),
		widget.TabBookOpts.ContentSpacing(0),
		widget.TabBookOpts.TabButtonMinSize(&stdimage.Point{X: 130, Y: 36}),
		widget.TabBookOpts.ContainerOpts(
			widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			})),
		),
		widget.TabBookOpts.Tabs(generalTab, keybindingTab),
		widget.TabBookOpts.InitialTab(generalTab),
		widget.TabBookOpts.TabSelectedHandler(func(args *widget.TabBookTabSelectedEventArgs) {
			if title, ok := tabTitles[args.Tab]; ok {
				panel.Title(title)
			}
		}),
	)
}

// resetToDefaults restores every General setting to its default value.
func (s *SettingsScreen) resetToDefaults() {
	cfg := config.Get()

	cfg.Fullscreen = false
	cfg.SoundVolume = config.SoundVolume{General: 0.5, Music: 0.5, Effects: 0.5}
	cfg.ShowGameLog = true
	cfg.AutoShowInfoPanel = true
	resetTutorial(cfg)
	s.refreshTutorialRow()

	ebiten.SetFullscreen(cfg.Fullscreen)

	setCheckboxState(s.fullscreenCheckbox, cfg.Fullscreen)
	setCheckboxState(s.showGameLogCheckbox, cfg.ShowGameLog)
	setCheckboxState(s.autoShowInfoPanelCheckbox, cfg.AutoShowInfoPanel)

	for i := range s.volumes {
		v := &s.volumes[i]
		v.apply(*v.value)
		v.slider.Current = int(*v.value * 100)
		v.label.Label = volumeLabelText(*v.value)
	}
}

// refreshTutorialRow shows the Tutorial reset row only when the tutorial has
// been skipped or a chapter completed, i.e. when Reset would change anything.
func (s *SettingsScreen) refreshTutorialRow() {
	v := widget.Visibility_Hide
	if tutorialResettable(config.Get()) {
		v = widget.Visibility_Show
	}
	for _, w := range s.tutorialRow {
		w.SetVisibility(v)
	}
}

// tutorialResettable reports whether resetTutorial would change cfg.
func tutorialResettable(cfg *config.Config) bool {
	return cfg.SkipTutorial || len(cfg.TutorialsCompleted) > 0
}

// resetTutorial makes the tutorial show again: it clears the skip flag and
// forgets which chapters were completed.
func resetTutorial(cfg *config.Config) {
	cfg.SkipTutorial = false
	cfg.TutorialsCompleted = nil
}

func volumeLabelText(volume float64) string {
	return fmt.Sprintf("%d%%", int(volume*100))
}

func sliderTrackImage() *widget.SliderTrackImage {
	return ui.ScrollTrackImage()
}

func sliderHandleImage() *widget.ButtonImage {
	return ui.ScrollHandleImage()
}

var (
	// tabPageBgColor fills the selected tab and the page below it.
	tabPageBgColor = ui.RGBFromHex("#46637F")
	// tabIdleBgColor fills tabs that are not selected.
	tabIdleBgColor   = ui.RGBFromHex("#3A536B")
	tabHoverBgColor  = ui.RGBFromHex("#405A74")
	tabIdleTextColor = ui.RGBFromHex("#B4C3D1")
	tabAccentColor   = ui.PrimaryButtonBgColor
)

const tabAccentHeight = 3

// settingsTabPage creates a settings tab whose page has the selected-tab
// background, so the page joins its tab.
func settingsTabPage(label string) *widget.TabBookTab {
	return widget.NewTabBookTab(
		widget.TabBookTabOpts.Label(label),
		widget.TabBookTabOpts.ContainerOpts(
			widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(tabPageBgColor)),
			widget.ContainerOpts.Layout(widget.NewAnchorLayout(
				widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(16)),
			)),
		),
	)
}

// tabButtonImage styles the tab headers: the selected one (Pressed) matches
// the page colour and carries a gold strip on top; the rest are darker.
func tabButtonImage() *widget.ButtonImage {
	selected := tabImage(tabPageBgColor, tabAccentColor)
	return &widget.ButtonImage{
		Idle:         tabImage(tabIdleBgColor, tabIdleBgColor),
		Hover:        tabImage(tabHoverBgColor, tabHoverBgColor),
		Pressed:      selected,
		PressedHover: selected,
		Disabled:     image.NewNineSliceColor(ui.DisabledButtonBgColor),
	}
}

// tabImage builds a nine-slice filled with bg and a fixed-height top strip
// in accent.
func tabImage(bg, accent color.Color) *image.NineSlice {
	const size = 8
	img := ebiten.NewImage(size, size)
	img.Fill(bg)
	img.SubImage(stdimage.Rect(0, 0, size, tabAccentHeight)).(*ebiten.Image).Fill(accent)
	return image.NewNineSlice(img,
		[3]int{0, size, 0},
		[3]int{tabAccentHeight, size - tabAccentHeight, 0},
	)
}

// settingsCheckbox builds a checkbox pre-set to initial under the new API.
func settingsCheckbox(initial bool, onChange func(checked bool)) *widget.Checkbox {
	cb := widget.NewCheckbox(
		widget.CheckboxOpts.Image(buildCheckboxImages()),
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			onChange(args.State == widget.WidgetChecked)
		}),
	)
	setCheckboxState(cb, initial)
	return cb
}

// setCheckboxState sets cb using the new widget.WidgetState constants.
func setCheckboxState(cb *widget.Checkbox, checked bool) {
	if checked {
		cb.SetState(widget.WidgetChecked)
	} else {
		cb.SetState(widget.WidgetUnchecked)
	}
}

func buildCheckboxImages() *widget.CheckboxImage {
	bgIdleColor := ui.RGBFromHex("#2A3540")
	bgHoverColor := ui.RGBFromHex("#354250")
	markColor := ui.MenuButtonBgColor

	uncheckedIdle := checkboxGraphic(bgIdleColor, color.NRGBA{0, 0, 0, 0})
	uncheckedHover := checkboxGraphic(bgHoverColor, color.NRGBA{0, 0, 0, 0})
	checkedIdle := checkboxGraphic(bgIdleColor, markColor)
	checkedHover := checkboxGraphic(bgHoverColor, markColor)

	return &widget.CheckboxImage{
		Unchecked:         image.NewFixedNineSlice(uncheckedIdle),
		UncheckedHovered:  image.NewFixedNineSlice(uncheckedHover),
		UncheckedDisabled: image.NewFixedNineSlice(uncheckedIdle),

		Checked:         image.NewFixedNineSlice(checkedIdle),
		CheckedHovered:  image.NewFixedNineSlice(checkedHover),
		CheckedDisabled: image.NewFixedNineSlice(checkedIdle),

		Greyed:         image.NewFixedNineSlice(uncheckedIdle),
		GreyedHovered:  image.NewFixedNineSlice(uncheckedHover),
		GreyedDisabled: image.NewFixedNineSlice(uncheckedIdle),
	}
}

func checkboxGraphic(bg, fg color.Color) *ebiten.Image {
	const size = 20
	img := ebiten.NewImage(size, size)
	img.Fill(bg)

	if _, _, _, a := fg.RGBA(); a > 0 {
		const padding = 4
		mark := ebiten.NewImage(size-padding*2, size-padding*2)
		mark.Fill(fg)

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(padding, padding)
		img.DrawImage(mark, op)
	}

	return img
}
