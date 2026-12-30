package screen

import (
	"slices"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/goplease-game/client/backdrop"
	"github.com/goplease-game/client/screen/crawler"
	"github.com/goplease-game/client/ui"
)

// A report opens in place of the list, and gives it back.
func TestHistoryOpensAReport(t *testing.T) {
	won, lost := crawler.Record{Seed: 1, Over: true, Won: true, Levels: 10, Depth: 10}, crawler.Record{Seed: 2, Over: true, Lost: true, Levels: 10, Depth: 3}
	for _, r := range []*crawler.Record{&won, &lost} {
		r.Heroes = []crawler.Face{{Name: "Bas", Portrait: "bas"}}
		r.Party = r.Heroes
	}
	won.Score, lost.Tally.Time = 900, time.Hour
	won.Ended, lost.Ended = time.Unix(100, 0), time.Unix(200, 0)
	s := &HistoryScreen{bg: backdrop.New(backdrop.Kind(0), 1280, 720)}
	panel := ui.NewPanel("Adventure History")
	table := s.table([]crawler.Record{won, lost})
	panel.AddContent(table)
	if w, _ := table.PreferredSize(); w > historyWidth+ui.ScrollSliderWidth {
		t.Errorf("the rows are %d wide", w)
	}
	// The last is first; a click on a column puts the most of it first, and one more the least.
	clicks := []*historySort{historyByScore, historyByScore, historyByTime, historyByDate, historyByDate}
	order := make([]int64, 0, len(clicks)+1)
	order = append(order, s.sorted()[0].Seed)
	for _, by := range clicks {
		s.sortBy(by)
		order = append(order, s.sorted()[0].Seed)
	}
	if !slices.Equal(order, []int64{2, 1, 2, 2, 2, 1}) {
		t.Errorf("the first are %v", order)
	}
	list := &ebitenui.UI{Container: panel.Build()}
	s.ui = list

	s.openReport(&lost)
	if s.ui == list || s.list != list {
		t.Fatal("no report is open")
	}
	s.closeReport()
	if s.ui != list || s.list != nil {
		t.Error("there is no way back to the list")
	}
}
