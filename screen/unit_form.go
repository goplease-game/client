package screen

import (
	"context"
	"fmt"
	"log"
	"maps"
	"strconv"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/backdrop"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	unitFormLeftWidth  = 340
	unitFormRightWidth = 500
	unitFormGap        = 24
	unitFormWidth      = unitFormLeftWidth + unitFormGap + unitFormRightWidth
	unitNameWidth      = 300
	unitPortraitSize   = 72
	unitSlotIconSize   = 52
	// unitListMinHeight is how short the ability list may get on a small
	// window; it grows to fill the rest of the screen.
	unitListMinHeight = 160
	// unitScreenMargin keeps the panel's shadow off the screen edges.
	unitScreenMargin = 10
	// unitConfirmWidth is the widest the remove confirmation's text gets.
	unitConfirmWidth   = 420
	unitStatLabelWidth = 44
	unitStatValueWidth = 30
	// unitStatIconSize matches the stat icons in the arena tooltips.
	unitStatIconSize = 18
)

// UnitScreen edits the hero in one slot of a party: name, description,
// portrait, attack, stats and abilities. Saving sends the hero to the
// content server, which checks it again.
type UnitScreen struct {
	ui         *ebitenui.UI
	bg         backdrop.Backdrop
	nextScreen game.Screen
	partyScr   *PartyScreen

	ctx  *game.Context
	jobs *jobs

	// unit is the working copy; existing tells whether the slot was filled.
	unit     party.Unit
	existing bool
	// pick is the ability slot that a click in the catalog fills.
	pick party.Slot

	abilities map[ability.ID]contentclient.Ability

	portrait  *widget.Container
	attack    *widget.Container
	stats     *widget.Container
	slots     *widget.Container
	catalog   *widget.Container
	list      *ui.ScrollArea       // scrolls the catalog
	tabs      *widget.Container // the tag filter above the catalog
	// filter is the tag the catalog shows, "" for all abilities.
	filter ability.Tag
	panel     *widget.Container // the panel itself, to measure it
	body      *widget.Container // the two columns under the header
	problems  *widget.Text
	saveBtn   *widget.Button
	removeBtn *widget.Button

	// modal is the open window (portrait picker or remove confirmation),
	// nil when there is none.
	modal *modal

	// lastClickID and lastClickAt are the last click on an ability slot,
	// to tell a double click.
	lastClickID      ability.ID
	lastClickAt      time.Time
	screenW, screenH int
}

// NewUnitScreen creates the editor for the given slot of the party shown
// on partyScr. An empty slot starts from a balanced melee hero.
func NewUnitScreen(ctx *game.Context, partyScr *PartyScreen, slot int) *UnitScreen {
	s := &UnitScreen{
		partyScr:  partyScr,
		bg:        partyScr.bg,
		ctx:       ctx,
		jobs:      newJobs(),
		pick:      party.Active1,
		abilities: make(map[ability.ID]contentclient.Ability),
	}

	for _, a := range partyScr.roster.abilities {
		s.abilities[a.ID] = a
	}

	if u := unitInSlot(partyScr.party, slot); u != nil {
		s.unit = u.Unit
		s.unit.Abilities = maps.Clone(u.Abilities)
		s.existing = true
	} else {
		s.unit = party.Unit{
			Slot:        slot,
			Portrait:    newUnitPortrait(slot),
			AttackType:  party.Melee,
			AttackStyle: party.Physical,
			HP:          party.BaseHP,
			ATK:         party.BaseATK,
			MP:          party.BaseMP,
		}
	}
	if s.unit.Abilities == nil {
		s.unit.Abilities = make(map[party.Slot]ability.ID)
	}
	s.pick = s.firstEmptySlot()

	title := fmt.Sprintf("%s · slot %d", partyScr.party.Name, slot)
	panel := ui.NewPanel(title)

	// Who the hero is goes on top; how it fights below, with the build on
	// the left and the abilities on the right. The problems sit apart from
	// the form, so they do not read as part of the stats.
	s.body = row(unitFormGap, s.buildColumn(), s.abilitiesColumn())
	s.problems = rosterText("", 14, rosterErrorColor, widget.TextOpts.MaxWidth(unitFormWidth))
	panel.AddContent(column(12, //nolint:mnd
		s.header(),
		s.body,
		s.problems,
	))

	s.saveBtn = ui.SecondaryButton("Save", 14, func(_ *widget.ButtonClickedEventArgs) {
		s.save()
	})
	s.removeBtn = ui.SecondaryButton("Remove hero", 14, func(_ *widget.ButtonClickedEventArgs) {
		s.confirmRemove()
	})
	s.removeBtn.GetWidget().Disabled = !s.existing

	panel.AddControl(s.saveBtn, s.removeBtn)
	panel.AddControl(ui.SecondaryButton("Back", 14, func(_ *widget.ButtonClickedEventArgs) {
		s.nextScreen = s.partyScr
	}))

	root := panel.Build()
	s.panel = root.Children()[0].(*widget.Container) //nolint:forcetypeassert // Panel.Build wraps the panel in one container
	s.ui = &ebitenui.UI{Container: root}

	s.render()

	return s
}

// Update advances the UI, applies finished requests and handles navigation.
func (s *UnitScreen) Update(_ *game.Game) (game.Screen, error) {
	s.bg.Update()
	s.jobs.apply()
	s.ui.Update()

	if s.fillHeight() || s.list.Fit() {
		s.ui.Container.RequestRelayout()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if s.modal == nil {
			return s.partyScr, nil
		}
		s.modal.close()
	}

	if s.nextScreen != nil {
		next := s.nextScreen
		s.nextScreen = nil
		return next, nil
	}

	return s, nil
}

// Draw renders the unit editor.
func (s *UnitScreen) Draw(screen *ebiten.Image) {
	s.bg.Draw(screen)
	s.ui.Draw(screen)
}

// Resize updates the backdrop dimensions when the window is resized.
func (s *UnitScreen) Resize(width, height int) {
	s.bg.Resize(width, height)
	s.screenW, s.screenH = width, height
}

// fillHeight lets the ability list grow up to whatever height the screen
// has left, so a big window shows more abilities at once; a short list
// stays short and the panel shrinks around it. It reports whether
// the list's maximum height changed.
func (s *UnitScreen) fillHeight() bool {
	if s.screenH == 0 {
		return false
	}
	_, panelH := s.panel.PreferredSize()
	// The list sets the height of the columns only when it is the taller
	// one, so measure the panel without them: the list may have the rest.
	_, bodyH := s.body.PreferredSize()
	h := max(s.screenH-unitScreenMargin*2-(panelH-bodyH), unitListMinHeight)
	if h == s.list.MaxHeight() {
		return false
	}
	s.list.SetMaxHeight(h)

	return true
}

// header is who the hero is: the portrait, which opens the picker on a
// click, beside the name and the description.
func (s *UnitScreen) header() *widget.Container {
	name := rosterInput("Hero name", party.MaxNameLen, unitNameWidth, func(text string) {
		s.unit.Name = text
		s.renderProblems()
	})
	name.SetText(s.unit.Name)

	descW := unitFormWidth - unitPortraitSize - 8 - 16 //nolint:mnd
	desc := rosterInput("A line about the hero (optional)", party.MaxDescriptionLen, descW, func(text string) {
		s.unit.Description = text
	})
	desc.SetText(s.unit.Description)

	s.portrait = column(4) //nolint:mnd

	return row(16, //nolint:mnd
		s.portrait,
		column(10, name, desc), //nolint:mnd
	)
}

// buildColumn is how the hero fights: the ability slots, the attack type
// and the stats.
func (s *UnitScreen) buildColumn() *widget.Container {
	s.slots = row(8)     //nolint:mnd
	s.attack = column(6) //nolint:mnd
	s.stats = column(12) //nolint:mnd

	c := column(8, //nolint:mnd
		formLabel("Abilities"), s.slots,
		spacer(8), //nolint:mnd
		formLabel("Attack"), s.attack,
		spacer(8), //nolint:mnd
		formLabel("Stats"), s.stats,
	)
	c.GetWidget().MinWidth = unitFormLeftWidth

	return c
}

// abilitiesColumn is the list to fill the picked slot from.
func (s *UnitScreen) abilitiesColumn() *widget.Container {
	s.catalog = column(6) //nolint:mnd
	s.list = ui.NewScrollArea(s.catalog, unitCatalogWidth)
	s.list.SetMaxHeight(unitListMinHeight)
	s.tabs = row(3) //nolint:mnd

	// No gap under the tabs: the selected one is the top of the list.
	c := column(0, s.tabs, s.list.Root)
	c.GetWidget().MinWidth = unitFormRightWidth

	return c
}

// spacer is an empty gap of h pixels in a column.
func spacer(h int) *widget.Container {
	return widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(0, h)))
}

func formLabel(label string) *widget.Text {
	return rosterText(label, 14, leaderboardTextColor)
}

// render rebuilds every part that depends on the unit's choices.
func (s *UnitScreen) render() {
	s.renderPortrait()
	s.renderAttack()
	s.renderStats()
	s.renderSlots()
	s.renderTabs()
	s.renderCatalog()
	s.renderProblems()
}

// renderPortrait shows the hero's portrait; a click opens the picker.
func (s *UnitScreen) renderPortrait() {
	s.portrait.RemoveChildren()
	s.portrait.AddChild(
		iconButton(ui.PortraitImage(s.unit.Portrait, unitPortraitSize), false, false, s.openPortraitPicker, nil),
	)
}

func (s *UnitScreen) renderAttack() {
	s.attack.RemoveChildren()

	types := row(3, //nolint:mnd
		choiceButton("Melee", s.unit.AttackType == party.Melee, func() { s.setAttackType(party.Melee) }),
		choiceButton("Ranged", s.unit.AttackType == party.Ranged, func() { s.setAttackType(party.Ranged) }),
	)
	s.attack.AddChild(types)

	if s.unit.AttackType != party.Ranged {
		s.attack.AddChild(rosterText("Range 1. Melee heroes strike adjacent enemies.", 13, leaderboardMutedColor))
		return
	}

	s.attack.AddChild(rosterText(fmt.Sprintf("Range %d, costs one stat point.", party.RangedRange),
		13, leaderboardMutedColor, widget.TextOpts.MaxWidth(unitFormLeftWidth))) //nolint:mnd
}

// switchAttackStyle is a click on the Basic slot: a ranged hero's attack
// switches between physical and magic, which only changes the looks.
// Melee heroes have one style.
func (s *UnitScreen) switchAttackStyle() {
	if s.unit.AttackType != party.Ranged {
		return
	}
	if s.unit.AttackStyle == party.Magic {
		s.unit.AttackStyle = party.Physical
	} else {
		s.unit.AttackStyle = party.Magic
	}
	s.renderSlots()
}

// setAttackType switches melee and ranged, dropping the abilities the new
// type cannot use.
func (s *UnitScreen) setAttackType(t party.AttackType) {
	s.unit.AttackType = t
	if t == party.Melee {
		s.unit.AttackStyle = party.Physical
	}

	for slot, id := range s.unit.Abilities {
		if !s.fits(id) {
			delete(s.unit.Abilities, slot)
		}
	}

	s.render()
}

func (s *UnitScreen) renderStats() {
	s.stats.RemoveChildren()
	fillStats(s.stats, &s.unit, func() {
		s.renderStats()
		s.renderProblems()
	})
}

// fillStats adds the stat steppers of u to c, and how many points are left
// to spend. A click on a stepper changes u, then calls changed. A nil
// changed shows the stats without the steppers' buttons.
func fillStats(c *widget.Container, u *party.Unit, changed func()) {
	steppers := column(4) //nolint:mnd
	c.AddChild(steppers)

	// A point is free to spend only while the hero is under budget.
	canSpend := changed != nil && u.Weight() < 0
	canLower := func(ok bool) bool { return changed != nil && ok }
	set := func(field *int) func(int) {
		return func(v int) {
			*field = v
			changed()
		}
	}
	steppers.AddChild(statStepper("heart.png", "HP", u.HP, party.HPStep,
		canLower(u.HP-party.HPStep >= party.MinHP), canSpend, set(&u.HP)))
	steppers.AddChild(statStepper("hit.png", "ATK", u.ATK, 1,
		canLower(u.ATK > party.MinATK), canSpend, set(&u.ATK)))
	steppers.AddChild(statStepper("walk.png", "MP", u.MP, 1,
		canLower(u.MP > party.MinMP), canSpend && u.MP < party.MaxMP, set(&u.MP)))

	if changed == nil {
		return
	}
	// Nothing to say when every point is spent.
	switch w := u.Weight(); {
	case w > 0:
		c.AddChild(rosterText(fmt.Sprintf("Over budget by %d point(s): lower a stat.", w), 14, rosterErrorColor))
	case w < 0:
		c.AddChild(rosterText(fmt.Sprintf("Available stat points: %d", -w), 14, rosterSelectedColor))
	}
}

// statStepper is a stat row: the arena's icon for the stat, label, minus,
// value, plus. Minus shows only when the stat can go down, plus only when
// it can go up; a hidden button keeps its place so the value does not
// move. A click calls set with the new value.
func statStepper(icon, label string, value, step int, canDown, canUp bool, set func(int)) *widget.Container {
	change := func(d int) func(*widget.ButtonClickedEventArgs) {
		return func(_ *widget.ButtonClickedEventArgs) {
			set(value + d)
		}
	}

	val := fixedWidth(rosterText(strconv.Itoa(value), 18, leaderboardTextColor,
		widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter)), unitStatValueWidth)

	button := func(text string, d int, show bool) *widget.Button {
		b := ui.TightButton(text, 14, change(d)) //nolint:mnd
		if !show {
			b.GetWidget().SetVisibility(widget.Visibility_Hide_Blocking)
		}

		return b
	}

	return row(6, //nolint:mnd
		centered(widget.NewGraphic(widget.GraphicOpts.Image(asset.Image(icon, unitStatIconSize)))),
		centered(fixedWidth(rosterText(label, 16, leaderboardTextColor), unitStatLabelWidth)),
		row(2, //nolint:mnd
			centered(button("−", -step, canDown)),
			centered(val),
			centered(button("+", step, canUp)),
		),
	)
}

func (s *UnitScreen) renderSlots() {
	s.slots.RemoveChildren()

	basic := s.unit.BasicAttack()
	s.slots.AddChild(s.slotView("Basic", s.abilitySlotButton(basic, false, s.switchAttackStyle, nil)))

	for _, slot := range party.Slots {
		id, filled := s.unit.Abilities[slot]

		var btn *widget.Button
		if filled {
			btn = s.abilitySlotButton(id, slot == s.pick, func() { s.choosePick(slot) }, func() { s.clearSlot(slot) })
		} else {
			btn = iconButton(emptySlotIcon(), slot == s.pick, false, func() { s.choosePick(slot) }, nil)
		}

		s.slots.AddChild(s.slotView(slotLabel(string(slot)), btn))
	}
}

// slotView puts a caption under an ability slot.
func (s *UnitScreen) slotView(label string, btn *widget.Button) *widget.Container {
	caption := rosterText(label, 12, leaderboardMutedColor) //nolint:mnd
	caption.GetWidget().LayoutData = widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}

	return column(2, btn, caption) //nolint:mnd
}

// emptySlotIcon is a blank square the size of an ability icon.
func emptySlotIcon() *ebiten.Image {
	img := ebiten.NewImage(unitSlotIconSize, unitSlotIconSize)
	img.Fill(leaderboardSeparatorColor)

	return img
}

// choosePick selects the slot the list fills.
func (s *UnitScreen) choosePick(slot party.Slot) {
	s.pick = slot
	s.renderSlots()
	s.renderCatalog()
}

// clearSlot empties slot and picks it, so the list offers what can go
// there instead.
func (s *UnitScreen) clearSlot(slot party.Slot) {
	delete(s.unit.Abilities, slot)
	s.pick = slot
	s.renderSlots()
	s.renderCatalog()
	s.renderProblems()
}

// unitTabPadding is the padding of the catalog's filter tabs.
var unitTabPadding = widget.Insets{Left: 14, Right: 14, Top: 6, Bottom: 6}

const unitTabSize = 14

// renderTabs shows the filter tabs, All and one per tag, marking the
// selected one.
func (s *UnitScreen) renderTabs() {
	s.tabs.RemoveChildren()

	tabs := append([]ability.Tag{""}, ability.Tags...)
	for _, tag := range tabs {
		label := "All"
		if tag != "" {
			label = strings.ToUpper(string(tag[:1])) + string(tag[1:])
		}

		if tag == s.filter {
			s.tabs.AddChild(activeTab(label, unitTabSize, unitTabPadding))
			continue
		}
		s.tabs.AddChild(inactiveTab(label, unitTabSize, unitTabPadding, func() {
			s.filter = tag
			s.renderTabs()
			s.renderCatalog()
		}))
	}
}

func (s *UnitScreen) renderCatalog() {
	s.catalog.RemoveChildren()

	kind := s.pick.Kind()
	// Abilities this hero or another one already has are left out: each
	// ability goes once per party.
	// The ones the hero's attack type cannot use go last.
	taken := s.partySnapshot()
	var usable, unusable []contentclient.Ability
	for _, a := range s.partyScr.roster.abilities {
		switch {
		case a.Kind != kind || s.slotOf(a.ID) != "" || taken.AbilityTakenBy(a.ID, s.unit.Slot) != 0:
		case s.filter != "" && !ability.ByID(a.ID).HasTag(s.filter):
		case s.fits(a.ID):
			usable = append(usable, a)
		default:
			unusable = append(unusable, a)
		}
	}
	for _, a := range append(usable, unusable...) {
		s.catalog.AddChild(s.abilityItem(a))
	}

	if len(s.catalog.Children()) == 0 {
		msg := "No abilities left to choose."
		if s.filter != "" {
			msg = "No " + string(s.filter) + " abilities left to choose."
		}
		s.catalog.AddChild(rosterText(msg, 14, leaderboardMutedColor)) //nolint:mnd
	}
	s.list.ToTop()
}

// assign puts id into the picked slot, moving it if the unit already has
// it elsewhere, and moves on to the next empty slot.
func (s *UnitScreen) assign(id ability.ID) {
	if from := s.slotOf(id); from != "" {
		delete(s.unit.Abilities, from)
	}
	s.unit.Abilities[s.pick] = id

	if next := s.firstEmptySlot(); next != "" {
		s.pick = next
	}

	s.renderSlots()
	s.renderCatalog()
	s.renderProblems()
}

// slotOf returns the slot of the unit holding id, or "".
func (s *UnitScreen) slotOf(id ability.ID) party.Slot {
	for slot, have := range s.unit.Abilities {
		if have == id {
			return slot
		}
	}

	return ""
}

// firstEmptySlot returns the first ability slot without an ability, or
// the current pick when all are filled.
func (s *UnitScreen) firstEmptySlot() party.Slot {
	for _, slot := range party.Slots {
		if _, ok := s.unit.Abilities[slot]; !ok {
			return slot
		}
	}

	if s.pick == "" {
		return party.Active1
	}

	return s.pick
}

// fits tells whether the unit's attack type can use id.
func (s *UnitScreen) fits(id ability.ID) bool {
	req := s.abilities[id].AttackReq
	return req == "" || req == ability.AttackAny || string(req) == string(s.unit.AttackType)
}

func (s *UnitScreen) abilityName(id ability.ID) string {
	if a, ok := s.abilities[id]; ok {
		return a.Name
	}

	return string(id)
}

// partySnapshot returns the party as stored, for checking which abilities
// other heroes hold.
func (s *UnitScreen) partySnapshot() party.Party {
	units := make([]party.Unit, len(s.partyScr.party.Units))
	for i, u := range s.partyScr.party.Units {
		units[i] = u.Unit
	}

	return party.Party{Units: units}
}

// renderProblems lists what keeps the hero from being saved, checked
// with the same rules the server uses.
func (s *UnitScreen) renderProblems() {
	u := s.unit
	u.Abilities = maps.Clone(s.unit.Abilities)
	u.Sanitize()

	var lines []string
	for _, p := range party.CheckUnit(&u) {
		// The stats block already shows points left or over budget; those
		// are the only problems without a field.
		if p.Field == "" && u.Weight() != 0 {
			continue
		}
		lines = append(lines, "• "+fieldMessage(p.Field, p.Message))
	}

	empty := 0
	for _, slot := range party.Slots {
		if _, ok := s.unit.Abilities[slot]; !ok {
			empty++
		}
	}
	if empty > 0 {
		lines = append(lines, fmt.Sprintf("• %d ability slot(s) empty: you can save, but the party is not ready until they are filled", empty))
	}

	s.problems.SetColor(rosterErrorColor)
	s.problems.Label = strings.Join(lines, "\n")
}

func (s *UnitScreen) save() {
	u := s.unit
	u.Abilities = maps.Clone(s.unit.Abilities)
	u.Sanitize()

	s.saveBtn.GetWidget().Disabled = true
	token, partyID := s.ctx.User.Token(), s.partyScr.party.ID
	content := s.ctx.Content

	s.jobs.run(func(ctx context.Context) func() {
		p, err := content.SaveUnit(ctx, token, partyID, u)
		return func() {
			s.saveBtn.GetWidget().Disabled = false
			if err != nil {
				log.Printf("[unit] save: %v", err)
				s.problems.Label = requestErrorText("save the hero", err)
				return
			}

			s.partyScr.updated(*p)
			s.nextScreen = s.partyScr
		}
	})
}

func (s *UnitScreen) remove() {
	s.removeBtn.GetWidget().Disabled = true
	token, partyID, slot := s.ctx.User.Token(), s.partyScr.party.ID, s.unit.Slot
	content := s.ctx.Content

	s.jobs.run(func(ctx context.Context) func() {
		p, err := content.ClearUnit(ctx, token, partyID, slot)
		return func() {
			if err != nil {
				s.removeBtn.GetWidget().Disabled = false
				log.Printf("[unit] remove: %v", err)
				s.problems.Label = requestErrorText("remove the hero", err)
				return
			}

			s.partyScr.updated(*p)
			s.nextScreen = s.partyScr
		}
	})
}

// confirmRemove asks before removing the hero, so a stray click on
// "Remove hero" does not lose it.
func (s *UnitScreen) confirmRemove() {
	if s.modal != nil {
		return
	}
	m := &modal{}

	name := strings.TrimSpace(s.unit.Name)
	if name == "" {
		name = fmt.Sprintf("the hero in slot %d", s.unit.Slot)
	}

	panel := ui.NewDialog("Remove hero", m.close)
	panel.AddContent(rosterText("Remove "+name+" from the party? This cannot be undone.", 16, leaderboardTextColor, //nolint:mnd
		widget.TextOpts.MaxWidth(unitConfirmWidth)))
	panel.AddControl(
		ui.SecondaryButton("Remove", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			m.close()
			s.remove()
		}),
		ui.SecondaryButton("Cancel", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			m.close()
		}),
	)

	s.modal = m
	m.open(s.ui, s.screenW, s.screenH, panel.Build(), func() { s.modal = nil })
}
