package screen

import (
	"image/color"
	"slices"
	"strconv"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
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
	// challengesPanelChrome is the height the panel takes around the list:
	// title, Back, frame, shadow and a margin to the window edges.
	challengesPanelChrome = 200
)

var (
	// challengeWonColor ticks off a challenge the player has won; one not
	// won yet has an empty grey box.
	challengeWonColor     = ui.RGBFromHex("3ddc84")
	challengePendingColor = ui.RGBFromHex("8a9bab")
	// challengesAllWonColor is the "won / total" count once every challenge
	// is won: the Victory title's yellow (arena's gameOverWinColor).
	challengesAllWonColor = ui.RGBFromHex("F9E400")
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
// marks those the player has won; a click on one starts it.
type ChallengesScreen struct {
	ui         *ebitenui.UI
	bg         backdrop.Backdrop
	scroll     *scrollArea // the list, scrolled when it outgrows the window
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

	// Those won go to the bottom, so the next one to play is at the top.
	// The counter counts the challenges for players only, not the dev ones.
	challenges := scenario.ChallengesFor(config.Get().DevMode.Enabled)
	wonBy := map[scenario.Name]bool{}
	for _, c := range challenges {
		wonBy[c.Name] = challengeWon(config.Get(), scenario.Load(c.Name, ctx.User.Lineup()).Tutorial.Name)
	}
	won := func(c scenario.Challenge) bool { return wonBy[c.Name] }
	slices.SortStableFunc(challenges, func(a, b scenario.Challenge) int {
		switch wa, wb := won(a), won(b); {
		case wa == wb:
			return 0
		case wb:
			return -1
		default:
			return 1
		}
	})
	done, total := 0, 0
	for _, c := range challenges {
		if c.Dev {
			continue
		}
		total++
		if won(c) {
			done++
		}
	}
	countColor := rosterTitleColor
	if total > 0 && done == total {
		countColor = challengesAllWonColor
	}
	panel.TitleAside(rosterText(strconv.Itoa(done)+" / "+strconv.Itoa(total), 20, countColor)) //nolint:mnd // as the roster's count

	list := column(0)
	list.GetWidget().MinWidth = challengesWidth
	for i, c := range challenges {
		if i > 0 {
			list.AddChild(challengeSeparator())
		}
		list.AddChild(s.challengeRow(ctx, c))
	}
	s.scroll = newEdgeScrollArea(list, challengesWidth)
	panel.AddContent(s.scroll.root)

	panel.AddControl(ui.SecondaryButton("Back", 14, func(_ *widget.ButtonClickedEventArgs) {
		s.nextScreen = s.prevScreen
	}))

	s.ui = &ebitenui.UI{Container: panel.Build()}

	return s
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

// Update advances the challenges screen and returns the next screen once
// Back or a challenge is clicked.
func (s *ChallengesScreen) Update(_ *game.Game) (game.Screen, error) {
	s.bg.Update()
	s.ui.Update()
	if s.scroll.fit() {
		s.ui.Container.RequestRelayout()
	}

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

// Resize updates the backdrop dimensions when the window is resized, and
// lets the list take the height the rest of the panel leaves.
func (s *ChallengesScreen) Resize(width, height int) {
	s.bg.Resize(width, height)
	s.scroll.setMaxHeight(height - challengesPanelChrome)
	s.ui.Container.RequestRelayout()
}

// challengeRow is one challenge: whether it is won, its name and its
// description. A click anywhere on it plays the challenge.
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
			widget.TextOpts.MaxWidth(challengesWidth-90))) //nolint:mnd // the row's padding and the check
	}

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
			widget.GridLayoutOpts.Columns(2),                                                        //nolint:mnd
			widget.GridLayoutOpts.Stretch([]bool{false, true}, nil),                                 // the text takes the spare width
			widget.GridLayoutOpts.Spacing(14, 0),                                                    //nolint:mnd
			widget.GridLayoutOpts.Padding(&widget.Insets{Left: 16, Right: 16, Top: 12, Bottom: 12}), //nolint:mnd
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
			// The hand says the row is clickable: it has no button.
			widget.WidgetOpts.CursorHovered(input.CURSOR_POINTER),
			widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
				r.SetBackgroundImage(image.NewNineSliceColor(challengeHoverColor))
			}),
			widget.WidgetOpts.CursorExitHandler(func(_ *widget.WidgetCursorExitEventArgs) {
				r.SetBackgroundImage(image.NewNineSliceColor(color.Transparent))
			}),
			// Clicked, not Released: a release fires even where the list
			// scrolled the row out of view, a click only where it shows.
			widget.WidgetOpts.MouseButtonClickedHandler(func(args *widget.WidgetMouseButtonClickedEventArgs) {
				if args.Button == ebiten.MouseButtonLeft {
					play()
				}
			}),
		),
	)
	r.AddChild(widget.NewGraphic(widget.GraphicOpts.Image(check)), about)

	return r
}
