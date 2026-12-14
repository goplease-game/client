package screen

import (
	"image/color"
	"slices"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/backdrop"
	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/scenario"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	challengesWidth     = 560
	challengeCheckSize  = 22
	challengeTitleSize  = 18
	challengeTeaserSize = 14
)

var (
	// challengeWonColor ticks off a challenge the player has won; one not
	// won yet has an empty grey box.
	challengeWonColor     = ui.RGBFromHex("3ddc84")
	challengePendingColor = ui.RGBFromHex("8a9bab")
	// challengeDevColor marks a challenge for developers, shown in dev mode.
	challengeDevColor = ui.RGBFromHex("f0a030")
	challengeSepColor = color.NRGBA{R: 255, G: 255, B: 255, A: 40}
	// challengeDescColor is a challenge's description: a touch dimmer than
	// white, so the name above it stands out.
	challengeDescColor = ui.RGBFromHex("c9d4df")
	// challengeHoverColor lightens the row under the cursor: a click on it
	// plays the challenge.
	challengeHoverColor = color.NRGBA{R: 255, G: 255, B: 255, A: 22}
)

// ChallengesScreen lists the challenges: short tactical puzzles. A tick
// marks those the player has won; Play starts one.
type ChallengesScreen struct {
	ui         *ebitenui.UI
	bg         backdrop.Backdrop
	nextScreen game.Screen
	prevScreen *MainScreen
}

// NewChallengesScreen creates the challenges screen. Back returns to
// prevScreen.
func NewChallengesScreen(ctx *game.Context, prevScreen *MainScreen) *ChallengesScreen {
	s := &ChallengesScreen{
		prevScreen: prevScreen,
		bg:         prevScreen.bg,
	}

	panel := ui.NewPanel("Challenges")
	// The rows run edge to edge, so a row's highlight fills the panel's
	// width; each pads its own content.
	panel.ContentPadding(0)

	list := column(0)
	list.GetWidget().MinWidth = challengesWidth
	for i, c := range scenario.ChallengesFor(config.Get().DevMode.Enabled) {
		if i > 0 {
			list.AddChild(challengeSeparator())
		}
		list.AddChild(s.challengeRow(ctx, c))
	}
	panel.AddContent(list)

	panel.AddControl(ui.SecondaryButton("Back", 14, func(_ *widget.ButtonClickedEventArgs) {
		s.nextScreen = s.prevScreen
	}))

	s.ui = &ebitenui.UI{Container: panel.Build()}

	return s
}

// challengeRow is one challenge: whether it is won, its name, its
// description, and Play.
func (s *ChallengesScreen) challengeRow(ctx *game.Context, c scenario.Challenge) *widget.Container {
	// The scenario has the briefing; the player's party plays a challenge
	// only if it fields no heroes of its own.
	lineup := ctx.User.Lineup()
	sc := scenario.Load(c.Name, lineup)
	brief := sc.Tutorial

	check := asset.Icon(asset.IconSquare, challengeCheckSize, challengePendingColor)
	if challengeWon(config.Get(), brief.Name) {
		check = asset.Icon(asset.IconSquareCheck, challengeCheckSize, challengeWonColor)
	}

	title := row(8, rosterText(string(c.Name), challengeTitleSize, rosterTitleColor)) //nolint:mnd
	if c.Dev {
		title.AddChild(centered(rosterText("dev", challengeTeaserSize, challengeDevColor)))
	}
	about := column(4, title) //nolint:mnd
	if sc.Description != "" {
		about.AddChild(rosterText(sc.Description, challengeTeaserSize, challengeDescColor,
			widget.TextOpts.MaxWidth(challengesWidth-160))) //nolint:mnd
	}

	// The whole row plays the challenge, as its Play button does. A click on
	// Play reaches the row too: the challenge starts once.
	play := func() {
		if s.nextScreen != nil {
			return
		}
		s.prevScreen.music.FadeOut(practiceMusicFade)
		s.nextScreen = newChallengeScreen(ctx, c.Name, lineup)
	}

	var r *widget.Container
	r = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.Transparent)),
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(3),                                                        //nolint:mnd
			widget.GridLayoutOpts.Stretch([]bool{false, true, false}, nil),                          // the text takes the spare width
			widget.GridLayoutOpts.Spacing(14, 0),                                                    //nolint:mnd
			widget.GridLayoutOpts.Padding(&widget.Insets{Left: 16, Right: 16, Top: 12, Bottom: 12}), //nolint:mnd
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
			widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
				r.SetBackgroundImage(image.NewNineSliceColor(challengeHoverColor))
			}),
			widget.WidgetOpts.CursorExitHandler(func(_ *widget.WidgetCursorExitEventArgs) {
				r.SetBackgroundImage(image.NewNineSliceColor(color.Transparent))
			}),
			widget.WidgetOpts.MouseButtonReleasedHandler(func(args *widget.WidgetMouseButtonReleasedEventArgs) {
				if args.Button == ebiten.MouseButtonLeft && args.Inside {
					play()
				}
			}),
		),
	)
	r.AddChild(
		widget.NewGraphic(widget.GraphicOpts.Image(check)),
		about,
		centeredIn(ui.FlatButton("Play", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			play()
		})),
	)

	return r
}

// challengeWon tells whether the player has won the challenge whose briefing
// is called briefing: winning it marks the briefing done.
func challengeWon(conf *config.Config, briefing string) bool {
	return slices.Contains(conf.TutorialsCompleted, briefing)
}

// challengeSeparator is the thin line between two challenges.
func challengeSeparator() *widget.Container {
	return widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(challengeSepColor)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
			widget.WidgetOpts.MinSize(0, 1),
		),
	)
}

// centeredIn puts w in a holder that centres it vertically in a grid cell,
// which would otherwise stretch it to the row's height.
func centeredIn(w widget.PreferredSizeLocateableWidget) *widget.Container {
	w.GetWidget().LayoutData = widget.AnchorLayoutData{VerticalPosition: widget.AnchorLayoutPositionCenter}
	holder := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	holder.AddChild(w)
	return holder
}

// Update advances the challenges screen and returns the next screen once
// Back or Play is pressed.
func (s *ChallengesScreen) Update(_ *game.Game) (game.Screen, error) {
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

// Draw renders the challenges screen.
func (s *ChallengesScreen) Draw(screen *ebiten.Image) {
	s.bg.Draw(screen)
	s.ui.Draw(screen)
}

// Resize updates the backdrop dimensions when the window is resized.
func (s *ChallengesScreen) Resize(width, height int) {
	s.bg.Resize(width, height)
}
