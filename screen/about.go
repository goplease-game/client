// Package screen ...
package screen

import (
	"fmt"
	"image/color"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/backdrop"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	aboutText = 16
	// aboutLabelW is the width of the column of labels.
	aboutLabelW = 130
	aboutRowGap = 12 // between the rows of a group
	aboutGap    = 10 // over and under the line between two groups
)

// The colors of the screen. The links are warm: blue ones are lost on the blue of the panel.
var (
	aboutTextColor  = ui.RGBFromHex("e3e9ef")
	aboutLabelColor = ui.RGBFromHex("b4c6d8")
	aboutLinkColor  = ui.RGBFromHex("ffdc7c")
)

// aboutRow is some lines of the screen, with a label on their left, if any.
type aboutRow struct {
	label string
	lines []string
}

// aboutGroups are the rows of the screen, with a line drawn between the groups.
var aboutGroups = [][]aboutRow{
	{
		{"", []string{
			"go, please is a turn-based tactical game on a hex grid.",
			"Play against others, or lead a party down into a dungeon.",
		}},
	},
	{
		{"", []string{
			"This is an open-source and community-driven project in early development.",
			"Anyone is welcome to contribute.",
		}},
		{"", []string{"Initially designed and developed by [link=author]Vladimir Ognev[/link]."}},
	},
	{
		{"Community hub", []string{"[link=discord]Discord[/link]"}},
		{"Dev hub", []string{"[link=source]GitHub[/link]"}},
		{"Built with", []string{
			"[link=golang]Go[/link], [link=ebitengine]Ebitengine[/link], [link=ebitenui]EbitenUI[/link], [link=postgresql]PostgreSQL[/link]",
		}},
	},
	{
		{"Music", []string{
			"AwaziXosh, Seth_Makes_Sounds, kanaizo, colorsCrimsonTears. [link=music-credits]Full credits[/link]",
		}},
		{"Sounds", []string{
			"PoundSoundUK, EminYILDIRIM, snapssound, GammaGool",
			"and other authors of [link=freesound]freesound.org[/link]. [link=sfx-credits]Full credits[/link]",
		}},
		{"Art", []string{
			"Lorc, Delapouite and other authors of [link=game-icons]game-icons.net[/link]. [link=credits]Full credits[/link]",
		}},
	},
}

// AboutScreen shows information about the game: version, credits, etc.
type AboutScreen struct {
	ui         *ebitenui.UI
	bg         backdrop.Backdrop
	nextScreen game.Screen
	prevScreen game.Screen
	tip        linkTip
}

// NewAboutScreen creates the about screen. previous is the screen
// to return to when the player presses Back.
func NewAboutScreen(prevScreen *MainScreen) *AboutScreen {
	s := &AboutScreen{
		prevScreen: prevScreen,
		bg:         prevScreen.bg,
	}

	panel := ui.NewPanel("About")
	for i, group := range aboutGroups {
		if i > 0 {
			panel.AddContent(aboutDivider())
		}
		rows := column(aboutRowGap)
		for _, r := range group {
			rows.AddChild(s.row(r))
		}
		panel.AddContent(rows)
	}

	panel.AddControl(ui.SecondaryButton("Back", 14, func(_ *widget.ButtonClickedEventArgs) {
		s.nextScreen = s.prevScreen
	}))

	s.ui = &ebitenui.UI{
		Container: panel.Build(),
	}

	return s
}

// aboutDivider is a line between two parts of the screen, with some room round it.
func aboutDivider() *widget.Container {
	c := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(&widget.Insets{Top: aboutGap, Bottom: aboutGap}),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	c.AddChild(heroPickDivider())

	return c
}

// Update advances the about screen UI and returns the previous screen
// once Back is pressed.
func (s *AboutScreen) Update(_ *game.Game) (game.Screen, error) {
	s.bg.Update()
	s.ui.Update()

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return s.prevScreen, nil
	}

	if s.nextScreen != nil {
		next := s.nextScreen
		s.nextScreen = nil
		return next, nil
	}

	return s, nil
}

// Draw renders the about screen UI.
func (s *AboutScreen) Draw(screen *ebiten.Image) {
	s.bg.Draw(screen)
	s.ui.Draw(screen)
	s.tip.draw(screen)
}

// Resize updates the backdrop dimensions when the window is resized.
func (s *AboutScreen) Resize(width, height int) {
	s.bg.Resize(width, height)
}

// row builds a row of the screen.
func (s *AboutScreen) row(r aboutRow) *widget.Container {
	lines := column(5) //nolint:mnd
	for _, line := range r.lines {
		lines.AddChild(s.line(line))
	}
	if r.label == "" {
		return lines
	}
	label := rosterText(r.label, aboutText, aboutLabelColor)
	label.GetWidget().MinWidth = aboutLabelW

	return row(0, label, lines)
}

// line builds a line of text with links in it.
func (s *AboutScreen) line(line string) *widget.Text {
	face := ui.TextFace(aboutText)

	text := widget.NewText(
		widget.TextOpts.ProcessBBCode(true),
		widget.TextOpts.Text(line, &face, aboutTextColor),
		widget.TextOpts.LinkCursorEnteredHandler(func(args *widget.LinkEventArgs) { s.tip.show(args.Id) }),
		widget.TextOpts.LinkCursorExitedHandler(func(args *widget.LinkEventArgs) { s.tip.hide(args.Id) }),
		widget.TextOpts.LinkClickedHandler(func(args *widget.LinkEventArgs) {
			err := game.OpenLink(args.Id)
			if err != nil {
				fmt.Printf("open URL error: %v\n", err)
			}
		}),
	)
	game.SetLinksColors(text.GetWidget(), aboutLinkColor, color.White)

	return text
}
