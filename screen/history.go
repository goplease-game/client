package screen

import (
	"encoding/json"
	"fmt"
	"image/color"
	"log"
	"slices"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/backdrop"
	"github.com/goplease-game/client/savefile"
	"github.com/goplease-game/client/screen/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	// The columns of the history.
	historyDateW    = 150
	historyPartyW   = 124
	historyOutcomeW = 300
	historyTimeW    = 90
	historyScoreW   = 80
	historyColGap   = 14
	historyPad      = 16 // at the sides of a row
	historyWidth    = historyDateW + historyPartyW + historyOutcomeW + historyTimeW + historyScoreW +
		4*historyColGap + 2*historyPad
	historyRowHeight = 36
	historyText      = 16
	historyFace      = 28
	historyFaceGap   = 4
	// historyChrome is the height the panel takes around the rows: the title, the names of the
	// columns, Back, the frame, the shadow and a margin to the window's edges.
	historyChrome = 240
	// historyDate is how the end of an adventure is written.
	historyDate = "Jan 2, 2006 15:04"
)

// historySort is a column the history can be sorted by.
type historySort struct {
	name string
	// of returns the adventures, those with the most of it first.
	of func(history []crawler.Record) []*crawler.Record
}

var (
	historyByDate  = &historySort{"Date", crawler.ByDate}
	historyByTime  = &historySort{"Time", crawler.ByTime}
	historyByScore = &historySort{"Score", crawler.ByScore}
)

// hasHistory reports whether any adventure is over.
func hasHistory() bool {
	data, err := savefile.LoadHistory()
	if err != nil {
		log.Println(err)
	}

	return len(data) > 0
}

// loadHistory returns the adventures over, the last first.
func loadHistory() ([]crawler.Record, error) {
	data, err := savefile.LoadHistory()
	if err != nil || len(data) == 0 {
		return nil, err
	}
	var records []crawler.Record
	err = json.Unmarshal(data, &records) //nolint:musttag // by the names of the fields
	if err != nil {
		return nil, fmt.Errorf("history: %w", err)
	}

	return records, nil
}

// recordAdventure puts r into the history. A history that cannot be read is left as it is.
func recordAdventure(r *crawler.Record) {
	records, err := loadHistory()
	if err != nil {
		log.Println(err)
		return
	}
	data, err := json.Marshal(crawler.AddRecord(records, r)) //nolint:musttag // by the names of the fields
	if err == nil {
		err = savefile.StoreHistory(data)
	}
	if err != nil {
		log.Println(err)
	}
}

// recordGivenUp puts the adventure the player leaves for a new one into the history; a is nil
// if there is none.
func recordGivenUp(a *savedAdventure) {
	if a == nil {
		return
	}
	r, err := crawler.RecordOfSave(a.data)
	if err != nil {
		log.Println(err)
		return
	}
	if r.Begun() {
		recordAdventure(r)
	}
}

// HistoryScreen lists the adventures over, the last first until the player clicks the name of
// another column. A click on an adventure opens its report.
type HistoryScreen struct {
	ui   *ebitenui.UI
	list *ebitenui.UI // the list, while a report is open in its place
	bg   backdrop.Backdrop
	// scroll has the rows; nil if there are none.
	scroll       *ui.ScrollArea
	header, rows *widget.Container
	records      []crawler.Record
	by           *historySort // what the rows are sorted by
	least        bool         // whether those with the least of it are first
	main         *MainScreen
	next         game.Screen
}

// NewHistoryScreen creates the screen of the adventures over. Back returns to main.
func NewHistoryScreen(main *MainScreen) *HistoryScreen {
	records, err := loadHistory()
	if err != nil {
		log.Println(err)
	}
	s := &HistoryScreen{main: main, bg: main.bg}

	panel := ui.NewPanel("Adventure History")
	switch {
	case err != nil:
		panel.AddContent(rosterText("Your past adventures could not be read.", historyText, leaderboardMutedColor))
	case len(records) == 0:
		panel.AddContent(rosterText("None yet. Once an adventure is over, you will find it here.", historyText, leaderboardMutedColor))
	default:
		// The rows run edge to edge, as those of the challenges.
		panel.ContentPadding(0)
		panel.AddContent(s.table(records))
	}
	panel.AddControl(ui.SecondaryButton("Back", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.next = s.main
	}))
	s.ui = &ebitenui.UI{Container: panel.Build()}

	return s
}

// Update advances the screen. Esc closes the report, or goes back.
func (s *HistoryScreen) Update(_ *game.Game) (game.Screen, error) {
	s.bg.Update()
	s.ui.Update()
	if s.list == nil && s.scroll != nil && s.scroll.Fit() {
		s.ui.Container.RequestRelayout()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if s.list == nil {
			return s.main, nil
		}
		s.closeReport()
	}
	if s.next != nil {
		next := s.next
		s.next = nil

		return next, nil
	}

	return s, nil
}

// Draw renders the screen.
func (s *HistoryScreen) Draw(screen *ebiten.Image) {
	s.bg.Draw(screen)
	s.ui.Draw(screen)
}

// Resize fits the backdrop to the window, and the rows to what the rest of the panel leaves.
func (s *HistoryScreen) Resize(width, height int) {
	s.bg.Resize(width, height)
	if s.scroll != nil {
		s.scroll.SetMaxHeight(height - historyChrome)
	}
	s.ui.Container.RequestRelayout()
}

// openReport shows the report of r in place of the list.
func (s *HistoryScreen) openReport(r *crawler.Record) {
	if s.list != nil {
		return
	}
	panel := ui.NewPanel(r.Ended.Local().Format(historyDate)) //nolint:gosmopolitan // the player's own time
	panel.AddContent(r.Report())
	panel.AddControl(ui.SecondaryButton("Back", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.closeReport()
	}))
	s.list, s.ui = s.ui, &ebitenui.UI{Container: panel.Build()}
}

// closeReport goes back to the list, where it was scrolled to.
func (s *HistoryScreen) closeReport() {
	if s.list != nil {
		s.ui, s.list = s.list, nil
	}
}

// table is the names of the columns over the rows.
func (s *HistoryScreen) table(records []crawler.Record) *widget.Container {
	s.records = records
	s.header, s.rows = historyRow(), column(0)
	s.rows.GetWidget().MinWidth = historyWidth
	s.scroll = ui.NewEdgeScrollArea(s.rows, historyWidth)
	s.sortBy(historyByDate)

	return column(0, s.header, s.scroll.Root)
}

// sortBy puts the adventures with the most of by first, or, if they are already, last.
func (s *HistoryScreen) sortBy(by *historySort) {
	s.least = s.by == by && !s.least
	s.by = by

	s.header.RemoveChildren()
	s.header.AddChild(
		s.sortHead(historyByDate, historyDateW, widget.TextPositionStart),
		historyCell("Party", historyPartyW, widget.TextPositionStart, leaderboardHeaderColor),
		historyCell("Outcome", historyOutcomeW, widget.TextPositionStart, leaderboardHeaderColor),
		s.sortHead(historyByTime, historyTimeW, widget.TextPositionEnd),
		s.sortHead(historyByScore, historyScoreW, widget.TextPositionEnd),
	)

	s.rows.RemoveChildren()
	for _, r := range s.sorted() {
		s.rows.AddChild(challengeSeparator(), s.record(r))
	}
	s.scroll.ToTop()
}

// sorted returns the adventures as they are listed.
func (s *HistoryScreen) sorted() []*crawler.Record {
	records := s.by.of(s.records)
	if s.least {
		slices.Reverse(records)
	}

	return records
}

// sortHead is the name of a column to sort by, with an arrow if the rows are. A click on it
// sorts them.
func (s *HistoryScreen) sortHead(by *historySort, width int, at widget.TextPosition) widget.PreferredSizeLocateableWidget {
	name, clr := by.name, leaderboardHeaderColor
	if s.by == by {
		arrow := "▼"
		if s.least {
			arrow = "▲"
		}
		// The name stays in line with the column.
		if at == widget.TextPositionEnd {
			name = arrow + " " + name
		} else {
			name += " " + arrow
		}
		clr = leaderboardTextColor
	}
	cell := historyCell(name, width, at, clr)
	for _, opt := range []widget.WidgetOpt{
		widget.WidgetOpts.CursorHovered(input.CURSOR_POINTER),
		widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
			cell.SetColor(leaderboardTextColor)
		}),
		widget.WidgetOpts.CursorExitHandler(func(_ *widget.WidgetCursorExitEventArgs) {
			cell.SetColor(clr)
		}),
		widget.WidgetOpts.MouseButtonClickedHandler(func(args *widget.WidgetMouseButtonClickedEventArgs) {
			if args.Button == ebiten.MouseButtonLeft {
				s.sortBy(by)
			}
		}),
	} {
		opt(cell.GetWidget())
	}

	return cell
}

// record is the row of r.
func (s *HistoryScreen) record(r *crawler.Record) *widget.Container {
	clr := leaderboardTextColor
	if r.Won || r.Endless {
		clr = leaderboardMeColor
	}
	party := row(historyFaceGap)
	for _, h := range r.Heroes {
		party.AddChild(widget.NewGraphic(widget.GraphicOpts.Image(ui.PortraitImage(h.Portrait, historyFace))))
	}
	faces := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(historyPartyW, historyRowHeight)),
	)
	party.GetWidget().LayoutData = widget.AnchorLayoutData{VerticalPosition: widget.AnchorLayoutPositionCenter}
	faces.AddChild(party)

	line := historyRow(
		historyCell(r.Ended.Local().Format(historyDate), historyDateW, widget.TextPositionStart, leaderboardMutedColor), //nolint:gosmopolitan // the player's own time
		faces,
		historyCell(r.Outcome(), historyOutcomeW, widget.TextPositionStart, clr),
		historyCell(r.Lasted(), historyTimeW, widget.TextPositionEnd, leaderboardTextColor),
		historyCell(r.Points(), historyScoreW, widget.TextPositionEnd, leaderboardTextColor),
	)
	for _, opt := range []widget.WidgetOpt{
		// The hand says the row is clickable: it has no button.
		widget.WidgetOpts.CursorHovered(input.CURSOR_POINTER),
		widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
			line.SetBackgroundImage(image.NewNineSliceColor(challengeHoverColor))
		}),
		widget.WidgetOpts.CursorExitHandler(func(_ *widget.WidgetCursorExitEventArgs) {
			line.SetBackgroundImage(image.NewNineSliceColor(color.Transparent))
		}),
		// Clicked, not Released, as in the challenges.
		widget.WidgetOpts.MouseButtonClickedHandler(func(args *widget.WidgetMouseButtonClickedEventArgs) {
			if args.Button == ebiten.MouseButtonLeft {
				s.openReport(r)
			}
		}),
	} {
		opt(line.GetWidget())
	}

	return line
}

// historyRow puts cells side by side, each as wide as its column.
func historyRow(cells ...widget.PreferredSizeLocateableWidget) *widget.Container {
	c := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(historyColGap),
			widget.RowLayoutOpts.Padding(&widget.Insets{Left: historyPad, Right: historyPad}),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	c.AddChild(cells...)

	return c
}

// historyCell is text in a column that wide.
func historyCell(text string, width int, at widget.TextPosition, clr color.Color) *widget.Text {
	return rosterText(text, historyText, clr,
		widget.TextOpts.Position(at, widget.TextPositionCenter),
		widget.TextOpts.WidgetOpts(widget.WidgetOpts.MinSize(width, historyRowHeight)))
}
