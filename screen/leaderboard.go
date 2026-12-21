package screen

import (
	"context"
	"fmt"
	"image/color"
	"log"
	"strconv"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/backdrop"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/client/user"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"golang.org/x/image/colornames"
)

const (
	leaderboardLoadTimeout = 10 * time.Second

	leaderboardRowHeight       = 26
	leaderboardSeparatorHeight = 1
	// leaderboardTableHeight fits 13 rows (the header, the top 10, a gap and
	// the player's own row) with separators between them, so the panel keeps
	// its size while loading. Each row has 1px padding above and below.
	leaderboardTableHeight = 13*(leaderboardRowHeight+2) + 12*leaderboardSeparatorHeight + leaderboardPanePadding
	// leaderboardPanelPadding is the panel's content padding on this screen,
	// half the default, so the table gets more room.
	leaderboardPanelPadding = 12
	// leaderboardTableWidth fits the columns and their spacing.
	leaderboardTableWidth = 690
	// leaderboardPanePadding is the pane's top and bottom padding together.
	leaderboardPanePadding = 16
)

var (
	leaderboardTextColor   = ui.RGBFromHex("e3e9ef")
	leaderboardMutedColor  = ui.RGBFromHex("b8c7d6")
	leaderboardHeaderColor = ui.RGBFromHex("244463")
	leaderboardMeColor     = colornames.Gold

	// The table sits on a pane darker than the panel; the active tab has the
	// same color, so it joins the pane. Inactive tabs are lighter.
	leaderboardPaneColor     = ui.RGBFromHex("4a6785")
	leaderboardTabColor      = ui.RGBFromHex("6886a5")
	leaderboardTabHoverColor = ui.RGBFromHex("7896b5")

	leaderboardSeparatorColor = ui.RGBFromHex("3e5a77")
	leaderboardRowHoverColor  = ui.RGBFromHex("587592")
)

// leaderboardWhen is the column telling when the best win happened. Its
// precision follows the period: within the current month the day is
// enough, within the current year the month. Today and this week need none.
type leaderboardWhen struct {
	title  string
	layout string // time.Format layout
}

// leaderboardPeriods are the tabs, in display order.
var leaderboardPeriods = []struct {
	label  string
	period contentclient.LeaderboardPeriod
	// span names the period in a sentence, as in "no wins this week".
	span string
	when *leaderboardWhen // nil: no such column
	// caption names the period's dates, shown to the right of the tabs.
	caption func(now time.Time) string
}{
	{"Today", contentclient.LeaderboardToday, "today", nil,
		func(now time.Time) string { return now.Format("January 2") }},
	{"Week", contentclient.LeaderboardWeek, "this week", nil, weekCaption},
	{"Month", contentclient.LeaderboardMonth, "this month", &leaderboardWhen{"Date", "Jan 2"},
		func(now time.Time) string { return now.Format("January") }},
	{"Year", contentclient.LeaderboardYear, "this year", &leaderboardWhen{"Month", "January"},
		func(now time.Time) string { return now.Format("2006") }},
}

// leaderboardBoard is what a leaderboard ranks: each player's best ranked
// win, or their best endless run.
type leaderboardBoard struct {
	title string
	// noEntries says a period has no entries yet; %s is its span.
	noEntries string
	// entry is what a row stands for, in its match window's title.
	entry string
	load  func(c *contentclient.Client, ctx context.Context, period contentclient.LeaderboardPeriod,
		token string) (*contentclient.Leaderboard, error)
	endless bool
}

var (
	rankedBoard = leaderboardBoard{
		title: "PvP Leaderboard", noEntries: "No ranked wins %s yet.", entry: "win",
		load: (*contentclient.Client).Leaderboard,
	}
	endlessBoard = leaderboardBoard{
		title: "Endless Leaderboard", noEntries: "No endless runs %s yet.", entry: "run",
		load: (*contentclient.Client).EndlessLeaderboard, endless: true,
	}
)

// weekCaption names the current week, Monday to Sunday: "November 23 – 29",
// "November 30 – December 6", or with years when the week spans New Year.
func weekCaption(now time.Time) string {
	monday := now.AddDate(0, 0, -(int(now.Weekday())+6)%7) //nolint:mnd // days since Monday
	sunday := monday.AddDate(0, 0, 6)                      //nolint:mnd

	switch {
	case monday.Year() != sunday.Year():
		return monday.Format("January 2, 2006") + " – " + sunday.Format("January 2, 2006")
	case monday.Month() != sunday.Month():
		return monday.Format("January 2") + " – " + sunday.Format("January 2")
	default:
		return monday.Format("January 2") + " – " + sunday.Format("2")
	}
}

// leaderboardColumn describes a table column: header, width, alignment and
// how to render an entry's cell.
type leaderboardColumn struct {
	title string
	width int
	align widget.TextPosition
	cell  func(e contentclient.LeaderboardEntry) string
}

const (
	leaderboardPlayerWidth = 314
	leaderboardWhenWidth   = 100
	leaderboardColSpacing  = 14
)

// leaderboardColumns returns the table's columns. Without the "when" column
// the player column takes its place, so every tab has the same row width.
func leaderboardColumns(when *leaderboardWhen, endless bool) []leaderboardColumn {
	playerWidth := leaderboardPlayerWidth
	if when == nil {
		playerWidth += leaderboardWhenWidth + leaderboardColSpacing
	}

	cols := []leaderboardColumn{
		{"#", 40, widget.TextPositionEnd, func(e contentclient.LeaderboardEntry) string {
			return strconv.Itoa(e.Rank)
		}},
		{"Player", playerWidth, widget.TextPositionStart, func(e contentclient.LeaderboardEntry) string {
			return e.Username
		}},
		{"Score", 80, widget.TextPositionEnd, func(e contentclient.LeaderboardEntry) string {
			return strconv.Itoa(e.Score)
		}},
		{"Rounds", 70, widget.TextPositionEnd, func(e contentclient.LeaderboardEntry) string {
			return strconv.Itoa(entryRounds(e, endless))
		}},
	}

	if when != nil {
		cols = append(cols, leaderboardColumn{when.title, leaderboardWhenWidth, widget.TextPositionEnd,
			func(e contentclient.LeaderboardEntry) string {
				// In the player's own time zone.
				return e.EndedAt.Local().Format(when.layout) //nolint:gosmopolitan
			}})
	}

	return cols
}

// leaderboardResult is a finished load, delivered to the UI goroutine.
type leaderboardResult struct {
	seq int
	lb  *contentclient.Leaderboard
	err error
}

// LeaderboardScreen shows the top 10 players of a chosen period, ranked by
// their best ranked win or endless run, and the signed-in player's own
// place below it.
type LeaderboardScreen struct {
	ui         *ebitenui.UI
	bg         backdrop.Backdrop
	nextScreen game.Screen
	prevScreen game.Screen
	board      *leaderboardBoard

	content *contentclient.Client
	usr     *user.User

	tabs     *widget.Container
	caption  *widget.Text
	table    *widget.Container
	status   *widget.Text
	selected int
	// columns of the table for the selected period.
	columns []leaderboardColumn

	// seq identifies the latest request; older results are ignored so that
	// quickly switching tabs never shows the wrong period.
	seq     int
	results chan leaderboardResult

	// matches delivers matches loaded for the match window.
	matches chan matchLoad
	// match is the open match window, nil when there is none.
	match            *modal
	loadingMatch     bool
	screenW, screenH int
}

// NewLeaderboardScreen creates the leaderboard of ranked wins and starts
// loading today's results. Back returns to prevScreen.
func NewLeaderboardScreen(ctx *game.Context, prevScreen *MainScreen) *LeaderboardScreen {
	return newLeaderboardScreen(ctx, prevScreen, &rankedBoard)
}

// NewEndlessLeaderboardScreen creates the leaderboard of endless runs and
// starts loading today's results. Back returns to prevScreen.
func NewEndlessLeaderboardScreen(ctx *game.Context, prevScreen *MainScreen) *LeaderboardScreen {
	return newLeaderboardScreen(ctx, prevScreen, &endlessBoard)
}

// newLeaderboardScreen creates the board's screen.
func newLeaderboardScreen(ctx *game.Context, prevScreen *MainScreen, board *leaderboardBoard) *LeaderboardScreen {
	s := &LeaderboardScreen{
		prevScreen: prevScreen,
		bg:         prevScreen.bg,
		board:      board,
		content:    ctx.Content,
		usr:        ctx.User,
		results:    make(chan leaderboardResult, len(leaderboardPeriods)),
		matches:    make(chan matchLoad, 1),
	}

	panel := ui.NewPanel(board.title)
	panel.ContentPadding(leaderboardPanelPadding)

	panel.AddContent(s.tabbedTable())
	panel.AddControl(ui.SecondaryButton("Back", 14, func(_ *widget.ButtonClickedEventArgs) {
		s.nextScreen = s.prevScreen
	}))

	s.ui = &ebitenui.UI{Container: panel.Build()}

	s.selectPeriod(0)

	return s
}

// Update advances the UI, applies finished loads and handles navigation.
func (s *LeaderboardScreen) Update(_ *game.Game) (game.Screen, error) {
	s.bg.Update()

	select {
	case res := <-s.results:
		if res.seq == s.seq {
			s.showResult(res)
		}
	default:
	}

	select {
	case m := <-s.matches:
		s.showMatch(m)
	default:
	}

	s.ui.Update()

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if s.match == nil {
			return s.prevScreen, nil
		}
		s.match.close()
	}

	if s.nextScreen != nil {
		next := s.nextScreen
		s.nextScreen = nil
		return next, nil
	}

	return s, nil
}

// Draw renders the leaderboard screen.
func (s *LeaderboardScreen) Draw(screen *ebiten.Image) {
	s.bg.Draw(screen)
	s.ui.Draw(screen)
}

// Resize updates the backdrop dimensions when the window is resized.
func (s *LeaderboardScreen) Resize(width, height int) {
	s.bg.Resize(width, height)
	s.screenW, s.screenH = width, height
}

// selectPeriod highlights the tab and loads its results in the background.
func (s *LeaderboardScreen) selectPeriod(i int) {
	s.selected = i
	s.columns = leaderboardColumns(leaderboardPeriods[i].when, s.board.endless)
	s.renderTabs()
	// In the player's own time zone, like the dates in the table.
	s.caption.Label = leaderboardPeriods[i].caption(time.Now().Local()) //nolint:gosmopolitan

	s.table.RemoveChildren()
	s.status.Label = "Loading…"

	s.seq++
	seq := s.seq
	period := leaderboardPeriods[i].period

	// With a session the server also returns the player's own place.
	token := ""
	if s.usr != nil && s.usr.Status() == user.StatusAuthenticated {
		token = s.usr.Token()
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), leaderboardLoadTimeout)
		defer cancel()

		lb, err := s.board.load(s.content, ctx, period, token)
		s.results <- leaderboardResult{seq: seq, lb: lb, err: err}
	}()
}

// renderTabs rebuilds the period tabs, marking the selected one.
func (s *LeaderboardScreen) renderTabs() {
	s.tabs.RemoveChildren()

	for i, p := range leaderboardPeriods {
		if i == s.selected {
			s.tabs.AddChild(activeTab(p.label, leaderboardTabSize, leaderboardTabPadding))
			continue
		}

		s.tabs.AddChild(inactiveTab(p.label, leaderboardTabSize, leaderboardTabPadding, func() { s.selectPeriod(i) }))
	}
}

// leaderboardTabPadding is the same for both tab states, so switching tabs
// does not move the others.
var leaderboardTabPadding = widget.Insets{Left: 22, Right: 22, Top: 8, Bottom: 8}

// leaderboardTabSize is the font size of the period tabs.
const leaderboardTabSize = 16

// activeTab is the selected tab. It has the pane's color and no gap below,
// so it reads as the front of the pane; clicking it does nothing.
// size and padding must match the inactive tabs', so a tab keeps its width
// when selected.
func activeTab(label string, size float64, padding widget.Insets) *widget.Container {
	tf := ui.TextFace(size)

	c := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(leaderboardPaneColor)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(&padding),
		)),
	)
	c.AddChild(widget.NewText(
		widget.TextOpts.Text(label, &tf, leaderboardMeColor),
		widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorLayoutPositionCenter,
			VerticalPosition:   widget.AnchorLayoutPositionCenter,
		})),
	))

	return c
}

// inactiveTab is a tab behind the pane: lighter and muted, brightening
// on hover.
func inactiveTab(label string, size float64, padding widget.Insets, onClick func()) *widget.Button {
	tf := ui.TextFace(size)

	return widget.NewButton(
		widget.ButtonOpts.Image(&widget.ButtonImage{
			Idle:    image.NewNineSliceColor(leaderboardTabColor),
			Hover:   image.NewNineSliceColor(leaderboardTabHoverColor),
			Pressed: image.NewNineSliceColor(leaderboardPaneColor),
		}),
		widget.ButtonOpts.Text(label, &tf, &widget.ButtonTextColor{
			Idle:    leaderboardMutedColor,
			Hover:   leaderboardTextColor,
			Pressed: leaderboardMeColor,
		}),
		widget.ButtonOpts.TextPadding(&padding),
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			sfx.Play("button_hover.ogg")
		}),
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			onClick()
		}),
	)
}

// tabbedTable puts the tab strip right on top of the table pane, with the
// selected period's dates on the right of the strip.
func (s *LeaderboardScreen) tabbedTable() *widget.Container {
	s.tabs = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(3),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionStart,
				VerticalPosition:   widget.AnchorLayoutPositionEnd,
			}),
		),
	)

	captionTF := ui.TextFace(16)
	s.caption = widget.NewText(
		widget.TextOpts.Text("", &captionTF, leaderboardMutedColor),
		widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorLayoutPositionEnd,
			VerticalPosition:   widget.AnchorLayoutPositionCenter,
		})),
	)

	// The right padding lines the caption up with the table's last column.
	strip := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(&widget.Insets{Right: 10}),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	)
	strip.AddChild(s.tabs, s.caption)

	c := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	)
	c.AddChild(strip, s.tableView())

	return c
}

// showResult fills the table, or explains why it is empty.
//
// The player's own row is highlighted in the top; if they are below it,
// it is added after the top with their actual place.
func (s *LeaderboardScreen) showResult(res leaderboardResult) {
	s.table.RemoveChildren()

	if res.err != nil {
		log.Printf("[leaderboard] load %s: %v", leaderboardPeriods[s.selected].period, res.err)
		s.status.Label = "Could not load the leaderboard. Check your connection and try again."
		return
	}

	top, me := res.lb.Top, res.lb.Me
	if len(top) == 0 {
		s.status.Label = fmt.Sprintf(s.board.noEntries, leaderboardPeriods[s.selected].span)
		return
	}

	s.status.Label = ""
	s.addHeader()

	for _, e := range top {
		clr := leaderboardTextColor
		if me != nil && e.UserID == me.UserID {
			clr = leaderboardMeColor
		}
		s.addEntry(e, clr)
	}

	if me == nil || me.Rank <= len(top) {
		return
	}

	// A gap marks that places between the top and the player are skipped.
	gap := ""
	if me.Rank > len(top)+1 {
		gap = "…"
	}
	gapCells := make([]string, len(s.columns))
	gapCells[0] = gap
	s.addRow(leaderboardMutedColor, nil, gapCells...)
	s.addEntry(*me, leaderboardMeColor)
}

func (s *LeaderboardScreen) addHeader() {
	titles := make([]string, len(s.columns))
	for i, col := range s.columns {
		titles[i] = col.title
	}

	s.addRow(leaderboardHeaderColor, nil, titles...)
}

func (s *LeaderboardScreen) addEntry(e contentclient.LeaderboardEntry, clr color.Color) {
	cells := make([]string, len(s.columns))
	for i, col := range s.columns {
		cells[i] = col.cell(e)
	}

	s.addRow(clr, func() { s.openMatch(e) }, cells...)
}

// addRow appends one table row, preceded by a separator line unless it is
// the first. Cells follow s.columns. Every row is its own grid with
// the same fixed column widths, so the columns line up across rows. A
// clickable row is highlighted while the cursor is over it and runs onClick
// when clicked; a nil onClick makes a plain row.
func (s *LeaderboardScreen) addRow(clr color.Color, onClick func(), cells ...string) {
	if len(s.table.Children()) > 0 {
		s.table.AddChild(widget.NewContainer(
			widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(leaderboardSeparatorColor)),
			widget.ContainerOpts.WidgetOpts(
				widget.WidgetOpts.MinSize(0, leaderboardSeparatorHeight),
				widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
			),
		))
	}

	tf := ui.TextFace(16)

	idle := image.NewNineSliceColor(color.Transparent)
	hover := image.NewNineSliceColor(leaderboardRowHoverColor)

	var row *widget.Container
	widgetOpts := []widget.WidgetOpt{widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})}
	if onClick != nil {
		widgetOpts = append(widgetOpts,
			widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
				row.SetBackgroundImage(hover)
			}),
			widget.WidgetOpts.CursorExitHandler(func(_ *widget.WidgetCursorExitEventArgs) {
				row.SetBackgroundImage(idle)
			}),
			widget.WidgetOpts.MouseButtonClickedHandler(func(_ *widget.WidgetMouseButtonClickedEventArgs) {
				onClick()
			}),
		)
	}

	row = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(idle),
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(len(s.columns)),
			widget.GridLayoutOpts.Spacing(leaderboardColSpacing, 0),
			widget.GridLayoutOpts.Padding(&widget.Insets{Left: 10, Right: 10, Top: 1, Bottom: 1}),
		)),
		widget.ContainerOpts.WidgetOpts(widgetOpts...),
	)

	for i, cell := range cells {
		col := s.columns[i]
		row.AddChild(widget.NewText(
			widget.TextOpts.Text(cell, &tf, clr),
			widget.TextOpts.Position(col.align, widget.TextPositionCenter),
			widget.TextOpts.MaxWidth(float64(col.width)),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.MinSize(col.width, leaderboardRowHeight)),
		))
	}

	s.table.AddChild(row)
}

// tableView builds the table area of a fixed size, so the panel does not
// jump while loading, with the status text centered on top of the table.
func (s *LeaderboardScreen) tableView() *widget.Container {
	s.table = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true,
			VerticalPosition:  widget.AnchorLayoutPositionStart,
		})),
	)

	statusTF := ui.TextFace(16)
	s.status = widget.NewText(
		widget.TextOpts.Text("", &statusTF, leaderboardMutedColor),
		widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter),
		widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorLayoutPositionCenter,
			VerticalPosition:   widget.AnchorLayoutPositionCenter,
		})),
	)

	area := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(leaderboardPaneColor)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(&widget.Insets{Top: 10, Bottom: leaderboardPanePadding - 10}),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(leaderboardTableWidth, leaderboardTableHeight),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	)
	area.AddChild(s.table, s.status)

	return area
}
