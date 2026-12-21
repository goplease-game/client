package arena

import (
	"encoding/json"
	"fmt"
	"image/color"
	"log"
	"slices"
	"strconv"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/client/ws"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/colornames"
)

// endlessWindowWidth is the endless window's least width.
const endlessWindowWidth = 420

// endlessUpgrade is a button of the endless panel: what it says and what it asks.
type endlessUpgrade struct {
	label   string
	upgrade server.Upgrade
	// can tells whether the hero can take it.
	can func(u *ds.Unit) bool
}

var endlessUpgrades = []endlessUpgrade{
	{"+HP", server.UpgradeHP, func(*ds.Unit) bool { return true }},
	{"+ATK", server.UpgradeATK, func(*ds.Unit) bool { return true }},
	{"+MP", server.UpgradeMP, func(u *ds.Unit) bool { return u.BaseMP < party.MaxMP }},
}

// createEndlessButton builds the header's endless button: it opens the
// endless window, and shows the upgrade points the player has to spend.
// refreshEndless keeps it up to date.
func (s *Screen) createEndlessButton() *widget.Container {
	s.endlessBtnRef = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(4), //nolint:mnd
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
		})),
	)
	s.fillEndlessButton()

	return s.endlessBtnRef
}

// fillEndlessButton puts the endless button's content in: the infinity
// sign, gold and followed by the points while there are points to spend.
func (s *Screen) fillEndlessButton() {
	b := s.endlessBtnRef
	b.RemoveChildren()

	clr := color.Color(color.White)
	if s.endless.Points > 0 {
		clr = colornames.Gold
	}
	icon := asset.Icon(asset.IconInfinity, 24, clr) //nolint:mnd // as the menu's icon
	b.AddChild(ui.ImageButton(icon, func(_ *widget.ButtonClickedEventArgs) {
		s.openEndless()
	}))

	if s.endless.Points > 0 {
		tf := ui.TextFaceBold(20) //nolint:mnd
		b.AddChild(widget.NewText(
			widget.TextOpts.Text(fmt.Sprintf("+%d", s.endless.Points), &tf, colornames.Gold),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			})),
		))
	}
}

// openEndless shows the endless window in the game menu's place: Esc or
// the window's × closes it. While upgrade points wait to be spent, they
// open the game menu instead, and the window comes back once it closes:
// see enforceEndlessWindow.
func (s *Screen) openEndless() {
	if s.endless == nil {
		return
	}
	s.endlessOverlayRef = s.createEndlessWindow()
	s.openMenuOverlay(s.endlessOverlayRef)
}

// endlessOpen tells whether the endless window is on screen.
func (s *Screen) endlessOpen() bool {
	return s.menuVisible && s.endlessOverlayRef != nil && s.menuOverlayRef == s.endlessOverlayRef
}

// refreshEndless brings the header button and, if it is open, the endless
// window up to date with the run and the heroes' stats. Does nothing
// outside an endless run.
func (s *Screen) refreshEndless() {
	if s.endless == nil || s.endlessBtnRef == nil {
		return
	}
	s.fillEndlessButton()
	if s.endlessOpen() {
		s.openEndless()
	}
}

// createEndlessWindow builds the endless window over the game: where the
// run stands and, while the player has upgrade points, a row for each of
// their heroes on the board to spend them on.
func (s *Screen) createEndlessWindow() *widget.Container {
	overlay := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0, 0, 0, 160})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true,
			StretchVertical:   true,
		})),
	)

	dialog := ui.NewDialog(fmt.Sprintf("Endless: Round %d", s.roundNumber), s.closeEndless)
	body := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(6), //nolint:mnd
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(endlessWindowWidth, 0)),
	)
	st := s.endless

	textTF := ui.TextFace(16)     //nolint:mnd
	boldTF := ui.TextFaceBold(18) //nolint:mnd
	hintTF := ui.TextFace(14)     //nolint:mnd
	addText := func(str string, tf text.Face, clr color.Color) {
		body.AddChild(widget.NewText(widget.TextOpts.Text(str, &tf, clr)))
	}

	body.AddChild(s.endlessScore(22)) //nolint:mnd
	s.addEndlessOfflineNote(body)
	body.AddChild(s.endlessStats())
	body.AddChild(infoPanelDivider())
	addText(endlessNextUpgrade(st.NextUpgradeRound-s.roundNumber), textTF, tutorialTextColor)

	if st.Points < 1 {
		dialog.AddContent(body)
		overlay.AddChild(dialog.Build())
		return overlay
	}

	heroes := s.endlessHeroes()
	s.pruneEndlessPicks(heroes)
	body.AddChild(endlessGap(8)) //nolint:mnd
	addText(fmt.Sprintf("Choose an upgrade for each hero: %d of %d", len(s.endlessPicks), len(heroes)),
		boldTF, colornames.Gold)
	addText("+HP: +5 max HP   +ATK: +1 attack   +MP: +1 move", hintTF, ttHintColor)

	for _, u := range heroes {
		body.AddChild(s.endlessHeroRow(u))
	}

	body.AddChild(endlessGap(10)) //nolint:mnd

	apply := ui.CompactPrimaryButton("Apply & Continue", 16, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.applyEndlessUpgrades()
	})
	apply.GetWidget().LayoutData = widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}
	apply.GetWidget().Disabled = !s.endlessReady()
	body.AddChild(apply)

	dialog.AddContent(body)
	overlay.AddChild(dialog.Build())

	return overlay
}

// endlessGap is empty room of the height between two lines of the window.
func endlessGap(height int) *widget.Container {
	return widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(0, height)))
}

// endlessPicks are upgrades chosen for heroes, by hero ID.
type endlessPicks map[string]server.Upgrade

// endlessHeroes returns the player's living heroes on the board, in turn order.
func (s *Screen) endlessHeroes() []*ds.Unit {
	var heroes []*ds.Unit
	for _, u := range s.unitsQueue {
		if !u.IsOpponent && !u.IsDead {
			heroes = append(heroes, u)
		}
	}

	return heroes
}

// pruneEndlessPicks drops the choices of heroes gone from heroes and those
// a hero can no longer take.
func (s *Screen) pruneEndlessPicks(heroes []*ds.Unit) {
	for id, up := range s.endlessPicks {
		i := slices.IndexFunc(heroes, func(u *ds.Unit) bool { return u.ID == id })
		if i < 0 || !endlessUpgradeOf(up).can(heroes[i]) {
			delete(s.endlessPicks, id)
		}
	}
}

// endlessUpgradeOf returns the window's button for the upgrade.
func endlessUpgradeOf(up server.Upgrade) endlessUpgrade {
	for _, eu := range endlessUpgrades {
		if eu.upgrade == up {
			return eu
		}
	}

	return endlessUpgrade{label: string(up), upgrade: up, can: func(*ds.Unit) bool { return false }}
}

// endlessRequired tells whether the player has upgrade points to spend:
// the battle waits for them, and the endless window stays up.
func (s *Screen) endlessRequired() bool {
	return s.endless != nil && s.endless.Points > 0 && !s.endlessSent && !s.matchOver
}

// closeEndless closes the endless window or, while its points wait to be
// spent, shows the game menu in its place: to leave the match, say.
func (s *Screen) closeEndless() {
	if s.endlessRequired() {
		s.openGameMenu()
		return
	}
	s.closeGameMenu()
}

// enforceEndlessWindow brings the endless window back while upgrade points
// wait to be spent and no other window is up. Call it every frame.
func (s *Screen) enforceEndlessWindow() {
	if s.endlessRequired() && !s.menuVisible && !s.gameOverVisible && s.endlessBtnRef != nil {
		s.openEndless()
	}
}

// endlessReady tells whether every living hero has its upgrade chosen, so
// the choices can be applied.
func (s *Screen) endlessReady() bool {
	if s.endless == nil || s.matchOver || s.endlessSent {
		return false
	}
	heroes := s.endlessHeroes()
	if len(heroes) == 0 || len(heroes) > s.endless.Points {
		return false
	}
	for _, u := range heroes {
		if _, ok := s.endlessPicks[u.ID]; !ok {
			return false
		}
	}

	return true
}

// endlessHeroRow is a hero's row of the endless panel: its portrait and
// name, then a button for each upgrade it can take or, once one is chosen,
// that upgrade and a button to take the choice back.
func (s *Screen) endlessHeroRow(u *ds.Unit) *widget.Container {
	row := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(4), //nolint:mnd
		)),
	)

	center := widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})
	row.AddChild(widget.NewGraphic(
		widget.GraphicOpts.Image(unitImage(u, 28)), //nolint:mnd
		widget.GraphicOpts.WidgetOpts(center),
	))

	nameTF := ui.TextFace(14) //nolint:mnd
	row.AddChild(widget.NewText(
		widget.TextOpts.Text(u.Name, &nameTF, ttTextColor),
		widget.TextOpts.WidgetOpts(center, widget.WidgetOpts.MinSize(90, 0)), //nolint:mnd
	))

	if up, ok := s.endlessPicks[u.ID]; ok {
		pickTF := ui.TextFaceBold(14) //nolint:mnd
		row.AddChild(widget.NewText(
			widget.TextOpts.Text(endlessUpgradeOf(up).label, &pickTF, colornames.Gold),
			widget.TextOpts.WidgetOpts(center, widget.WidgetOpts.MinSize(50, 0)), //nolint:mnd
		))
		undo := ui.TightButton("Undo", 13, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			s.pickEndlessUpgrade(u, "")
		})
		undo.GetWidget().LayoutData = widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}
		undo.GetWidget().Disabled = s.matchOver
		row.AddChild(undo)

		return row
	}

	for _, up := range endlessUpgrades {
		btn := ui.TightButton(up.label, 13, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			s.pickEndlessUpgrade(u, up.upgrade)
		})
		btn.GetWidget().LayoutData = widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}
		btn.GetWidget().Disabled = !up.can(u) || s.matchOver
		row.AddChild(btn)
	}

	return row
}

// pickEndlessUpgrade chooses the upgrade for u, or takes its choice back
// when up is empty. Nothing is sent until the choices are applied.
func (s *Screen) pickEndlessUpgrade(u *ds.Unit, up server.Upgrade) {
	if s.endless == nil || s.endless.Points < 1 || s.matchOver {
		return
	}
	if s.endlessPicks == nil {
		s.endlessPicks = make(endlessPicks)
	}
	if up == "" {
		delete(s.endlessPicks, u.ID)
	} else {
		s.endlessPicks[u.ID] = up
	}
	s.refreshEndless()
}

// applyEndlessUpgrades asks the server for the chosen upgrades, all at
// once, when every hero has one. The server answers with the new stats and
// the points spent; the choices are dropped then, see handleEndlessState.
func (s *Screen) applyEndlessUpgrades() {
	if !s.endlessReady() {
		return
	}

	var req ds.EndlessUpgradePayload
	for _, u := range s.endlessHeroes() {
		req.Upgrades = append(req.Upgrades, ds.EndlessUpgradeChoice{UnitID: u.ID, Upgrade: string(s.endlessPicks[u.ID])})
	}
	s.server.Send(ws.OutMessage{Action: ws.EndlessUpgradeAction, Data: req})
	s.endlessSent = true
	s.closeGameMenu()
}

// endlessNextUpgrade says how many rounds are left until the next upgrade.
func endlessNextUpgrade(rounds int) string {
	if rounds == 1 {
		return "Next upgrade in 1 round"
	}

	return fmt.Sprintf("Next upgrade in %d rounds", max(rounds, 0))
}

// endlessScore is the run's score, in gold, in text of the size.
func (s *Screen) endlessScore(size float64) *widget.Text {
	tf := ui.TextFaceBold(size)
	return widget.NewText(
		widget.TextOpts.Text(fmt.Sprintf("Score: %d", s.endless.Score), &tf, colornames.Gold),
		widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
		})),
	)
}

// EndlessOfflineNote says that a run played offline is not ranked.
const EndlessOfflineNote = "Offline run: not counted on the leaderboard"

// addEndlessOfflineNote adds, under the score of a run played offline, on
// the server built into the client, that it counts on no leaderboard.
func (s *Screen) addEndlessOfflineNote(c *widget.Container) {
	if !s.snapshot.Offline {
		return
	}

	tf := ui.TextFace(14) //nolint:mnd
	c.AddChild(widget.NewText(
		widget.TextOpts.Text(EndlessOfflineNote, &tf, ttHintColor),
		widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
		})),
	))
}

// endlessStats is how the run went so far.
func (s *Screen) endlessStats() *widget.Container {
	st := s.endless

	return EndlessStatsGrid(s.roundNumber, contentclient.EndlessStats{
		Kills:         st.Kills,
		DamageDealt:   st.DamageDealt,
		DamageTaken:   st.DamageTaken,
		ShieldApplied: st.ShieldApplied,
		HealingDone:   st.HealingDone,
	})
}

// EndlessStatsGrid is how an endless run that got to round went, two
// figures a row: the rounds the heroes lasted, the kills, the damage and
// the support. The arena and the leaderboard show the same.
func EndlessStatsGrid(round int, st contentclient.EndlessStats) *widget.Container {
	grid := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(4),                                     //nolint:mnd // two figures a row
			widget.GridLayoutOpts.Stretch([]bool{true, false, true, false}, nil), // the labels take the spare width
			widget.GridLayoutOpts.Spacing(12, 4),                                 //nolint:mnd
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
			Stretch: true,
		})),
	)

	figures := []struct{ label, value string }{
		{"Rounds survived", strconv.Itoa(EndlessRoundsSurvived(round))},
		{"Enemies killed", strconv.Itoa(st.Kills)},
		{"Damage dealt", strconv.Itoa(st.DamageDealt)},
		{"Damage taken", strconv.Itoa(st.DamageTaken)},
		{"Shield applied", strconv.Itoa(st.ShieldApplied)},
		{"Healing", strconv.Itoa(st.HealingDone)},
	}

	labelTF := ui.TextFace(14)     //nolint:mnd
	valueTF := ui.TextFaceBold(14) //nolint:mnd
	for _, f := range figures {
		grid.AddChild(widget.NewText(widget.TextOpts.Text(f.label, &labelTF, ttHintColor)))
		grid.AddChild(widget.NewText(widget.TextOpts.Text(f.value, &valueTF, ttTextColor)))
	}

	return grid
}

// EndlessRoundsSurvived is how many rounds the heroes of a run that got to
// round lasted: the one they fell in does not count.
func EndlessRoundsSurvived(round int) int {
	return max(round-1, 0)
}

// endlessResults is how far the run went, for the game over panel: the
// score and how the run went.
func (s *Screen) endlessResults() *widget.Container {
	box := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(10), //nolint:mnd
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(endlessWindowWidth, 0)),
	)
	box.AddChild(s.endlessScore(28)) //nolint:mnd
	s.addEndlessOfflineNote(box)
	box.AddChild(s.endlessStats())

	return box
}

// handleEndlessState takes the run's new state from the server.
func (s *Screen) handleEndlessState(data json.RawMessage) {
	var st ds.EndlessState
	err := json.Unmarshal(data, &st)
	if err != nil {
		log.Printf("handleEndlessState unmarshal: %v", err)
		return
	}

	gained := s.endless != nil && st.Points > s.endless.Points
	if gained || st.Points == 0 { // a new upgrade, or the last one taken
		s.endlessPicks = nil
	}
	s.endless = &st
	s.endlessSent = false
	s.refreshEndless()

	// New points open the window, unless another window is up: then it
	// comes once that one closes, see enforceEndlessWindow.
	if gained && !s.menuVisible && !s.matchOver {
		s.openEndless()
	}
}

// endlessFallTitles are the titles for the end of an endless run, by how
// far it went: a jab for one that fell early, respect for one that held
// out long. Each tier starts at its round; one of its titles is picked.
var endlessFallTitles = []struct {
	from   int
	titles []string
}{
	{1, []string{"The Granny Did Better", "Was That a Warm-up?", "Blink and It's Over"}},
	{6, []string{"Overrun!", "Not Bad, Not Great", "Richard Says Hi"}},
	{15, []string{"A Glorious Fall", "They Will Sing of This", "Worthy of the Arena"}},
	{25, []string{"Legends Fall Too", "Richard Is Sweating"}},
}

// endlessFallTitle is the title for an endless run that ended in round:
// one of its tier's titles, the one pick picks given how many there are.
func endlessFallTitle(round int, pick func(n int) int) string {
	titles := endlessFallTitles[0].titles
	for _, t := range endlessFallTitles {
		if round >= t.from {
			titles = t.titles
		}
	}

	return titles[pick(len(titles))]
}
