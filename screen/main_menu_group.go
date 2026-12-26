package screen

import (
	"image/color"
	"math"
	"slices"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// menuGroup is a main menu button, such as PvP Arena, whose items take the
// menu's place once it is clicked, with a Return button under them that
// brings the menu back. A group's item may be a group of its own, such as
// Play with friend: its Return goes back to the group it is in, its parent.
type menuGroup struct {
	header *ui.SlidingMenuButton
	title  *widget.Container // the group's name, over its items
	btns   []*ui.SlidingMenuButton
	back   *ui.SlidingMenuButton
	parent *menuGroup // nil for a group of the main menu
}

// newMenuGroup makes a group whose button shows text, icon and desc;
// addItems adds its item buttons, with mainMenuButtonWithDesc, and groups
// among them with newMenuGroup.
func (s *MainScreen) newMenuGroup(text string, icon asset.IconName, size float64, desc string, addItems func()) *menuGroup {
	g := &menuGroup{title: menuGroupTitle(text, icon)}

	first, firstGroup := len(s.menuBtns), len(s.menuGroups)
	addItems()
	// The groups made among the items are g's; their own items and Return
	// buttons are not.
	inner := s.menuGroups[firstGroup:]
	for _, b := range s.menuBtns[first:] {
		if !slices.ContainsFunc(inner, func(c *menuGroup) bool { return c.owns(b) }) {
			g.btns = append(g.btns, b)
		}
	}
	for _, c := range inner {
		if c.parent == nil {
			c.parent = g
		}
	}

	s.thinMenuButtonWithDesc("Return", asset.IconArrowLeft, 14, "", func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.closeMenuGroup()
	})
	g.back = s.menuBtns[len(s.menuBtns)-1].SlidingLeft()

	s.mainMenuButtonWithDesc(text, icon, size, desc, func(_ *widget.ButtonClickedEventArgs) {
		s.openMenuGroup(g)
	})
	g.header = s.menuBtns[len(s.menuBtns)-1]
	s.menuGroups = append(s.menuGroups, g)

	return g
}

// owns reports whether b is one of g's items or its Return button.
func (g *menuGroup) owns(b *ui.SlidingMenuButton) bool {
	return b == g.back || slices.Contains(g.btns, b)
}

// openMenuGroup puts g's items, and its Return button, in the place of the
// menu it is in: that menu slides out left, and they come in from the right.
func (s *MainScreen) openMenuGroup(g *menuGroup) {
	if s.menuSlide != nil || s.menuOpen != g.parent {
		return
	}

	s.startMenuSlide(1, func() {
		g.header.Reset()
		s.showMenu(g)
	})
}

// closeMenuGroup brings back the menu the open group is in: the group
// slides out right, and that menu comes back in from the left.
func (s *MainScreen) closeMenuGroup() {
	g := s.menuOpen
	if g == nil || s.menuSlide != nil {
		return
	}

	s.startMenuSlide(-1, func() {
		g.back.Reset()
		s.showMenu(g.parent)
	})
}

// showMenu fills the menu's column with g's title, items and Return
// button, or, for nil, with the main menu's buttons.
func (s *MainScreen) showMenu(g *menuGroup) {
	s.menuOpen = g
	s.menuBtnC.RemoveChildren()
	if g == nil {
		for _, w := range s.menuMain {
			s.menuBtnC.AddChild(w)
		}

		return
	}

	s.menuBtnC.AddChild(g.title)
	for _, b := range g.btns {
		s.menuBtnC.AddChild(b.Button)
	}
	s.menuBtnC.AddChild(menuGap(), g.back.Button)
}

// menuSlide swaps the menu's buttons for others: the shown ones slide out
// one way, quickly, then swap puts the others in, and they slide in from
// the other side.
type menuSlide struct {
	dir  int     // 1: out left and in from the right; -1: the other way
	in   bool    // the new buttons are sliding in
	p    float64 // how far through its half the slide is, 0 to 1
	swap func()
}

// How long the menu takes to slide out, and the new buttons to slide in.
const (
	menuSlideOut = 0.12
	menuSlideIn  = 0.22
)

// startMenuSlide starts the menu sliding out, dir as menuSlide's, to have
// swap change its buttons.
func (s *MainScreen) startMenuSlide(dir int, swap func()) {
	s.menuSlide = &menuSlide{dir: dir, swap: swap}
	s.hideDesc()
	s.quietMenu(true)
}

// quietMenu makes the menu's buttons take no notice of the cursor while
// they move (see ui.SlidingMenuButton.SetQuiet), or notice it again.
func (s *MainScreen) quietMenu(quiet bool) {
	for _, b := range s.menuBtns {
		b.SetQuiet(quiet)
	}
}

// updateMenuGroup closes the open group on Escape, and moves the menu
// while it slides.
func (s *MainScreen) updateMenuGroup() {
	if s.menuOpen != nil && !s.rejoinOpen && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		s.closeMenuGroup()
	}

	m := s.menuSlide
	if m == nil {
		return
	}

	dur := menuSlideOut
	if m.in {
		dur = menuSlideIn
	}
	m.p = min(1, m.p+1/(dur*float64(ebiten.TPS())))

	// Off the screen on its left: past the menu's own width and margin;
	// on its right: past the screen's edge.
	left := float64(mainMenuLeft + mainMenuWidth + menuSlideMargin)
	right := float64(s.screenW)
	rest := 1 - m.p
	var x float64
	switch {
	case !m.in && m.dir > 0:
		x = -left * m.p * m.p // speeding up as it goes
	case !m.in:
		x = right * m.p * m.p
	case m.dir > 0:
		x = right * rest * rest * rest // slowing as it arrives
	default:
		x = -left * rest * rest * rest
	}
	s.setMenuOffset(int(math.Round(x)))

	if m.p < 1 {
		return
	}
	if m.in {
		s.menuSlide = nil
		s.quietMenu(false)

		return
	}
	m.swap()
	m.in, m.p = true, 0
	if m.dir > 0 {
		s.setMenuOffset(int(right))
	} else {
		s.setMenuOffset(int(-left))
	}
}

// menuSlideMargin is how far past the screen's left edge the menu goes,
// so nothing of it shows.
const menuSlideMargin = 20

// setMenuOffset moves the menu's buttons x right of their place.
func (s *MainScreen) setMenuOffset(x int) {
	if s.menuPad.Left == x {
		return
	}
	s.menuPad.Left, s.menuPad.Right = x, -x
	s.ui.Container.RequestRelayout()
}

// hideDesc hides the description at once: it was for a button on its way
// out.
func (s *MainScreen) hideDesc() {
	s.descFor = nil
	s.descAlpha = 0
	s.descShown.GetWidget().SetVisibility(widget.Visibility_Hide)
}

// menuBtnShown reports whether b is on screen: a group's buttons while it
// is open, the main menu's while none is. Only those are updated and drawn.
func (s *MainScreen) menuBtnShown(b *ui.SlidingMenuButton) bool {
	if g := s.menuOpen; g != nil {
		return g.owns(b)
	}

	return !slices.ContainsFunc(s.menuGroups, func(g *menuGroup) bool { return g.owns(b) })
}

// menuGap is an empty line between the main menu's blocks of buttons.
func menuGap() *widget.Container {
	return widget.NewContainer(widget.ContainerOpts.WidgetOpts(
		widget.WidgetOpts.MinSize(0, mainMenuGap-mainMenuSpacing),
	))
}

// menuGroupTitleSize is the size of a group's name over its items, and
// menuGroupIconSize of its icon, left of the name.
const (
	menuGroupTitleSize = 20
	menuGroupIconSize  = 24
	menuGroupIconGap   = 8
)

// menuGroupTitle is a group's icon and name, shown over its items: centred,
// in the menu's text colour over a shadow, as the descriptions are, to read
// over any backdrop.
func menuGroupTitle(name string, icon asset.IconName) *widget.Container {
	tf := ui.TextFace(menuGroupTitleSize)
	// One layer: the icon, then the name, in c, padded on the side the
	// other layer is shifted to, so both are the same size.
	layer := func(c color.Color, padding widget.Insets) *widget.Container {
		row := widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
				widget.RowLayoutOpts.Spacing(menuGroupIconGap),
				widget.RowLayoutOpts.Padding(&padding),
			)),
			widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			})),
		)
		centred := widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})
		row.AddChild(
			widget.NewGraphic(
				widget.GraphicOpts.Image(asset.Icon(icon, menuGroupIconSize, c)),
				widget.GraphicOpts.WidgetOpts(centred),
			),
			widget.NewText(widget.TextOpts.Text(name, &tf, c), widget.TextOpts.WidgetOpts(centred)),
		)

		return row
	}

	c := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(&widget.Insets{Top: 4, Bottom: 6}), //nolint:mnd
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	c.AddChild(
		layer(descShadowColor, widget.Insets{Left: descShadowOffset, Top: descShadowOffset}),
		layer(ui.MenuButtonTextColor, widget.Insets{Right: descShadowOffset, Bottom: descShadowOffset}),
	)

	return c
}
