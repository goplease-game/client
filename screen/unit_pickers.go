package screen

import (
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/ability"
	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/colornames"
)

const (
	// unitDoubleClick is the longest gap between the clicks of a double click.
	unitDoubleClick = 400 * time.Millisecond

	// unitCatalogWidth leaves room for the list's slider.
	unitCatalogWidth   = unitFormRightWidth - ui.ScrollSliderWidth - ui.ScrollSliderGap
	unitCatalogHeight  = 260
	unitCatalogTile    = 44
	unitCatalogIcon    = 36
	unitCatalogPadding = 8
	unitCatalogGap     = 12

	portraitPickerColumns = 6
	portraitPickerSize    = 48
	portraitPickerGap     = 8
	// portraitPickerChrome is the screen height the picker's title bar,
	// padding, frame and shadow take; the portraits scroll in the rest.
	portraitPickerChrome = 160
)

// abilitySlotButton shows the ability in one of the hero's slots on the
// colour its card has in the arena.
// Its tooltip is the arena's, with the hero's ATK in the damage. A right
// click or a double click runs onClear, when there is one.
func (s *UnitScreen) abilitySlotButton(id ability.ID, selected bool, onClick, onClear func()) *widget.Button {
	ab := ability.ByID(id)
	bg := arena.AbilityCardBgColor(ab)

	// Only a slot that can be emptied says how.
	hint := ""
	if onClear != nil {
		hint = "(Right-click to remove)"
	}

	click := onClick
	if onClear != nil {
		click = func() {
			if s.doubleClick(id) {
				onClear()
				return
			}
			onClick()
		}
	}

	return coloredIconButton(ui.AbilityImage(string(id), unitSlotIconSize), bg, ui.LightenRGB(bg, 15), //nolint:mnd
		selected, false, click, nil,
		widget.ButtonOpts.WidgetOpts(
			widget.WidgetOpts.ToolTip(arena.AbilityToolTip(ab, s.unit.ATK, hint)),
			widget.WidgetOpts.MouseButtonClickedHandler(func(args *widget.WidgetMouseButtonClickedEventArgs) {
				if args.Button == ebiten.MouseButtonRight && onClear != nil {
					onClear()
				}
			}),
		))
}

// doubleClick records a click on the slot holding id and tells whether it
// follows a click on the same slot closely enough to make a double click.
// The slot buttons are rebuilt on every click, so the button cannot keep
// count itself.
func (s *UnitScreen) doubleClick(id ability.ID) bool {
	now := time.Now()
	double := s.lastClickID == id && now.Sub(s.lastClickAt) < unitDoubleClick
	s.lastClickID, s.lastClickAt = id, now
	if double {
		s.lastClickID = ""
	}

	return double
}

// abilityItem is one line of the ability list: the icon on its arena
// colour, the name and what it does. A click puts it into the picked slot.
// An ability the hero's attack type cannot use is dimmed and says why.
func (s *UnitScreen) abilityItem(a contentclient.Ability) *widget.Container {
	usable := s.fits(a.ID)
	idle := image.NewNineSliceColor(rosterSlotColor)
	hover := image.NewBorderedNineSliceColor(rosterSlotHover, colornames.White, 2) //nolint:mnd

	var item *widget.Container
	opts := []widget.WidgetOpt{widget.WidgetOpts.MinSize(unitCatalogWidth, 0)}
	if usable {
		opts = append(opts,
			widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
				sfx.Play("button_hover.ogg")
				item.SetBackgroundImage(hover)
			}),
			widget.WidgetOpts.CursorExitHandler(func(_ *widget.WidgetCursorExitEventArgs) {
				item.SetBackgroundImage(idle)
			}),
			widget.WidgetOpts.MouseButtonClickedHandler(func(_ *widget.WidgetMouseButtonClickedEventArgs) {
				s.assign(a.ID)
			}),
		)
	}

	item = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(idle),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Spacing(unitCatalogGap),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(unitCatalogPadding)),
		)),
		widget.ContainerOpts.WidgetOpts(opts...),
	)

	nameClr, descClr := leaderboardTextColor, leaderboardMutedColor
	if !usable {
		nameClr = leaderboardMutedColor
	}
	textW := float64(unitCatalogWidth - unitCatalogPadding*2 - unitCatalogTile - unitCatalogGap)

	text := column(2, rosterText(a.Name, 15, nameClr)) //nolint:mnd
	if a.Description != "" {
		text.AddChild(rosterText(a.Description, 13, descClr, widget.TextOpts.MaxWidth(textW))) //nolint:mnd
	}
	if stats := abilityStats(s.unit.ATK, ability.ByID(a.ID), 0); len(stats.Children()) > 0 {
		text.AddChild(stats)
	}
	if !usable {
		note := "Melee heroes only."
		if a.AttackReq == ability.AttackRanged {
			note = "Ranged heroes only."
		}
		text.AddChild(rosterText(note, 13, rosterErrorColor)) //nolint:mnd
	}

	item.AddChild(abilityTile(ability.ByID(a.ID), unitCatalogTile, unitCatalogIcon), text)

	return item
}

// newUnitPortrait is the portrait a new hero in slot starts with: the
// portraits go round the slots in the order ui.Portraits gives them.
func newUnitPortrait(slot int) string {
	keys := ui.Portraits()
	if len(keys) == 0 {
		return ""
	}

	return keys[(slot-1)%len(keys)]
}

// openPortraitPicker shows every portrait in a window; a click on one
// takes it and closes the window.
func (s *UnitScreen) openPortraitPicker() {
	if s.modal != nil {
		return
	}
	s.modal = showPortraitPicker(s.ui, s.screenW, s.screenH, s.unit.Portrait, func(key string) {
		s.unit.Portrait = key
		s.renderPortrait()
	}, func() { s.modal = nil })
}

// showPortraitPicker opens a window over gameUI, on a screen w×h, with
// every portrait, current marked; a click on one passes it to pick and
// closes the window. onClose runs when it closes, picked or not.
func showPortraitPicker(gameUI *ebitenui.UI, w, h int, current string, pick func(string), onClose func()) *modal {
	m := &modal{}
	keys := ui.Portraits()

	grid := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(min(portraitPickerColumns, len(keys))),
		widget.GridLayoutOpts.Spacing(portraitPickerGap, portraitPickerGap),
	)))
	for _, key := range keys {
		grid.AddChild(iconButton(ui.PortraitImage(key, portraitPickerSize), key == current, false, func() {
			pick(key)
			m.close()
		}, nil))
	}

	gridW, _ := grid.PreferredSize()
	area := ui.NewScrollArea(grid, gridW)
	area.SetMaxHeight(h - portraitPickerChrome)
	area.FitPreferred()

	panel := ui.NewDialog("Portrait", m.close)
	panel.AddContent(area.Root)

	m.open(gameUI, w, h, panel.Build(), onClose)

	return m
}
