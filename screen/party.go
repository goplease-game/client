package screen

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/backdrop"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	slotCardWidth    = 138
	slotCardHeight   = 210
	slotCardPortrait = 88
	slotCardAbility  = 22

	partySlotGap = 8
	// partyFormWidth is the width of the six slot cards, which the name
	// row spans too.
	partyFormWidth = slotCardWidth*party.Size + partySlotGap*(party.Size-1)
	partyDescWidth = 440
	partyFormGap   = 10
)

// PartyScreen edits one party: its name and its six slots. A click on a
// slot opens the unit editor.
type PartyScreen struct {
	ui         *ebitenui.UI
	bg         backdrop.Backdrop
	nextScreen game.Screen
	roster     *RosterScreen

	ctx  *game.Context
	jobs *jobs

	party contentclient.Party

	panel     *ui.Panel
	nameInput *widget.TextInput
	descInput *widget.TextInput
	saveBtn   *widget.Button
	status    *widget.Text
	slots     *widget.Container
	problems  *widget.Text
}

// NewPartyScreen creates the editor for p. Back returns to the roster.
func NewPartyScreen(ctx *game.Context, roster *RosterScreen, p contentclient.Party) *PartyScreen {
	s := &PartyScreen{
		roster: roster,
		bg:     roster.bg,
		ctx:    ctx,
		jobs:   newJobs(),
		party:  p,
	}

	s.panel = ui.NewPanel(p.Name)

	// Save is as tall as the inputs and sits at the right edge; the name
	// takes the width the description and Save leave.
	s.saveBtn = ui.PaddedButton("Save", 14, inputButtonPadding(14), func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.save()
	})
	save := column(0, s.saveBtn)
	saveW, _ := save.PreferredSize()
	nameW := partyFormWidth - partyDescWidth - saveW - partyFormGap*2

	s.nameInput = rosterInput("Party name", party.MaxNameLen, nameW, nil)
	s.nameInput.SetText(p.Name)
	s.descInput = rosterInput("A line about the party (optional)", party.MaxDescriptionLen, partyDescWidth, nil)
	s.descInput.SetText(p.Description)

	s.status = rosterText("", 14, leaderboardMutedColor)
	s.slots = row(partySlotGap)
	s.problems = rosterText("", 14, rosterErrorColor, widget.TextOpts.MaxWidth(rosterWidth))

	nameRow := row(partyFormGap, s.nameInput, s.descInput, save)

	// The status ("Saving…" or an error) takes room only while it says
	// something.
	s.status.GetWidget().SetVisibility(widget.Visibility_Hide)
	s.panel.AddContent(nameRow, s.status, s.slots, s.problems)

	s.panel.AddControl(ui.SecondaryButton("Back", 14, func(_ *widget.ButtonClickedEventArgs) {
		s.nextScreen = s.roster
	}))

	s.ui = &ebitenui.UI{Container: s.panel.Build()}

	s.render()

	return s
}

// Update advances the UI, applies finished requests and handles navigation.
func (s *PartyScreen) Update(_ *game.Game) (game.Screen, error) {
	s.bg.Update()
	s.jobs.apply()
	s.ui.Update()

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return s.roster, nil
	}

	if s.nextScreen != nil {
		next := s.nextScreen
		s.nextScreen = nil
		return next, nil
	}

	return s, nil
}

// Draw renders the party screen.
func (s *PartyScreen) Draw(screen *ebiten.Image) {
	s.bg.Draw(screen)
	s.ui.Draw(screen)
}

// Resize updates the backdrop dimensions when the window is resized.
func (s *PartyScreen) Resize(width, height int) {
	s.bg.Resize(width, height)
}

// updated takes the party as the server returned it after a change.
func (s *PartyScreen) updated(p contentclient.Party) {
	s.party = p
	s.roster.updated(p)
	s.render()
}

// render rebuilds the slots and the party state.
func (s *PartyScreen) render() {
	s.panel.Title(s.party.Name)

	s.slots.RemoveChildren()
	for slot := 1; slot <= party.Size; slot++ {
		s.slots.AddChild(s.slotCard(slot))
	}

	// A ready party needs no words: only problems are listed.
	switch {
	case s.party.Valid:
		s.problems.Label = ""
	default:
		lines := make([]string, len(s.party.Problems))
		for i, p := range s.party.Problems {
			lines[i] = "• " + problemText(p, s.party)
		}
		s.problems.SetColor(rosterErrorColor)
		s.problems.Label = "Not ready yet:\n" + strings.Join(lines, "\n")
	}
}

// slotCard shows the hero in slot, or an empty slot to fill.
func (s *PartyScreen) slotCard(slot int) *widget.Container {
	idle := image.NewNineSliceColor(rosterSlotColor)
	hover := image.NewBorderedNineSliceColor(rosterSlotHover, rosterSelectedColor, 2) //nolint:mnd

	var card *widget.Container
	card = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(idle),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(6),                         //nolint:mnd
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(8)), //nolint:mnd
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(slotCardWidth, slotCardHeight),
			widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
				sfx.Play("button_hover.ogg")
				card.SetBackgroundImage(hover)
			}),
			widget.WidgetOpts.CursorExitHandler(func(_ *widget.WidgetCursorExitEventArgs) {
				card.SetBackgroundImage(idle)
			}),
			widget.WidgetOpts.MouseButtonClickedHandler(func(_ *widget.WidgetMouseButtonClickedEventArgs) {
				s.nextScreen = NewUnitScreen(s.ctx, s, slot)
			}),
		),
	)

	center := widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}
	u := unitInSlot(s.party, slot)

	if u == nil {
		plus := rosterText("+", 64, leaderboardMutedColor) //nolint:mnd
		plus.GetWidget().LayoutData = center
		plus.GetWidget().MinHeight = slotCardPortrait + 20 //nolint:mnd
		label := rosterText(fmt.Sprintf("Slot %d", slot), 16, leaderboardMutedColor)
		label.GetWidget().LayoutData = center
		card.AddChild(plus, label)

		return card
	}

	portrait := widget.NewGraphic(
		widget.GraphicOpts.Image(ui.PortraitImage(u.Portrait, slotCardPortrait)),
		widget.GraphicOpts.WidgetOpts(widget.WidgetOpts.LayoutData(center)),
	)

	name := rosterText(u.Name, 16, leaderboardTextColor, widget.TextOpts.MaxWidth(slotCardWidth-16)) //nolint:mnd
	name.GetWidget().LayoutData = center

	stats := rosterText(attackLabel(u)+"\n"+statsLabel(u),
		13, leaderboardMutedColor, widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionStart)) //nolint:mnd
	stats.GetWidget().LayoutData = center

	icons := abilityIcons(u, slotCardAbility)
	icons.GetWidget().LayoutData = center

	card.AddChild(portrait, name, stats, icons)

	return card
}

// save stores the party's name and description.
func (s *PartyScreen) save() {
	name := strings.TrimSpace(s.nameInput.GetText())
	description := strings.TrimSpace(s.descInput.GetText())
	if name == s.party.Name && description == s.party.Description {
		return
	}

	s.saveBtn.GetWidget().Disabled = true
	s.setStatus("Saving…")
	token, id := s.ctx.User.Token(), s.party.ID
	content := s.ctx.Content

	s.jobs.run(func(ctx context.Context) func() {
		p, err := content.UpdateParty(ctx, token, id, name, description)
		return func() {
			s.saveBtn.GetWidget().Disabled = false
			if err != nil {
				log.Printf("[party] save: %v", err)
				s.setStatus(requestErrorText("save the party", err))
				return
			}

			s.setStatus("")
			s.updated(*p)
		}
	})
}

// setStatus shows msg under the name row, or hides the line when msg is
// empty.
func (s *PartyScreen) setStatus(msg string) {
	s.status.Label = msg
	if msg == "" {
		s.status.GetWidget().SetVisibility(widget.Visibility_Hide)
	} else {
		s.status.GetWidget().SetVisibility(widget.Visibility_Show)
	}
	s.ui.Container.RequestRelayout()
}
