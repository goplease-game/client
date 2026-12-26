package screen

import (
	"fmt"
	"image/color"
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/backdrop"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/client/screen/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	heroPickPortrait = 64
	heroPickGap      = 10
	// heroPickCardWidth fits a portrait's button and a name under it.
	heroPickCardWidth = 96
	// The details have two columns: who the hero is, heroPickWhoW wide, and how they
	// fight, heroPickHowW wide. heroPickDetailsW is the width of both.
	heroPickWhoW      = 460
	heroPickHowW      = 340
	heroPickColumnGap = 32
	heroPickDetailsW  = heroPickWhoW + heroPickColumnGap + heroPickHowW
	// heroPickBesideW is the width of what stands beside a hero's portrait.
	heroPickBesideW   = heroPickWhoW - heroPickPortraitL - heroPickPortraitGap
	heroPickPortraitL = 72
	heroPickWeapon    = 40
	// heroPickTrait and heroPickTraitGap fit the pictures of all the personalities in
	// one line.
	heroPickTrait       = 36
	heroPickTraitGap    = 6
	heroPickStatGap     = 10
	heroPickPortraitGap = 16
	// portraitButtonPad is the space coloredIconButton leaves round its icon.
	portraitButtonPad  = 4
	heroPickStatValueW = 24
	// heroPickStepButton is the diameter of the buttons that change a stat.
	heroPickStepButton = 20
	// heroPickOwnPortrait is the player's own portrait: with the pad of its button as
	// large as a preset's.
	heroPickOwnPortrait = heroPickPortraitL - 2*portraitButtonPad
	// heroPickStoryGap is on each side of the line over a hero's story.
	heroPickStoryGap  = 14
	heroPickStoryText = 16
	// heroPickStoryW and heroPickStoryLines are the size of the field for own's.
	heroPickStoryW     = heroPickDetailsW - ui.TextBoxExtraW
	heroPickStoryLines = 4
)

// heroPickLineColor is the color of the lines that part the panel.
var heroPickLineColor = color.NRGBA{R: 255, G: 255, B: 255, A: 50}

// HeroPickScreen is where an adventure starts: the player takes one of the
// built-in heroes, or makes one of their own, as in the roster. Heroes go
// down the dungeon without the arena's abilities: theirs will work another
// way. The others are met in the dungeon.
type HeroPickScreen struct {
	ui   *ebitenui.UI
	bg   backdrop.Backdrop
	ctx  *game.Context
	main *MainScreen

	presets []party.Unit
	// own is the hero of the player's own making; chosen is the index of
	// the hero shown, into presets, or len(presets) for own.
	own    party.Unit
	chosen int
	// weapons are the presets' weapons, by preset; ownWeapon is own's.
	weapons   []dungeon.ItemID
	ownWeapon dungeon.ItemID
	// ownPersonality is own's; the presets have theirs, see presetPersonality.
	ownPersonality dungeon.SkillID

	cards    *widget.Container
	details  *widget.Container
	portrait *widget.Container // own's portrait, a click opens the picker
	weapon   *widget.Container // own's weapon
	trait    *widget.Container // own's personality
	stats    *widget.Container // own's stats
	problems *widget.Text      // what keeps own from setting out
	startBtn *widget.Button

	modal            *modal
	next             game.Screen
	screenW, screenH int
}

// NewHeroPickScreen shows the heroes to start an adventure with, the first
// one chosen. Back goes to main.
func NewHeroPickScreen(ctx *game.Context, main *MainScreen) *HeroPickScreen {
	presets := adventurePresets()
	s := &HeroPickScreen{
		bg:             main.bg,
		ctx:            ctx,
		main:           main,
		presets:        presets,
		ownWeapon:      dungeon.ItemGladius,
		ownPersonality: dungeon.Personalities[0],
		own: party.Unit{
			Slot:        1,
			Portrait:    randomPortrait(presets),
			AttackType:  party.Melee,
			AttackStyle: party.Physical,
			HP:          party.BaseHP,
			ATK:         party.BaseATK,
			MP:          party.BaseMP,
		},
	}

	panel := ui.NewPanel("What brings you down here?")

	s.cards = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(len(s.presets)+1),
		widget.GridLayoutOpts.Spacing(heroPickGap, heroPickGap),
	)))
	s.details = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(heroPickDetailsW, 0)),
	)
	panel.AddContent(centered(s.cards), spacer(4), heroPickDivider(), spacer(4), s.details) //nolint:mnd

	s.startBtn = ui.PrimaryPictureButton("Open the gate", 14, "dungeon_gate_stairs.png", func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.setOut()
	})
	panel.AddControlEnd(s.startBtn)
	panel.AddControl(ui.SecondaryButton("Back", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.next = s.main
	}))

	s.ui = &ebitenui.UI{Container: panel.Build()}
	for i := range s.presets {
		s.weapons = append(s.weapons, presetWeapon(&s.presets[i]))
	}
	s.details.GetWidget().MinHeight = s.tallestDetails()
	s.choose(0)

	return s
}

// Update advances the UI and handles navigation: Esc closes the portrait
// picker, or goes back.
func (s *HeroPickScreen) Update(_ *game.Game) (game.Screen, error) {
	s.bg.Update()
	s.ui.Update()

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if s.modal == nil {
			s.ui.ClearFocus()
			return s.main, nil
		}
		s.modal.close()
	}

	if s.next != nil {
		return s.next, nil
	}

	return s, nil
}

// Draw renders the screen.
func (s *HeroPickScreen) Draw(screen *ebiten.Image) {
	s.bg.Draw(screen)
	s.ui.Draw(screen)
}

// Resize fits the backdrop to the window, and keeps its size for the
// portrait picker.
func (s *HeroPickScreen) Resize(width, height int) {
	s.bg.Resize(width, height)
	s.screenW, s.screenH = width, height
}

// hero returns the hero chosen.
func (s *HeroPickScreen) hero() *party.Unit {
	if s.chosen < len(s.presets) {
		return &s.presets[s.chosen]
	}

	return &s.own
}

// heroWeapon returns the weapon the chosen hero sets out with.
func (s *HeroPickScreen) heroWeapon() dungeon.ItemID {
	if s.chosen < len(s.presets) {
		return s.weapons[s.chosen]
	}

	return s.ownWeapon
}

// heroPersonality returns the personality of the chosen hero.
func (s *HeroPickScreen) heroPersonality() dungeon.SkillID {
	if s.chosen < len(s.presets) {
		return presetPersonality(&s.presets[s.chosen])
	}

	return s.ownPersonality
}

// choose shows hero i, len(presets) for the player's own.
func (s *HeroPickScreen) choose(i int) {
	s.chosen = i
	s.renderCards()

	s.details.RemoveChildren()
	if i < len(s.presets) {
		s.details.AddChild(presetDetails(&s.presets[i], s.weapons[i]))
	} else {
		s.details.AddChild(s.ownForm())
	}
	s.renderProblems()
}

// renderCards shows a card for every hero to choose, the chosen one
// framed, and last the player's own.
func (s *HeroPickScreen) renderCards() {
	s.cards.RemoveChildren()
	for i := range s.presets {
		s.cards.AddChild(s.card(s.presets[i].Portrait, s.presets[i].Name, i))
	}
	name := s.own.Name
	if name == "" {
		name = "Your own"
	}
	s.cards.AddChild(s.card(s.own.Portrait, name, len(s.presets)))
}

func (s *HeroPickScreen) card(portrait, name string, i int) *widget.Container {
	btn := portraitButton(portrait, heroPickPortrait, i == s.chosen, func() {
		if i != s.chosen {
			s.choose(i)
		}
	})

	c := column(4, //nolint:mnd
		centered(btn),
		centered(rosterText(ellipsize(name, 14, heroPickCardWidth), 14, leaderboardTextColor)), //nolint:mnd
	)
	c.GetWidget().MinWidth = heroPickCardWidth

	return c
}

// randomPortrait picks a portrait for the player's own hero to start with: not that of
// a built-in hero, to tell them apart in the dungeon.
func randomPortrait(presets []party.Unit) string {
	keys := slices.DeleteFunc(slices.Clone(ui.Portraits()), func(key string) bool {
		return slices.ContainsFunc(presets, func(u party.Unit) bool { return u.Portrait == key })
	})
	if len(keys) == 0 {
		return newUnitPortrait(1)
	}

	return keys[rand.IntN(len(keys))] //nolint:gosec // a face, not a secret
}

// adventurePresets returns the built-in heroes as they go down the
// dungeon: without their arena abilities, and all on one stat budget. The
// arena takes a point for fighting from afar; in the dungeon a weapon says
// how a hero fights and costs nothing, so a ranged hero gets that point
// back as HP.
func adventurePresets() []party.Unit {
	units := party.Default().Units
	for i := range units {
		u := &units[i]
		u.Abilities = nil
		if u.AttackType == party.Ranged {
			u.HP += party.HPStep
		}
		u.AttackType, u.AttackStyle = party.Melee, party.Physical
	}

	return units
}

// presetDetails shows a built-in hero: who they are, their stats and their
// personality on the left, the weapon they set out with on the right, and under them
// their story.
func presetDetails(u *party.Unit, weapon dungeon.ItemID) *widget.Container {
	details := column(heroPickStoryGap, detailsColumns(
		column(heroPickStoryGap,
			row(heroPickPortraitGap,
				widget.NewGraphic(widget.GraphicOpts.Image(ui.PortraitImage(u.Portrait, heroPickPortraitL))),
				column(4, //nolint:mnd
					rosterText(u.Name, 22, leaderboardTextColor),                                                    //nolint:mnd
					rosterText(u.Description, 14, leaderboardMutedColor, widget.TextOpts.MaxWidth(heroPickBesideW)), //nolint:mnd
					statsLine(u, nil),
				),
			),
			column(10, formLabel("Personality"), personalityInfo(presetPersonality(u), true)), //nolint:mnd
		),
		column(10, //nolint:mnd
			formLabel("Starting weapon"),
			weaponInfo(dungeon.ItemByID(weapon)),
		),
	))
	if story := heroStories[u.Name]; story != "" {
		details.AddChild(heroPickDivider(), rosterText(story, heroPickStoryText, leaderboardTextColor,
			widget.TextOpts.MaxWidth(heroPickDetailsW)))
	}

	return details
}

// ownForm is the form of the player's own hero: portrait, name,
// description, weapon, personality and stats.
func (s *HeroPickScreen) ownForm() *widget.Container {
	name := rosterInput("Your name", party.MaxNameLen, heroPickBesideW, func(text string) { //nolint:mnd
		s.own.Name = text
		s.renderCards()
		s.renderProblems()
	})
	name.SetText(s.own.Name)

	story := ui.NewFocusTextBox(heroPickStoryW, heroPickStoryLines, heroPickStoryText, party.MaxDescriptionLen, "Your story")
	story.SetText(s.own.Description)
	story.OnChange = func(text string) {
		s.own.Description = text
		s.renderProblems()
	}

	s.portrait = column(0)
	s.weapon = column(6)                                                                          //nolint:mnd
	s.trait = column(6)                                                                           //nolint:mnd
	s.stats = column(6)                                                                           //nolint:mnd
	s.problems = rosterText("", 14, rosterErrorColor, widget.TextOpts.MaxWidth(heroPickDetailsW)) //nolint:mnd
	s.renderPortrait()
	s.renderWeapon()
	s.renderPersonality()
	s.renderStats()

	columns := detailsColumns(
		column(heroPickStoryGap,
			row(heroPickPortraitGap, s.portrait, column(8, name, s.stats)), //nolint:mnd
			column(10, formLabel("Personality"), s.trait),                  //nolint:mnd
		),
		column(10, //nolint:mnd
			formLabel("Starting weapon"), s.weapon,
		),
	)

	return column(heroPickStoryGap, columns, heroPickDivider(), story, s.problems)
}

func (s *HeroPickScreen) renderPortrait() {
	s.portrait.RemoveChildren()
	s.portrait.AddChild(portraitButton(s.own.Portrait, heroPickOwnPortrait, false, func() {
		if s.modal != nil {
			return
		}
		s.modal = showPortraitPicker(s.ui, s.screenW, s.screenH, s.own.Portrait, func(key string) {
			s.own.Portrait = key
			s.renderPortrait()
			s.renderCards()
		}, func() { s.modal = nil })
	}))
}

// renderWeapon shows the base weapons to choose from for own, each with
// its card over it, the chosen one framed and told about under them.
func (s *HeroPickScreen) renderWeapon() {
	s.weapon.RemoveChildren()
	choices := row(6) //nolint:mnd
	for _, id := range dungeon.BaseWeapons {
		it := dungeon.ItemByID(id)
		choices.AddChild(coloredIconButton(asset.Image(it.Icon, heroPickWeapon), rosterSlotColor, rosterSlotHover,
			id == s.ownWeapon, false, func() { s.setWeapon(id) }, nil,
			widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.ToolTip(crawler.ItemToolTip(it)))))
	}
	s.weapon.AddChild(choices, weaponInfo(dungeon.ItemByID(s.ownWeapon)))
}

// setWeapon gives own weapon id. It costs no stats: a hero may take up a
// bow later as well as start with one, so own's budget is a melee hero's
// whatever they hold.
func (s *HeroPickScreen) setWeapon(id dungeon.ItemID) {
	s.ownWeapon = id
	s.renderWeapon()
}

// renderPersonality shows the personalities to choose from for own, each with its
// card over it, the chosen one framed and told about under them.
func (s *HeroPickScreen) renderPersonality() {
	s.trait.RemoveChildren()
	choices := row(heroPickTraitGap)
	for _, id := range dungeon.Personalities {
		sk := dungeon.SkillByID(id)
		bg := arena.AbilityCardBgColor(ability.ByID(sk.Ability))
		choices.AddChild(coloredIconButton(asset.Image(sk.Icon, heroPickTrait), bg, rosterSlotHover,
			id == s.ownPersonality, false, func() {
				s.ownPersonality = id
				s.renderPersonality()
			}, nil,
			widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.ToolTip(crawler.SkillToolTip(sk)))))
	}
	s.trait.AddChild(choices, personalityInfo(s.ownPersonality, false))
}

func (s *HeroPickScreen) renderStats() {
	s.stats.RemoveChildren()
	s.stats.AddChild(statsLine(&s.own, func() {
		s.renderStats()
		s.renderProblems()
	}))
}

// renderProblems says what keeps the chosen hero from setting out, and
// lets them only when nothing does. A built-in hero always may.
func (s *HeroPickScreen) renderProblems() {
	pp := heroProblems(s.hero())
	s.startBtn.GetWidget().Disabled = len(pp) > 0
	if s.chosen < len(s.presets) {
		return
	}

	msg := ""
	if len(pp) > 0 {
		pr := pp[0]
		// The stat budget is shown by the stats already.
		if pr.Field != "" {
			msg = fieldMessage(pr.Field, pr.Message)
		}
	}
	s.problems.Label = msg
}

// setOut starts the adventure with the chosen hero.
func (s *HeroPickScreen) setOut() {
	if len(heroProblems(s.hero())) > 0 {
		return
	}
	s.main.music.FadeOut(practiceMusicFade)
	s.next = NewCrawlerScreen(s.ctx, crawler.Hero{
		Unit: *s.hero(), Weapon: s.heroWeapon(), Personality: s.heroPersonality(),
	}, s.otherHeroes())
}

// otherHeroes returns the built-in heroes but the one chosen: those the
// player may meet in the dungeon.
func (s *HeroPickScreen) otherHeroes() []crawler.Hero {
	var others []crawler.Hero
	for i, u := range s.presets {
		if i != s.chosen {
			others = append(others, crawler.Hero{Unit: u, Weapon: s.weapons[i], Personality: presetPersonality(&u)})
		}
	}

	return others
}

// heroProblems returns what is wrong with hero u, as the roster's rules
// see it.
func heroProblems(u *party.Unit) []party.Problem {
	h := *u
	h.Slot = 1
	h.Sanitize()

	return party.CheckUnit(&h)
}

// portraitButton is a hero's portrait, size pixels, to click; a selected
// one is framed.
func portraitButton(portrait string, size int, selected bool, onClick func()) *widget.Button {
	return coloredIconButton(ui.PortraitImage(portrait, size), rosterSlotColor, rosterSlotHover, selected, false, onClick, nil)
}

// tallestDetails returns the height of the tallest details any hero has:
// the panel keeps it whichever is shown, so it does not jump. The form of
// one's own hero is measured at its tallest, with a stat point to spend
// and a problem to tell.
func (s *HeroPickScreen) tallestDetails() int {
	h := 0
	for i := range s.presets {
		_, ph := presetDetails(&s.presets[i], s.weapons[i]).PreferredSize()
		h = max(h, ph)
	}

	own, personality := s.own, s.ownPersonality
	s.own.ATK--
	s.startBtn.GetWidget().Disabled = true
	form := s.ownForm()
	s.problems.Label = "Name is required"
	_, fh := form.PreferredSize()
	for _, id := range dungeon.Personalities {
		s.ownPersonality = id
		s.renderPersonality()
		_, ph := form.PreferredSize()
		fh = max(fh, ph)
	}
	s.own, s.ownPersonality = own, personality

	return max(h, fh)
}

// presetWeapon returns the base weapon a built-in hero sets out with, one
// to suit who they are; a hero not known gets a sword.
func presetWeapon(u *party.Unit) dungeon.ItemID {
	switch u.Name {
	case "Bas":
		return dungeon.ItemGladius
	case "Grit":
		return dungeon.ItemBattleAxe
	case "Fletch":
		return dungeon.ItemLongbow
	case "Silver":
		return dungeon.ItemStiletto
	case "Mist", "July":
		return dungeon.ItemCrystalWand
	}

	return dungeon.ItemGladius
}

// presetPersonality returns the personality of a built-in hero: their passive ability
// in the arena, as it is in the dungeon.
func presetPersonality(u *party.Unit) dungeon.SkillID {
	for _, d := range party.Default().Units {
		if d.Name == u.Name {
			return dungeon.PersonalityOf(d.Abilities[party.Passive])
		}
	}

	return ""
}

// personalityInfo tells about a personality: its name and what it does, beside its
// picture if picture is set.
func personalityInfo(id dungeon.SkillID, picture bool) *widget.Container {
	sk := dungeon.SkillByID(id)
	if sk == nil {
		return row(0)
	}
	w := heroPickWhoW
	if picture {
		w -= heroPickWeapon + 10 //nolint:mnd
	}
	about := column(2, //nolint:mnd
		rosterText(sk.Name, 16, leaderboardTextColor),                                               //nolint:mnd
		rosterText(sk.Description, 13, leaderboardMutedColor, widget.TextOpts.MaxWidth(float64(w))), //nolint:mnd
	)
	if !picture {
		return about
	}

	return row(10, abilityTile(ability.ByID(sk.Ability), heroPickWeapon, heroPickWeapon-2*portraitButtonPad), about) //nolint:mnd
}

// weaponInfo tells about a weapon: its picture and name, how it is held
// and used. Its picture shows the weapon's card, with the skill it gives.
func weaponInfo(it *dungeon.Item) *widget.Container {
	c := column(2, //nolint:mnd
		rosterText(it.Name, 16, leaderboardTextColor),              //nolint:mnd
		rosterText(crawler.HowHeld(it), 13, leaderboardMutedColor), //nolint:mnd
	)

	return row(10, //nolint:mnd
		centered(widget.NewGraphic(
			widget.GraphicOpts.Image(asset.Image(it.Icon, heroPickWeapon)),
			widget.GraphicOpts.WidgetOpts(widget.WidgetOpts.ToolTip(crawler.ItemToolTip(it))),
		)),
		centered(c),
	)
}

// detailsColumns puts a hero's details side by side: who they are on the
// left, how they fight on the right.
func detailsColumns(who widget.PreferredSizeLocateableWidget, how *widget.Container) *widget.Container {
	who.GetWidget().MinWidth = heroPickWhoW
	how.GetWidget().MinWidth = heroPickHowW

	return row(heroPickColumnGap, who, how)
}

// heroPickDivider is a thin line across the panel.
func heroPickDivider() *widget.Container {
	return widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceColor(heroPickLineColor)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(0, 1),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	)
}

// statsLine shows a hero's stats in one line: each stat's icon, name and
// value. Given changed, each value has a minus and a plus to move points
// between stats, changed runs after each move, and what is left to spend
// is told under the line.
func statsLine(u *party.Unit, changed func()) *widget.Container {
	line := row(heroPickStatGap)
	c := column(6, line) //nolint:mnd

	canSpend := changed != nil && u.Weight() < 0
	add := func(icon, label string, field *int, step int, canDown, canUp bool) {
		val := fixedWidth(rosterText(strconv.Itoa(*field), 18, leaderboardTextColor, //nolint:mnd
			widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter)), heroPickStatValueW)
		stat := row(2, //nolint:mnd
			centered(widget.NewGraphic(widget.GraphicOpts.Image(asset.Image(icon, unitStatIconSize)))),
			centered(rosterText(label, 16, leaderboardTextColor)), //nolint:mnd
		)
		if changed == nil {
			stat.AddChild(centered(val))
			line.AddChild(stat)

			return
		}
		button := func(text string, d int, show bool) *widget.Button {
			b := ui.RoundButton(text, 14, heroPickStepButton, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
				*field += d
				changed()
			})
			if !show {
				b.GetWidget().SetVisibility(widget.Visibility_Hide_Blocking)
			}

			return b
		}
		stat.AddChild(centered(button("−", -step, canDown)), centered(val), centered(button("+", step, canUp)))
		line.AddChild(stat)
	}
	add("heart.png", "HP", &u.HP, party.HPStep, u.HP-party.HPStep >= party.MinHP, canSpend)
	add("hit.png", "ATK", &u.ATK, 1, u.ATK > party.MinATK, canSpend)
	add("walk.png", "MP", &u.MP, 1, u.MP > party.MinMP, canSpend && u.MP < party.MaxMP)

	if changed != nil {
		switch w := u.Weight(); {
		case w > 0:
			c.AddChild(rosterText(fmt.Sprintf("Over budget by %d point(s): lower a stat.", w), 14, rosterErrorColor)) //nolint:mnd
		case w < 0:
			c.AddChild(rosterText(fmt.Sprintf("Available stat points: %d", -w), 14, rosterSelectedColor)) //nolint:mnd
		}
	}

	return c
}
