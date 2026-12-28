package screen

import (
	"context"
	"encoding/json"
	"fmt"
	stdImage "image"
	"image/color"
	"log"
	"math"
	"net/http"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/backdrop"
	"github.com/goplease-game/client/config"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/scenario"
	"github.com/goplease-game/client/screen/crawler"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/client/user"
	"github.com/goplease-game/client/ws"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/bot"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const mainMusicTheme = "its-time-for-an-adventure.ogg"

var (
	nameColor = ui.RGBFromHex("#00a8e8")
)

var (
	badColor = "#EA7B7B"
)

// MainScreen is the entry screen with the "Play" button.
type MainScreen struct {
	serverCl   *ws.ClientProvider
	usr        *user.User
	ui         *ebitenui.UI
	bg         backdrop.Backdrop
	nextScreen game.Screen
	exit       bool
	descText   *widget.Text
	descArea   *widget.Container // the column descText is shown in
	descShadow *widget.Text      // descText's shadow
	descBox    *widget.Container // holds descText over its shadow
	descFor    *widget.Button    // the button the shown description is for
	descAlpha  float64           // the description's opacity, 0 to 1, while it fades
	// descPic is shown in place of descBox for its button; nil if there is none.
	// descShown is the one of them shown last.
	descPic   *menuPicture
	descShown widget.PreferredSizeLocateableWidget

	descRect  stdImage.Rectangle // where the description settles
	descSlide float64            // how far right of descRect it is, sliding in
	menuBtns  []*ui.SlidingMenuButton
	// menuBtnC holds the menu's buttons, under the logo: menuMain, or,
	// while a group is open (menuOpen), the group's. Its padding, menuPad,
	// slides them out and in while menuSlide, if set, swaps them.
	menuBtnC   *widget.Container
	menuPad    *widget.Insets
	menuSlide  *menuSlide
	menuMain   []widget.PreferredSizeLocateableWidget
	menuGroups []*menuGroup
	menuOpen   *menuGroup

	music *sfx.MusicTrack

	adventure *savedAdventure // the one to go on with; nil if there is none

	userBarC      *widget.Container
	guestIcon     *widget.Graphic   // user icon left of "Guest"
	userBarText   *widget.Text      // "Guest" label
	userBarButton *widget.Button    // Login button
	userNameBtn   *widget.Button    // authenticated username, opens the user menu
	userIcon      *widget.Button    // user icon left of the username, opens the user menu
	userBox       *widget.Container // icon + username, shown when authenticated
	loginPending  bool

	userMenuClose  widget.RemoveWindowFunc
	userMenuClosed time.Time

	ctx              *game.Context
	screenW, screenH int
	// rejoinAsked is set once the player was asked about the match they
	// are still in, so they are asked once per visit to the menu.
	rejoinAsked bool

	updateV *widget.Text // the auto-update's progress, under the versions
	// updateProgress repeats it in the Updating window while that is open.
	updateProgress *widget.Text
	updateModal    *modal // the Updating window, while it is open
	// updateNotice follows the client version while an update the player
	// put off is available: "New version is out!" and an Update now button.
	updateNotice *widget.Container
	// rejoinOpen is set while the rejoin question is up, so the update offer
	// waits for it.
	rejoinOpen bool

	// posts is the news column on the right; footer the bar under it.
	posts  *postsPanel
	footer *widget.Container
}

// adventurePictures are what the button to go on with an adventure shows, one at a time.
var adventurePictures = []string{
	"move.png", "chest.png", "coins.png", "skeleton-key.png", "stairs.png", "closed-doors.png",
	"flask.png", "chalk.png", "troll.png", "dungeon_gate_stairs.png",
}

// NewMainScreen creates the main menu screen with Play, Practice, Settings,
// About, and (on non-WASM builds) Exit buttons.
func NewMainScreen(ctx *game.Context) *MainScreen {
	ctx.Server.SwitchToReal()

	sfx.StopAll()
	mainTune := sfx.PlayMusic(mainMusicTheme, true, time.Second*5)

	conf := config.Get()
	s := &MainScreen{
		serverCl: ctx.Server,
		usr:      ctx.User,
		bg:       backdrop.RandomOf(backdrop.MainScreen, conf.WindowW, conf.WindowH),
		music:    mainTune,
		ctx:      ctx,
		screenW:  conf.WindowW,
		screenH:  conf.WindowH,
	}

	root := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)

	footer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(10)),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionEnd,
				StretchHorizontal:  true,
			}),
		),
	)

	versions := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(5),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionStart,
				VerticalPosition:   widget.AnchorLayoutPositionEnd,
			}),
		),
	)

	versionTF := ui.TextFace(14)
	var date string
	date, err := game.DisplayDateFromRFC(game.BuildDate)
	if err != nil {
		date = "invalid date"
	}
	clientV := widget.NewText(
		widget.TextOpts.ProcessBBCode(true),
		widget.TextOpts.LinkClickedHandler(func(_ *widget.LinkEventArgs) {
			err := game.OpenLink("source-client")
			if err != nil {
				fmt.Printf("open URL error: %v\n", err)
			}
		}),
		widget.TextOpts.Text(
			fmt.Sprintf("Client: [link=source-client]%s (%s) @ %s[/link]", game.Version, game.Commit, date),
			&versionTF, color.White),
		widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionStart),
	)
	serverV := widget.NewText(
		widget.TextOpts.ProcessBBCode(true),
		widget.TextOpts.LinkClickedHandler(func(_ *widget.LinkEventArgs) {
			err := game.OpenLink("source-server")
			if err != nil {
				fmt.Printf("open URL error: %v\n", err)
			}
		}),
		widget.TextOpts.Text("Server: connecting...", &versionTF, color.White),
		widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionStart),
	)

	game.SetLinksTheme(clientV.GetWidget())
	game.SetLinksTheme(serverV.GetWidget())

	go fetchVersion(game.GameServerAPI("version/"), serverV)

	versions.AddChild(s.clientLine(clientV, &versionTF))
	versions.AddChild(serverV)
	s.updateV = s.updateText(&versionTF)
	versions.AddChild(s.updateV)

	footer.AddChild(versions)

	s.footer = footer
	s.posts = newPostsPanel(ctx.Content)

	root.AddChild(s.userBar())
	root.AddChild(s.mainMenu(ctx))
	root.AddChild(s.posts.root)
	root.AddChild(footer)

	s.ui = &ebitenui.UI{Container: root}

	return s
}

// Update implements game.Screen. It drives the main menu UI and exits or
// transitions to the next screen when requested.
func (s *MainScreen) Update(_ *game.Game) (game.Screen, error) {
	if s.exit {
		return nil, ebiten.Termination
	}

	s.usr.CheckSession()
	s.refreshUserBar()
	s.refreshUpdate()

	if !s.rejoinAsked {
		s.rejoinAsked = true
		s.askRejoin()
	}

	s.bg.Update()
	s.ui.Update()
	// The posts column fills the room between the top bar and the footer,
	// as they were laid out.
	placed := s.posts.place(s.screenH, s.userBarC.GetWidget().Rect.Dy(), s.footer.GetWidget().Rect.Dy())
	if s.posts.update() || placed {
		s.ui.Container.RequestRelayout()
	}
	s.updateMenuGroup()
	s.updateDescFade()
	for _, b := range s.menuBtns {
		if s.menuBtnShown(b) {
			b.Update()
		}
	}

	if s.nextScreen != nil {
		next := s.nextScreen
		s.nextScreen = nil
		return next, nil
	}

	return s, nil
}

// Draw implements game.Screen. It renders the main menu UI.
func (s *MainScreen) Draw(screen *ebiten.Image) {
	s.bg.Draw(screen)
	s.ui.Draw(screen)
	for _, b := range s.menuBtns {
		if s.menuBtnShown(b) {
			b.Draw(screen)
		}
	}
}

// Resize updates the backdrop dimensions when the screen or window is resized.
func (s *MainScreen) Resize(width, height int) {
	s.bg.Resize(width, height)
	s.screenW, s.screenH = width, height
}

// askRejoin asks a player who is still in an online match (the game was
// closed or the connection dropped) whether to get back into it. No forgets
// the match at once and leaves it in the background, so the player loses it
// and is not asked again, even when the server cannot be reached; closing
// the question asks again next time.
func (s *MainScreen) askRejoin() {
	am := config.Get().ActiveMatch
	if am == nil || am.Token == "" {
		return
	}
	token := am.Token

	m := &modal{}
	panel := ui.NewDialog("Match in progress", m.close)
	panel.AddContent(rosterText("Looks like you are in the middle of a match. Do you want to continue?",
		16, leaderboardTextColor, widget.TextOpts.MaxWidth(unitConfirmWidth))) //nolint:mnd
	panel.AddControl(
		ui.SecondaryButton("Yes", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			m.close()
			s.nextScreen = NewRejoinScreen(s.ctx, token)
		}),
		ui.SecondaryButton("No", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			m.close()
			forgetActiveMatch()
			s.ctx.Server.LeaveMatch(token)
		}),
	)

	s.rejoinOpen = true
	m.open(s.ui, s.screenW, s.screenH, panel.Build(), func() { s.rejoinOpen = false })
}

// mainMenu builds the title and menu button column shown on the main screen.
func (s *MainScreen) mainMenu(ctx *game.Context) *widget.Container {
	c := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
				StretchHorizontal:  true,
			}),
		),
	)

	rowC := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(30),
			widget.RowLayoutOpts.Padding(&widget.Insets{
				Left: mainMenuLeft,
			}),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionStart,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
	)

	menuC := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(mainMenuSpacing),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(mainMenuWidth, 0),
		),
	)

	namePic := fitWidth(asset.Image("name.png"), mainMenuWidth)

	titleImage := widget.NewGraphic(
		widget.GraphicOpts.Image(namePic),
		widget.GraphicOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
		),
	)

	// The description and its shadow: the same text, the shadow see-through
	// black and shifted down and right, which keeps it readable over any
	// backdrop. Both are the same size, each padded on the side the other is
	// shifted to.
	descTF := ui.TextFace(16)
	newDescText := func(c color.Color, padding widget.Insets) *widget.Text {
		return widget.NewText(
			widget.TextOpts.Text("", &descTF, c),
			widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionStart),
			widget.TextOpts.MaxWidth(300),
			widget.TextOpts.Padding(&padding),
			// Beside a button taller than the text, the text sits in the middle.
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				VerticalPosition: widget.AnchorLayoutPositionCenter,
			})),
		)
	}
	s.descText = newDescText(ui.MenuButtonTextColor, widget.Insets{Right: descShadowOffset, Bottom: descShadowOffset})
	s.descShadow = newDescText(descShadowColor, widget.Insets{Left: descShadowOffset, Top: descShadowOffset})

	// The description column has no layout: showDesc puts the text level
	// with the button the cursor is over.
	s.descArea = widget.NewContainer(
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(250, 100),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Stretch: true,
			}),
		),
	)
	// The box holds the text over its shadow. Hidden while no description
	// is shown.
	s.descBox = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	s.descBox.AddChild(s.descShadow, s.descText)
	s.descBox.GetWidget().SetVisibility(widget.Visibility_Hide)
	s.descArea.AddChild(s.descBox)
	s.descShown = s.descBox

	pvp := s.newMenuGroup("PvP Arena", asset.IconSwords, 22, "Play against other players online", func() {
		s.mainMenuButtonWithDesc("Find match", asset.IconSwords, 16, "Challenge other players online",
			func(_ *widget.ButtonClickedEventArgs) {
				s.music.FadeOut(5 * time.Second)
				s.nextScreen = NewSearchScreen(ctx, s)
			})
		s.newMenuGroup("Play with friend", asset.IconUsers, 16, "Challenge a friend using a join code", func() {
			s.mainMenuButtonWithDesc("Create game", asset.IconPlus, 16,
				"Get a code to send to your friend",
				func(_ *widget.ButtonClickedEventArgs) {
					s.nextScreen = NewWaitForFriendScreen(ctx, s)
				})
			s.mainMenuButtonWithDesc("Join game", asset.IconUserPlus, 16,
				"Enter the code your friend sent you",
				func(_ *widget.ButtonClickedEventArgs) {
					s.nextScreen = NewJoinFriendScreen(ctx, s)
				})
		})
		s.mainMenuButtonWithDesc("Practice", asset.IconTarget, 16,
			"Practice against Richard the Bot. No internet connection required",
			func(_ *widget.ButtonClickedEventArgs) {
				s.music.FadeOut(practiceMusicFade)
				s.nextScreen = newScenarioScreen(ctx, ctx.User.Lineup())
			})
		s.mainMenuButtonWithDesc("Leaderboard", asset.IconTrophy, 16,
			"Best ranked wins of the day, week, month and year",
			func(_ *widget.ButtonClickedEventArgs) {
				s.nextScreen = NewLeaderboardScreen(ctx, s)
			})
	})

	trials := s.newMenuGroup("Trials", asset.IconFlame, 22, "Play on your own", func() {
		s.mainMenuButtonWithDesc("Challenges", asset.IconChessRook, 16,
			"Test your wits in short tactical puzzles",
			func(_ *widget.ButtonClickedEventArgs) {
				s.nextScreen = NewChallengesScreen(ctx, s)
			})
		s.mainMenuButtonWithDesc("Endless Arena", asset.IconInfinity, 16,
			"Hold out against Richard for as long as you can.",
			func(_ *widget.ButtonClickedEventArgs) {
				s.music.FadeOut(practiceMusicFade)
				s.nextScreen = NewEndlessStartScreen(ctx, s)
			})
		s.mainMenuButtonWithDesc("Leaderboard", asset.IconTrophy, 16,
			"Best endless runs of the day, week, month and year",
			func(_ *widget.ButtonClickedEventArgs) {
				s.nextScreen = NewEndlessLeaderboardScreen(ctx, s)
			})
	})

	adventureText := "Adventure"
	if s.adventure = loadSavedAdventure(); s.adventure != nil {
		adventureText = "New Adventure"
		s.menuMain = append(s.menuMain, s.menuButtonWithDesc(ui.NewPrimarySlidingMenuButton, "Continue adventure", "", 18, s.adventure.where(),
			func(_ *widget.ButtonClickedEventArgs) {
				s.goOnAdventure()
			}))
		s.menuBtns[len(s.menuBtns)-1].WithPictures(adventurePictures...)
		if s.adventure.picture != nil {
			s.descPic = newMenuPicture(s.menuBtns[len(s.menuBtns)-1].Button, s.adventure.picture)
			s.descArea.AddChild(s.descPic)
		}
	}
	adventureButton := s.mainMenuButtonWithDesc(adventureText, asset.IconSpider, 22,
		"Find your way to the bottom of the dungeon",
		func(_ *widget.ButtonClickedEventArgs) {
			s.newAdventure()
		})

	rosterButton := s.mainMenuButtonWithDesc("Roster", asset.IconUsersGroup, 16,
		"Manage your parties",
		func(_ *widget.ButtonClickedEventArgs) {
			s.nextScreen = NewRosterScreen(ctx, s)
		})

	settButton := s.mainMenuButtonWithDesc("Settings", asset.IconSettings, 16, "", func(_ *widget.ButtonClickedEventArgs) {
		s.nextScreen = NewSettingsScreen(s)
	})

	aboutButton := s.thinMenuButtonWithDesc("About", asset.IconInfo, 16, "", func(_ *widget.ButtonClickedEventArgs) {
		s.nextScreen = NewAboutScreen(s)
	})

	var lastBtn *widget.Button
	if !config.IsWASM() {
		lastBtn = s.thinMenuButtonWithDesc("Exit", asset.IconDoorExit, 14, "Snap back to reality", func(_ *widget.ButtonClickedEventArgs) {
			s.exit = true
		})
	} else {
		lastBtn = s.thinMenuButtonWithDesc("Download", asset.IconDownload, 14, "Native binary for Windows, macOS and Linux", func(_ *widget.ButtonClickedEventArgs) {
			err := game.OpenLink("latest-releases")
			if err != nil {
				fmt.Printf("open download link: %v\n", err)
			}
		})
	}

	// The buttons' column has the menu's spacing; its padding, Right taking
	// back what Left gives, slides them sideways without resizing them.
	s.menuPad = &widget.Insets{}
	s.menuBtnC = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(mainMenuSpacing),
			widget.RowLayoutOpts.Padding(s.menuPad),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	s.menuMain = append(s.menuMain,
		adventureButton, pvp.header.Button, trials.header.Button,
		menuGap(),
		rosterButton, settButton,
		menuGap(),
		aboutButton,
	)
	if lastBtn != nil {
		s.menuMain = append(s.menuMain, lastBtn)
	}
	for _, w := range s.menuMain {
		s.menuBtnC.AddChild(w)
	}
	menuC.AddChild(titleImage, s.menuBtnC)

	rowC.AddChild(menuC)
	rowC.AddChild(s.descArea)

	c.AddChild(rowC)

	return c
}

// mainMenuButtonWithDesc creates a main menu button (see
// ui.SlidingMenuButton) that shows desc beside it while the cursor is over
// it; its text slides over toward the description, and icon comes in
// where the text was.
func (s *MainScreen) mainMenuButtonWithDesc(text string, icon asset.IconName, size float64, desc string, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	return s.menuButtonWithDesc(ui.NewSlidingMenuButton, text, icon, size, desc, clickHandler)
}

// thinMenuButtonWithDesc is mainMenuButtonWithDesc for a thinner button,
// such as About's.
func (s *MainScreen) thinMenuButtonWithDesc(text string, icon asset.IconName, size float64, desc string, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	return s.menuButtonWithDesc(ui.NewThinSlidingMenuButton, text, icon, size, desc, clickHandler)
}

// menuButtonWithDesc makes a menu button with newButton, as
// mainMenuButtonWithDesc describes.
func (s *MainScreen) menuButtonWithDesc(
	newButton func(string, float64, func(), func(), widget.ButtonClickedHandlerFunc) *ui.SlidingMenuButton,
	text string, icon asset.IconName, size float64, desc string, clickHandler widget.ButtonClickedHandlerFunc,
) *widget.Button {
	var btn *widget.Button
	sliding := newButton(text, size,
		func() {
			if desc != "" {
				s.showDesc(btn, desc)
			}
		},
		func() {
			// The cursor may enter the next button before it leaves this
			// one: only the button the description is for hides it.
			if s.descFor == btn {
				s.descFor = nil // updateDescFade fades it out
			}
		},
		clickHandler,
	).WithIcon(icon)
	btn = sliding.Button
	s.menuBtns = append(s.menuBtns, sliding)

	return btn
}

// showDesc shows desc just right of btn, its top level with the button's
// top and at least as tall as the button, so a short description lines up
// with it on both edges and a longer one runs down from it.
func (s *MainScreen) showDesc(btn *widget.Button, desc string) {
	if s.menuSlide != nil {
		return // the buttons are on the move
	}
	s.descFor = btn
	s.descText.Label = desc
	s.descShadow.Label = desc
	s.descShown.GetWidget().SetVisibility(widget.Visibility_Hide)
	s.descShown = s.descBox
	if s.descPic != nil && s.descPic.btn == btn {
		s.descShown = s.descPic
		s.descPic.fade(0)
	}

	b := btn.GetWidget().Rect
	w, h := s.descShown.PreferredSize()
	h = max(h, b.Dy())
	x := b.Max.X + descGap
	s.descRect = stdImage.Rect(x, b.Min.Y, x+w, b.Min.Y+h)
	if s.descShown == s.descPic {
		// Its card lines up with the button, not the shadow round that.
		s.descRect = s.descRect.Sub(crawler.SavePictureShadow)
	}

	// Each description comes in afresh: from clear, sliding in from the
	// right, as the button's text slides over to meet it.
	s.descAlpha = 0
	s.descSlide = descSlideFrom
	s.descShown.SetLocation(s.descRect.Add(stdImage.Pt(descSlideFrom, 0)))
	s.descBox.RequestRelayout()
	s.descShown.GetWidget().SetVisibility(widget.Visibility_Show)
}

// updateDescFade fades the description in, and slides it into place,
// while the cursor is over a button that has one; it fades it out, where
// it is, once the cursor leaves.
func (s *MainScreen) updateDescFade() {
	target, dur := 0.0, descFadeOut
	if s.descFor != nil {
		target, dur = 1, descFadeIn
		if s.descSlide != 0 {
			s.descSlide = ui.SlideToward(s.descSlide, 0)
			s.descShown.SetLocation(s.descRect.Add(stdImage.Pt(int(math.Round(s.descSlide)), 0)))
			s.descBox.RequestRelayout()
		}
	}
	if s.descAlpha == target {
		return
	}

	step := 1 / (dur.Seconds() * float64(ebiten.TPS()))
	if s.descAlpha < target {
		s.descAlpha = min(s.descAlpha+step, target)
	} else {
		s.descAlpha = max(s.descAlpha-step, target)
	}

	s.descText.SetColor(withAlpha(ui.MenuButtonTextColor, s.descAlpha))
	s.descShadow.SetColor(withAlpha(descShadowColor, s.descAlpha))
	if s.descPic != nil && s.descShown == s.descPic {
		s.descPic.fade(s.descAlpha)
	}
	if s.descAlpha == 0 {
		s.descShown.GetWidget().SetVisibility(widget.Visibility_Hide)
	}
}

// fitWidth returns img scaled down, keeping its proportions, to w pixels
// wide; an image no wider than w comes back as it is.
func fitWidth(img *ebiten.Image, w int) *ebiten.Image {
	b := img.Bounds()
	if b.Dx() <= w {
		return img
	}

	scale := float64(w) / float64(b.Dx())
	out := ebiten.NewImage(w, int(math.Round(float64(b.Dy())*scale)))
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(scale, scale)
	out.DrawImage(img, op)

	return out
}

// withAlpha returns c with its opacity scaled by a, from 0 to 1.
func withAlpha(c color.Color, a float64) color.NRGBA {
	n, _ := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = uint8(float64(n.A) * a)
	return n
}

// descShadowColor is a menu description's shadow: black, 25% see-through.
// descShadowOffset is how far down and right of the text it falls.
var descShadowColor = color.NRGBA{A: 0xbf}

const (
	descShadowOffset = 2
	// mainMenuWidth is the width of the main menu's buttons, and of the
	// logo above them.
	mainMenuWidth = 300
	// mainMenuLeft is the space left of the main menu.
	mainMenuLeft = 50
	// mainMenuSpacing is the space between the main menu's buttons.
	mainMenuSpacing = 5
	// mainMenuGap is the extra space between the main menu's blocks of
	// buttons: the modes, then Roster and Settings, then the rest.
	mainMenuGap = 14

	// descGap is the space between a menu button and its description.
	descGap = 12
	// descSlideFrom is how far right of its place a description starts
	// when it slides in.
	descSlideFrom = 24

	// descFadeIn and descFadeOut are how long a menu description takes to
	// appear and to go.
	descFadeIn  = 350 * time.Millisecond
	descFadeOut = 120 * time.Millisecond
)

// practiceMusicFade is how long the menu music fades out when Practice
// starts.
const practiceMusicFade = 3 * time.Second

// newScenarioScreen loads the default scenario with the given party for
// the player and starts an arena screen backed by a connected mock client.
func newScenarioScreen(ctx *game.Context, lineup party.Party) game.Screen {
	return newScenarioScreenOf(ctx, scenario.Default, lineup)
}

// newScenarioScreenOf is newScenarioScreen for the scenario with the given id.
func newScenarioScreenOf(ctx *game.Context, id scenario.ID, lineup party.Party) game.Screen {
	return startPractice(ctx, practiceGame{scenario: id, lineup: lineup})
}

// newChallengeScreen starts the challenge with the given id, from the
// Challenges screen, which its game menu then leads back to.
func newChallengeScreen(ctx *game.Context, id scenario.ID, lineup party.Party) game.Screen {
	return startPractice(ctx, practiceGame{scenario: id, lineup: lineup, challenge: true})
}

// startPractice starts pg, played locally against the bot.
func startPractice(ctx *game.Context, pg practiceGame) game.Screen {
	sc := scenario.Load(pg.scenario, pg.lineup)
	return NewArenaScreen(ctx, playOffline(ctx, sc), &pg)
}

// playOffline starts the match sc sets up on the server built into the
// client, against the bot, and returns where it stands for the arena
// screen.
func playOffline(ctx *game.Context, sc *scenario.Scenario) ds.GameSnapshot {
	// Name the player as the game server does online: by username when
	// signed in, so the game log and the results show who they are.
	if ctx.User != nil && ctx.User.Username() != "" {
		sc.P1.Name = ctx.User.Username()
	}
	// The bot plays P2, so the game log can mark it as one.
	sc.P2.IsBot = !sc.DisableBot
	session := server.NewSessionFromSnapshot(sc.Arena())
	if sc.OpenBoard {
		session.IdleAfter = 0 // in an adventure nobody waits for the player
	}

	if sc.OnSession != nil {
		sc.OnSession(session)
	}
	if !sc.DisableBot {
		b := bot.NewWithSession(sc.P2.ID, session)
		if sc.BotSeed != 0 {
			b.Seed(sc.BotSeed)
		}
		go b.Run()
	}

	mockCl := ctx.Server.SwitchToMock(session, sc.P1.ID)
	session.Start()

	for msg := range mockCl.Inbox() {
		if msg.Action == ws.NewGameAction {
			var data ds.NewGamePayload
			err := json.Unmarshal(msg.Data, &data)
			if err != nil {
				log.Fatalf("scenario: failed to unmarshal new game: %v", err)
			}
			snap := ds.GameSnapshot{
				ArenaID:                    data.ArenaID,
				Board:                      data.Board,
				UnitsQueue:                 data.Queue,
				Player:                     *data.Player,
				OpponentName:               data.Opponent,
				OpponentIsBot:              data.OpponentIsBot,
				Round:                      data.Round,
				TurnTimeSeconds:            data.TurnTimeSeconds,
				MaxPhantomAPPerUnitPerTurn: data.MaxPhantomAPPerUnitPerTurn,
				Tutorial:                   sc.Tutorial,
				HideGameLog:                sc.HideGameLog,
				HideInfoPanel:              sc.HideInfoPanel,
				HideRoundBanner:            sc.HideRoundBanner,
				SurviveRounds:              sc.SurviveRounds,
				EndScreen:                  sc.EndScreen,
				Endless:                    data.Endless,
				Offline:                    true,
				OpenBoard:                  sc.OpenBoard,
			}
			return snap
		}
	}

	log.Fatal("scenario: server closed without sending new game")
	return ds.GameSnapshot{}
}

func fetchVersion(url string, out *widget.Text) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		log.Println(err)
	}
	resp, err := http.DefaultClient.Do(req) //nolint:gosec
	if err != nil {
		out.Label = "Server: [color=" + badColor + "]unavailable[/color]"
		return
	}
	defer func() {
		err = resp.Body.Close()
		if err != nil {
			log.Println(err)
		}
	}()

	var v server.Version
	err = json.NewDecoder(resp.Body).Decode(&v)
	if err != nil {
		out.Label = "Server: [color=" + badColor + "]unavailable[/color]"
		return
	}

	var date string
	date, err = game.DisplayDateFromRFC(v.BuildDate)
	if err != nil {
		date = "invalid date"
	}

	out.Label = "Server: [link=source-server]" + v.Commit + " @ " + date + "[/link]"
}

// userBar builds the full-width translucent strip at the top of the screen
// showing "Guest [Login]" or the authenticated username on the left and the
// Feedback button on the right. Refreshed every frame in Update() via refreshUserBar.
func (s *MainScreen) userBar() *widget.Container {
	bar := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{R: 255, G: 255, B: 255, A: 50})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(8)),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionStart,
				VerticalPosition:   widget.AnchorLayoutPositionStart,
				StretchHorizontal:  true,
			}),
		),
	)

	// The user's part, on the left.
	c := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(12),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionStart,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
	)

	tf := ui.TextFace(16)
	centered := widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})

	s.guestIcon = widget.NewGraphic(
		widget.GraphicOpts.Image(asset.Icon(asset.IconUser, 24, color.White)),
		widget.GraphicOpts.WidgetOpts(centered),
	)

	s.userBarText = widget.NewText(
		widget.TextOpts.Text("", &tf, color.White),
		widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionCenter),
		widget.TextOpts.WidgetOpts(centered),
	)

	s.userBarButton = widget.NewButton(
		widget.ButtonOpts.Image(ui.ButtonImage()),
		widget.ButtonOpts.Text("Login", &tf, &widget.ButtonTextColor{
			Idle:    ui.MenuButtonTextColor,
			Hover:   ui.MenuButtonHoverTextColor,
			Pressed: ui.MenuButtonTextColor,
		}),
		widget.ButtonOpts.TextPadding(widget.NewInsetsSimple(5)),
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			s.onLoginClicked()
		}),
	)

	transparent := image.NewNineSliceColor(color.NRGBA{})
	s.userNameBtn = widget.NewButton(
		widget.ButtonOpts.Image(&widget.ButtonImage{Idle: transparent, Hover: transparent, Pressed: transparent}),
		widget.ButtonOpts.Text("", &tf, &widget.ButtonTextColor{
			Idle:    nameColor,
			Hover:   ui.LightenRGB(nameColor, 35),
			Pressed: nameColor,
		}),
		widget.ButtonOpts.TextPadding(&widget.Insets{Right: 4}),
		widget.ButtonOpts.WidgetOpts(centered),
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			s.toggleUserMenu()
		}),
	)

	// The icon is its own transparent button (ebitenui's text+image button
	// always puts the image right of the text) that opens the same menu.
	icon := asset.Icon(asset.IconUser, 24, nameColor)
	s.userIcon = widget.NewButton(
		widget.ButtonOpts.Image(&widget.ButtonImage{Idle: transparent, Hover: transparent, Pressed: transparent}),
		widget.ButtonOpts.Graphic(&widget.GraphicImage{
			Idle:    icon,
			Hover:   asset.Icon(asset.IconUser, 24, ui.LightenRGB(nameColor, 35)),
			Pressed: icon,
		}),
		widget.ButtonOpts.WidgetOpts(centered),
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			s.toggleUserMenu()
		}),
	)

	// The buttons on the right: Community Discord, then Feedback.
	right := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(8),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorLayoutPositionEnd,
			VerticalPosition:   widget.AnchorLayoutPositionCenter,
		})),
	)
	right.AddChild(barButton(asset.IconDiscord, "Community Discord", tf, func() {
		err := game.OpenLink("discord")
		if err != nil {
			fmt.Printf("open URL error: %v\n", err)
		}
	}))
	right.AddChild(barButton(asset.IconMessage, "Feedback", tf, func() {
		openFeedback(s.ctx, contentclient.FeedbackFromMainMenu, "", nil, s.ui, s.screenW, s.screenH, nil)
	}))

	// The whole bar relays out when a button's text changes, so the user's
	// part gets its new width.
	s.userBarC = bar
	bar.AddChild(c)
	bar.AddChild(right)
	c.AddChild(s.guestIcon)
	c.AddChild(s.userBarText)
	c.AddChild(s.userBarButton)
	// Icon and name sit in their own row so the gap between them is tighter
	// than the bar's spacing.
	s.userBox = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(4),
		)),
		widget.ContainerOpts.WidgetOpts(centered),
	)
	s.userBox.AddChild(s.userIcon)
	s.userBox.AddChild(s.userNameBtn)
	c.AddChild(s.userBox)

	return bar
}

// barButton is a button of the top bar: the icon left of the text, drawn
// together as one image so both light up on hover.
func barButton(icon asset.IconName, name string, tf text.Face, click func()) *widget.Button {
	label := func(clr color.Color) *ebiten.Image {
		return ui.IconLabel(asset.Icon(icon, 18, clr), name, tf, clr, 6) //nolint:mnd
	}
	idle := label(ui.MenuButtonTextColor)

	return widget.NewButton(
		widget.ButtonOpts.Image(ui.ButtonImage()),
		widget.ButtonOpts.Graphic(&widget.GraphicImage{
			Idle:    idle,
			Hover:   label(ui.MenuButtonHoverTextColor),
			Pressed: idle,
		}),
		widget.ButtonOpts.GraphicPadding(*widget.NewInsetsSimple(5)),
		widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
		})),
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) { click() }),
	)
}

// toggleUserMenu opens the dropdown under the username, or closes it if it
// is already open.
func (s *MainScreen) toggleUserMenu() {
	// A click outside the menu closes it on press; the same click then lands
	// on the username button on release. Treat that as "close", not "reopen".
	if time.Since(s.userMenuClosed) < 200*time.Millisecond {
		return
	}

	menu := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewBorderedNineSliceColor(
			color.NRGBA{R: 255, G: 255, B: 255, A: 235},
			color.NRGBA{R: 0, G: 0, B: 0, A: 80},
			1,
		)),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(4),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(6)),
		)),
	)

	var closeMenu widget.RemoveWindowFunc
	logout := ui.SecondaryButton("Logout", 16, func(_ *widget.ButtonClickedEventArgs) {
		s.usr.Logout()
		if closeMenu != nil {
			closeMenu()
		}
	})
	ui.StretchButton(logout)
	menu.AddChild(logout)

	// Anchor the menu under the icon + username pair.
	btn := s.userIcon.GetWidget().Rect.Union(s.userNameBtn.GetWidget().Rect)
	w, h := menu.PreferredSize()
	w = max(w, btn.Dx())

	win := widget.NewWindow(
		widget.WindowOpts.Contents(menu),
		widget.WindowOpts.CloseMode(widget.CLICK_OUT),
		widget.WindowOpts.Location(stdImage.Rect(btn.Min.X, btn.Max.Y, btn.Min.X+w, btn.Max.Y+h)),
		widget.WindowOpts.ClosedHandler(func(_ *widget.WindowClosedEventArgs) {
			s.userMenuClosed = time.Now()
			s.userMenuClose = nil
		}),
	)

	closeMenu = s.ui.AddWindow(win)
	s.userMenuClose = closeMenu
}

func (s *MainScreen) onLoginClicked() {
	if s.loginPending {
		return
	}
	s.loginPending = true

	s.usr.OnVerificationURI = func(uri, userCode string) {
		err := game.OpenURL(uri)
		if err != nil {
			log.Printf("open device auth URL: %v (code: %s)", err, userCode)
		}
	}
	s.usr.OnAuthError = func(err error) {
		s.loginPending = false
		log.Printf("device auth failed: %v", err)
	}

	s.usr.StartLogin()
}

// refreshUserBar syncs the top bar with the current auth state. Cheap
// enough to call unconditionally every frame from Update().
func (s *MainScreen) refreshUserBar() {
	switch s.usr.Status() {
	case user.StatusAuthenticated:
		s.loginPending = false
		s.setUserBarButtonText(s.userNameBtn, s.usr.Username())
		s.setUserBarAuthenticated(true)
	case user.StatusPendingAuth:
		s.setUserBarButtonText(s.userBarButton, "Waiting...")
		s.userBarButton.GetWidget().Disabled = true
		s.setUserBarAuthenticated(false)
	default: // StatusGuest
		s.setUserBarButtonText(s.userBarButton, "Login")
		s.userBarButton.GetWidget().Disabled = false
		s.setUserBarAuthenticated(false)
	}
}

// setUserBarButtonText changes a user-bar button's label and, if it actually
// changed, re-lays out the bar. ebitenui's Button.SetText only swaps the
// label, so without a relayout the button keeps the size of its old text.
func (s *MainScreen) setUserBarButtonText(b *widget.Button, text string) {
	if t := b.Text(); t != nil && t.Label == text {
		return
	}
	b.SetText(text)
	s.userBarC.RequestRelayout()
}

// setUserBarAuthenticated switches the bar between "Guest [Login]" and
// "[icon] username", closing the user menu when leaving the latter.
func (s *MainScreen) setUserBarAuthenticated(authenticated bool) {
	vis := func(show bool) widget.Visibility {
		if show {
			return widget.Visibility_Show
		}
		return widget.Visibility_Hide
	}

	s.userBarText.Label = "Guest"
	s.guestIcon.GetWidget().SetVisibility(vis(!authenticated))
	s.userBarText.GetWidget().SetVisibility(vis(!authenticated))
	s.userBarButton.GetWidget().SetVisibility(vis(!authenticated))
	s.userBox.GetWidget().SetVisibility(vis(authenticated))

	if !authenticated && s.userMenuClose != nil {
		s.userMenuClose()
	}
}
