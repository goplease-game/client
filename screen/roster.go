package screen

import (
	"context"
	"errors"
	"log"
	"slices"
	"strconv"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/backdrop"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/client/user"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	rosterWidth = 900
	// rosterListWidth leaves room for the list's scroll bar.
	rosterListWidth  = rosterWidth - ui.ScrollSliderWidth - ui.ScrollSliderGap
	rosterCheckSize  = 22
	rosterCheckGap   = 8
	rosterRowPadding = 14 // inside a party row
	rosterRowSpacing = 14 // between party rows
	rosterRowGap     = 14 // between the name, the text and the buttons
	rosterCardGap    = 8  // between hero cards
	// rosterPanelChrome is the height the panel takes around the list:
	// title (~65), content padding (~55), buttons (~66), frame (10),
	// shadow (40) and a small margin to the window edges.
	rosterPanelChrome = 256
)

// RosterScreen lists the player's parties: which one they play, and
// buttons to create, edit and delete them. Guests see the default party.
type RosterScreen struct {
	ui         *ebitenui.UI
	bg         backdrop.Backdrop
	nextScreen game.Screen
	prevScreen game.Screen
	main       *MainScreen // owns the menu music, which Practice fades out

	ctx  *game.Context
	jobs *jobs

	defaultParty *contentclient.Party
	parties      []contentclient.Party
	limit        int
	abilities    []contentclient.Ability
	loading      bool
	// offline says why the roster shows only the game's own default party,
	// when the server could not be reached; "" when it was.
	offline string

	// confirmDelete is the party whose Delete was clicked once; a second
	// click deletes it.
	confirmDelete string

	list   *widget.Container
	scroll *ui.ScrollArea
	status *widget.Text
	count  *widget.Text // "N of 3" in the title bar
	newBtn *widget.Button

	// details is the open hero details window, nil when there is none.
	details          *modal
	screenW, screenH int
}

// NewRosterScreen creates the roster screen and starts loading the parties
// and the ability catalog. Back returns to prevScreen.
func NewRosterScreen(ctx *game.Context, prevScreen *MainScreen) *RosterScreen {
	s := &RosterScreen{
		prevScreen: prevScreen,
		main:       prevScreen,
		bg:         prevScreen.bg,
		ctx:        ctx,
		jobs:       newJobs(),
	}

	panel := ui.NewPanel("Roster")

	s.count = rosterText("", 20, rosterTitleColor)
	panel.TitleAside(s.count)

	s.status = rosterText("", 16, leaderboardMutedColor, widget.TextOpts.MaxWidth(rosterWidth))
	s.list = column(rosterRowSpacing)
	s.scroll = ui.NewScrollArea(s.list, rosterListWidth)

	panel.AddContent(s.status, s.scroll.Root)

	s.newBtn = ui.SecondaryButton("New party", 14, func(_ *widget.ButtonClickedEventArgs) {
		s.createParty()
	})
	panel.AddControl(s.newBtn)
	panel.AddControl(ui.SecondaryButton("Back", 14, func(_ *widget.ButtonClickedEventArgs) {
		s.nextScreen = s.prevScreen
	}))

	s.ui = &ebitenui.UI{Container: panel.Build()}

	s.load()

	return s
}

// Update advances the UI, applies finished requests and handles navigation.
func (s *RosterScreen) Update(_ *game.Game) (game.Screen, error) {
	s.bg.Update()
	s.jobs.apply()
	s.ui.Update()
	if s.scroll.Fit() {
		s.ui.Container.RequestRelayout()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if s.details == nil {
			return s.prevScreen, nil
		}
		s.details.close()
	}

	if s.nextScreen != nil {
		next := s.nextScreen
		s.nextScreen = nil
		return next, nil
	}

	return s, nil
}

// Draw renders the roster screen.
func (s *RosterScreen) Draw(screen *ebiten.Image) {
	s.bg.Draw(screen)
	s.ui.Draw(screen)
}

// Resize updates the backdrop dimensions when the window is resized, and
// lets the list take the height the rest of the panel leaves.
func (s *RosterScreen) Resize(width, height int) {
	s.bg.Resize(width, height)
	s.screenW, s.screenH = width, height
	s.scroll.SetMaxHeight(height - rosterPanelChrome)
	s.ui.Container.RequestRelayout()
}

func (s *RosterScreen) signedIn() bool {
	return s.ctx.User.Status() == user.StatusAuthenticated
}

// load fetches the default party, the catalog and, for a signed-in player,
// their parties.
func (s *RosterScreen) load() {
	s.loading = true
	s.render()

	signedIn, token := s.signedIn(), s.ctx.User.Token()
	content := s.ctx.Content

	s.jobs.run(func(ctx context.Context) func() {
		def, abilities, err := fetchCatalog(ctx, content)
		if err != nil {
			// The game runs without the server: the default party and the
			// abilities are its own, so the roster shows them still.
			return s.loadFailed(err)
		}

		var mine *contentclient.UserParties
		if signedIn {
			mine, err = content.Parties(ctx, token)
			if err != nil {
				return s.loadFailed(err)
			}
		}

		return func() {
			s.loading = false
			s.offline = ""
			s.defaultParty = def
			s.abilities = abilities
			if mine != nil {
				s.parties, s.limit = mine.Parties, mine.Limit
			}
			s.render()
		}
	})
}

// fetchCatalog fetches the default party and the ability catalog.
func fetchCatalog(ctx context.Context, content *contentclient.Client) (*contentclient.Party, []contentclient.Ability, error) {
	def, err := content.DefaultParty(ctx)
	if err != nil {
		return nil, nil, err
	}

	abilities, err := content.Abilities(ctx)
	if err != nil {
		return nil, nil, err
	}

	return def, abilities, nil
}

// loadFailed shows the default party, which the game has without the
// server, and says why the player's own parties are missing.
func (s *RosterScreen) loadFailed(err error) func() {
	return func() {
		log.Printf("[roster] load: %v", err)
		s.loading = false
		s.offline = offlineText(err)
		s.defaultParty = contentclient.LocalDefaultParty()
		s.abilities = contentclient.LocalAbilities()
		s.parties, s.limit = nil, 0
		s.render()
	}
}

// offlineText says why the roster shows only the default party: the
// server could not be reached, or turned the request down.
func offlineText(err error) string {
	if errors.Is(err, contentclient.ErrUnauthorized) {
		return requestErrorText("see your parties", err) + " Until then you play the " + party.DefaultName + "."
	}

	return "Could not connect to the server, so your own parties are not shown. You can still play the " +
		party.DefaultName + "."
}

// render rebuilds the list from the loaded parties.
func (s *RosterScreen) render() {
	s.list.RemoveChildren()
	s.newBtn.GetWidget().Disabled = true

	s.count.Label = ""
	if !s.loading && s.signedIn() && s.limit > 0 {
		s.count.Label = strconv.Itoa(len(s.parties)) + " of " + strconv.Itoa(s.limit)
	}

	if s.loading {
		s.status.Label = "Loading…"
		return
	}

	switch {
	case s.offline != "":
		s.status.Label = s.offline
	case !s.signedIn():
		s.status.Label = "Sign in to build up to three parties of your own. Until then you play the " + party.DefaultName + "."
	case len(s.parties) == 0:
		s.status.Label = "Build a party of six heroes: pick their looks, stats and abilities."
	default:
		s.status.Label = ""
	}
	s.status.GetWidget().SetVisibility(widget.Visibility_Show)
	if s.status.Label == "" {
		s.status.GetWidget().SetVisibility(widget.Visibility_Hide)
	}

	for _, p := range s.listed() {
		s.list.AddChild(s.partyRow(p))
	}

	s.newBtn.GetWidget().Disabled = !s.signedIn() || s.defaultParty == nil || len(s.parties) >= s.limit
}

// listed returns the parties in list order: the one the player plays
// first, so the list never hides it, then the default party and the
// player's own in the order they were made.
func (s *RosterScreen) listed() []contentclient.Party {
	all := make([]contentclient.Party, 0, len(s.parties)+1)
	if s.defaultParty != nil {
		all = append(all, *s.defaultParty)
	}
	all = append(all, s.parties...)

	slices.SortStableFunc(all, func(a, b contentclient.Party) int {
		switch {
		case s.playing(a) && !s.playing(b):
			return -1
		case s.playing(b) && !s.playing(a):
			return 1
		default:
			return 0
		}
	})

	return all
}

// playing tells whether p is the party the player plays now.
func (s *RosterScreen) playing(p contentclient.Party) bool {
	if p.IsDefault {
		return s.ctx.User.Party() == ""
	}

	return s.ctx.User.Party() == p.ID
}

// partyRow shows a party: its heroes, name and state, with its buttons.
func (s *RosterScreen) partyRow(p contentclient.Party) *widget.Container {
	bg := image.NewNineSliceColor(rosterSlotColor)
	if s.playing(p) {
		bg = image.NewBorderedNineSliceColor(rosterSlotColor, rosterSelectedColor, 2) //nolint:mnd
	}

	c := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(bg),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(12), //nolint:mnd
			widget.RowLayoutOpts.Padding(&widget.Insets{
				Left: rosterRowPadding, Right: rosterRowPadding, Top: 10, Bottom: rosterRowPadding,
			}),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(rosterListWidth, 0),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	)

	c.AddChild(s.partyHeader(p), s.heroCards(p))

	return c
}

// partyHeader is the top of a party row: the name with the
// description, or what keeps the party out of battle, under it, and the
// buttons on the right.
func (s *RosterScreen) partyHeader(p contentclient.Party) *widget.Container {
	header := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)

	buttons := s.partyButtons(p)
	buttons.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionEnd,
		VerticalPosition:   widget.AnchorLayoutPositionCenter,
	}

	// The name and the line under it get the room the buttons leave.
	buttonsW, _ := buttons.PreferredSize()
	textW := rosterListWidth - rosterRowPadding*2 - buttonsW - rosterRowGap

	// The party being played gets a check before its name, both in gold.
	var name widget.PreferredSizeLocateableWidget = rosterText(ellipsize(p.Name, 20, textW), 20, leaderboardTextColor) //nolint:mnd
	if s.playing(p) {
		nameW := textW - rosterCheckSize - rosterCheckGap
		name = row(rosterCheckGap,
			centered(widget.NewGraphic(widget.GraphicOpts.Image(asset.Icon(asset.IconCheck, rosterCheckSize, rosterSelectedColor)))),
			centered(rosterText(ellipsize(p.Name, 20, nameW), 20, rosterSelectedColor)), //nolint:mnd
		)
	}

	state := rosterText(ellipsize(p.Description, 14, textW), 14, leaderboardMutedColor) //nolint:mnd
	if !p.Valid {
		state = rosterText(ellipsize("Not ready: "+firstProblem(p), 14, textW), 14, rosterErrorColor) //nolint:mnd
	}

	left := column(4, name, state) //nolint:mnd
	left.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionStart,
		VerticalPosition:   widget.AnchorLayoutPositionCenter,
	}

	header.AddChild(left, buttons)

	return header
}

// showHero opens the details of hero u over the roster.
func (s *RosterScreen) showHero(u *contentclient.PartyUnit) {
	if s.details != nil {
		return
	}
	s.details = openHeroDetails(u, s.abilities, s.ui, s.screenW, s.screenH, func() { s.details = nil })
}

// heroCards shows the party's six slots as compact hero cards. Clicking a
// hero opens its details.
func (s *RosterScreen) heroCards(p contentclient.Party) *widget.Container {
	width := (rosterListWidth - rosterRowPadding*2 - rosterCardGap*(party.Size-1)) / party.Size

	cards := row(rosterCardGap)
	for slot := 1; slot <= party.Size; slot++ {
		u := unitInSlot(p, slot)
		cards.AddChild(smallHeroCard(u, width, func() { s.showHero(u) }))
	}

	return cards
}

// partyButtons are the row's buttons: Practice for a ready party, Edit and
// Delete for the player's own, and Select or a check mark on the one they
// play.
func (s *RosterScreen) partyButtons(p contentclient.Party) *widget.Container {
	buttons := row(8) //nolint:mnd

	if p.Valid {
		buttons.AddChild(centered(ui.FlatButton("Practice", 14, func(_ *widget.ButtonClickedEventArgs) {
			s.practice(p)
		})))
	}

	if !p.IsDefault {
		buttons.AddChild(centered(ui.FlatButton("Edit", 14, func(_ *widget.ButtonClickedEventArgs) {
			s.edit(p)
		})))

		label := "Delete"
		if s.confirmDelete == p.ID {
			label = "Sure?"
		}
		buttons.AddChild(centered(ui.FlatButton(label, 14, func(_ *widget.ButtonClickedEventArgs) {
			s.deleteParty(p)
		})))
	}

	// The playing party is marked by its name, not here.
	switch {
	case s.playing(p):
	case p.Valid:
		buttons.AddChild(centered(ui.FlatButton("Select", 14, func(_ *widget.ButtonClickedEventArgs) {
			s.choose(p)
		})))
	}

	return buttons
}

// practice starts a practice match against the bot with p.
func (s *RosterScreen) practice(p contentclient.Party) {
	s.main.music.FadeOut(practiceMusicFade)
	s.nextScreen = newScenarioScreen(s.ctx, p.Lineup())
}

// unitInSlot returns the party's unit in slot, or nil.
func unitInSlot(p contentclient.Party, slot int) *contentclient.PartyUnit {
	for i := range p.Units {
		if p.Units[i].Slot == slot {
			return &p.Units[i]
		}
	}

	return nil
}

// firstProblem names what keeps the party out of battle.
func firstProblem(p contentclient.Party) string {
	if len(p.Problems) == 0 {
		return "unknown problem"
	}

	more := ""
	if n := len(p.Problems) - 1; n > 0 {
		more = " (+" + strconv.Itoa(n) + " more)"
	}

	return problemText(p.Problems[0], p) + more
}

// choose makes p the party the player plays.
func (s *RosterScreen) choose(p contentclient.Party) {
	s.ctx.User.SetParty(&p)
	s.render()
	// The chosen party moves to the top; show it there.
	s.scroll.ToTop()
}

// edit opens the party editor.
func (s *RosterScreen) edit(p contentclient.Party) {
	s.confirmDelete = ""
	s.nextScreen = NewPartyScreen(s.ctx, s, p)
}

// updated takes a party changed in the editor.
func (s *RosterScreen) updated(p contentclient.Party) {
	for i := range s.parties {
		if s.parties[i].ID == p.ID {
			s.parties[i] = p
		}
	}

	// The played party keeps its new heroes, or falls back to the default
	// one if it broke.
	if s.ctx.User.Party() == p.ID {
		if p.Valid {
			s.ctx.User.SetParty(&p)
		} else {
			s.ctx.User.SetParty(nil)
		}
	}

	s.render()
}

func (s *RosterScreen) createParty() {
	s.newBtn.GetWidget().Disabled = true
	token := s.ctx.User.Token()
	content := s.ctx.Content

	s.jobs.run(func(ctx context.Context) func() {
		p, err := content.CreateParty(ctx, token)
		return func() {
			if err != nil {
				log.Printf("[roster] create party: %v", err)
				s.render()
				s.status.Label = requestErrorText("create a party", err)
				return
			}

			s.parties = append(s.parties, *p)
			s.render()
			s.edit(*p)
		}
	})
}

func (s *RosterScreen) deleteParty(p contentclient.Party) {
	if s.confirmDelete != p.ID {
		s.confirmDelete = p.ID
		s.render()
		return
	}

	s.confirmDelete = ""
	token := s.ctx.User.Token()
	content := s.ctx.Content

	s.jobs.run(func(ctx context.Context) func() {
		err := content.DeleteParty(ctx, token, p.ID)
		return func() {
			if err != nil {
				log.Printf("[roster] delete party: %v", err)
				s.render()
				s.status.Label = requestErrorText("delete the party", err)
				return
			}

			for i := range s.parties {
				if s.parties[i].ID == p.ID {
					s.parties = append(s.parties[:i], s.parties[i+1:]...)
					break
				}
			}
			if s.ctx.User.Party() == p.ID {
				s.ctx.User.SetParty(nil)
			}
			s.render()
		}
	})
}
