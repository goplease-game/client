package crawler

import (
	"fmt"
	"image/color"
	"strconv"
	"time"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
)

const (
	// The report has columns of numbers side by side, each reportColumn wide.
	reportColumn = 230
	reportGap    = 16 // on each side of the line between the columns
	reportSpace  = 10 // between the parts of the report, one under another
	reportLine   = 19 // the height of a line
	reportTitle  = 18
	reportText   = 15
	reportSmall  = 13
	reportScore  = 34 // the size of the score
)

// reportEdge is the color of the lines that part the report.
var reportEdge = color.NRGBA{R: 255, G: 255, B: 255, A: 45}

// reportRow is a line of the report: what is counted, and how many. A full one
// is all there was: it stands out.
type reportRow struct {
	name, value string
	full        bool
}

// count is a reportRow of n.
func count(name string, n int) reportRow { return reportRow{name: name, value: strconv.Itoa(n)} }

// countOf is a reportRow of n out of all.
func countOf(name string, n, all int) reportRow {
	return reportRow{name: name, value: fmt.Sprintf("%d of %d", n, all), full: all > 0 && n >= all}
}

// reportPart is a column of the report under a title.
type reportPart struct {
	title string
	rows  []reportRow
}

// reportParts returns the numbers of the adventure, as they are shown. Until it is over
// they do not give away how much there is still to find. endless is whether the party has gone
// on below the last level: there is no telling how many levels there are then.
func reportParts(t dungeon.Tally, over, endless bool) []reportPart {
	countFound := func(name string, n, all int) reportRow {
		if !over {
			return count(name, n)
		}

		return countOf(name, n, all)
	}
	passed := countOf("Levels passed", t.Passed, dungeon.MaxDepth)
	if endless {
		passed = count("Levels passed", t.Passed)
	}
	land := reportPart{"Dungeon", []reportRow{
		passed,
		countOf("Levels cleared", t.Cleared, t.Visited),
		countFound("Secret rooms found", t.HideoutsFound, t.Hideouts),
		countFound("Chests opened", t.ChestsOpened, t.Chests),
		count("Locked doors opened", t.DoorsOpened),
	}}
	fights := reportPart{"Battles", []reportRow{
		count("Battles fought", t.Battles),
		count("Got away from", t.Escapes),
		countFound("Enemies slain", t.SlainAll(), t.Foes),
		count("Damage dealt", t.Dealt),
		count("Damage taken", t.Taken),
		count("Blocked by shields", t.Blocked),
		count("Health restored", t.Healed),
		count("Skills improved", t.Lessons),
	}}
	loot := reportPart{"Loot", []reportRow{
		count("Gold found", t.CoinsFound),
		count("Gold from sales", t.CoinsEarned),
		count("Gold spent", t.CoinsSpent),
	}}
	if t.Games > 0 {
		dice := count("Gold won by gambling", t.Winnings)
		if t.Winnings < 0 {
			dice = count("Gold lost by gambling", -t.Winnings)
		}
		loot.rows = append(loot.rows, dice)
	}
	loot.rows = append(loot.rows,
		count("Gold left", t.Coins), count("Items found", t.Things), count("Potions drunk", t.Potions))

	return []reportPart{land, fights, loot}
}

// Report is what the adventure came to, or has so far: how the party went, and what it did.
func (s *Screen) Report() *widget.Container {
	t := s.run.Tally()
	score := "Final Score"
	if !s.over {
		score = "Score"
	}

	columns := row(reportGap)
	for i, p := range reportParts(t, s.over, s.run.Endless()) {
		if i > 0 {
			columns.AddChild(reportDivider())
		}
		c := column(3, label(p.title, reportTitle, tipTitleColor)) //nolint:mnd
		c.GetWidget().MinWidth = reportColumn
		for _, r := range p.rows {
			c.AddChild(reportDivider(), r.build())
		}
		columns.AddChild(c)
	}

	return column(reportSpace,
		center(label(s.reportHeadline(t), reportText, gearLabelColor)),
		center(s.timeline()),
		center(timelineKey()),
		center(columns),
		reportDivider(),
		center(row(2*gearGap, //nolint:mnd
			center(label(score, reportTitle, gearLabelColor)),
			center(label(thousands(t.Score()), reportScore, tipTitleColor)),
		)),
	)
}

// reportDivider is a thin line across what it is in: down a row, along a column.
func reportDivider() *widget.Container {
	return widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceColor(reportEdge)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(1, 1),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	)
}

// thousands writes n, 0 or more, with a space between the thousands.
func thousands(n int) string {
	str := strconv.Itoa(n)
	for i := len(str) - 3; i > 0; i -= 3 {
		str = str[:i] + " " + str[i:]
	}

	return str
}

// reportHeadline tells how the adventure ended, or where it is now, and how long it was.
func (s *Screen) reportHeadline(t dungeon.Tally) string {
	at := fmt.Sprintf("level %d, %s", s.run.Depth(), s.run.Level.Name())
	if s.run.Level.Rest {
		at = "the way, at " + s.run.Level.Name()
	}
	var how string
	switch {
	case s.run.Won():
		boss, _ := dungeon.FoeByID(dungeon.BossOf(s.run.Seed, dungeon.MaxDepth))
		how = fmt.Sprintf("All %d levels are behind, %s is beaten", dungeon.MaxDepth, boss.Name)
	case s.run.Lost():
		how = "The adventure ended on " + at
	case !s.over:
		how = "You are on " + at
	default:
		how = "You turned back on " + at
	}

	return how + "  •  " + playTime(t.Time)
}

// playTime writes d out in hours and minutes, or in seconds if it is short.
func playTime(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%d s", int(d.Seconds()))
	}
	h, m := int(d.Hours()), int(d.Minutes())%60 //nolint:mnd
	if h == 0 {
		return fmt.Sprintf("%d min", m)
	}

	return fmt.Sprintf("%d h %d min", h, m)
}

// build makes the line: what is counted at the left, how many at the right.
func (r reportRow) build() *widget.Container {
	line := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(reportColumn, reportLine),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	)
	add := func(str string, clr color.Color, at widget.AnchorLayoutPosition) {
		l := label(str, reportText, clr)
		l.GetWidget().LayoutData = widget.AnchorLayoutData{
			HorizontalPosition: at, VerticalPosition: widget.AnchorLayoutPositionCenter,
		}
		line.AddChild(l)
	}
	clr := gearLabelColor
	if r.full {
		clr = tipTitleColor
	}
	add(r.name, gearLabelColor, widget.AnchorLayoutPositionStart)
	add(r.value, clr, widget.AnchorLayoutPositionEnd)

	return line
}

// showReport opens the window the adventure ends with. There is no way back from
// it to the dungeon.
func (s *Screen) showReport(title string) {
	s.resume()
	panel := ui.NewPanel(title)
	panel.AddContent(s.Report())
	panel.AddControl(ui.SecondaryButton("Main menu", 16, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.leave()
	}))
	if s.run.Won() {
		panel.AddControl(s.stayButton())
	}
	panel.AddControl(
		ui.PrimaryButton("New adventure", 16, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			s.start()
		}),
	)
	s.menu = &ebitenui.UI{Container: panel.Build()}
}

// stayButton has the party that has won go on below the last level.
func (s *Screen) stayButton() *widget.Button {
	b := ui.SecondaryIconButton(asset.IconInfinity, s.inPerson(stayBelow), 16, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.stay()
	})
	widget.WidgetOpts.ToolTip(barToolTip("Continue adventure in endless mode", nil))(b.GetWidget())

	return b
}

// stay takes the party that has won below the last level: the adventure goes on, and is saved
// again.
func (s *Screen) stay() {
	if !s.run.Stay() {
		return
	}
	s.over = false
	s.resume()
	s.descended()
}

// showStats opens the report in the middle of the adventure, from the pause menu.
func (s *Screen) showStats() {
	dialog := ui.NewDialog("Statistics", s.resume)
	dialog.AddContent(s.Report())
	dialog.AddControl(
		ui.SecondaryButton("Back", 16, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			s.pause()
		}),
		ui.PrimaryButton("Return to game", 16, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			s.resume()
		}),
	)
	s.menu = &ebitenui.UI{Container: dialog.Build()}
}

// Lose ends the adventure with the battle the party has lost, as o says.
func (s *Screen) Lose(o *dungeon.Outcome) {
	s.run.Settle(o)
	s.finish()
}
