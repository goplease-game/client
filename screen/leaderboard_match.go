package screen

import (
	"context"
	"fmt"
	"log"

	"github.com/ebitenui/ebitenui/widget"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/client/ui"
)

// Spacing of the match window.
const (
	// matchWindowGap separates the summary line and the parties.
	matchWindowGap = 28
	// matchWindowSidesGap separates the two parties.
	matchWindowSidesGap = 80
	// matchWindowLineGap separates the unit lines of a party.
	matchWindowLineGap = 14
)

// matchLoad is a match loaded for the match window, or why it could not be.
type matchLoad struct {
	entry contentclient.LeaderboardEntry
	match *contentclient.GameMatch
	err   error
}

// openMatch loads the match of leaderboard entry e in the background; the
// match window opens once it is here. A click while a window is open or a
// match is loading does nothing.
func (s *LeaderboardScreen) openMatch(e contentclient.LeaderboardEntry) {
	if s.match != nil || s.loadingMatch {
		return
	}
	s.loadingMatch = true

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), leaderboardLoadTimeout)
		defer cancel()

		m, err := s.content.GameMatch(ctx, e.MatchID)
		s.matches <- matchLoad{entry: e, match: m, err: err}
	}()
}

// showMatch opens the window of a loaded match: both sides' parties as
// they fielded them, the winner on the left.
func (s *LeaderboardScreen) showMatch(l matchLoad) {
	s.loadingMatch = false

	title := l.entry.Username + "'s " + s.board.entry
	s.match = &modal{}
	panel := ui.NewDialog(title, s.match.close)
	panel.ContentInsets(widget.Insets{Top: 24, Left: 36, Right: 36, Bottom: 32}) //nolint:mnd

	if l.err != nil {
		log.Printf("[leaderboard] load match %s: %v", l.entry.MatchID, l.err)
		panel.AddContent(rosterText("Could not load the match. Check your connection and try again.", 15, leaderboardMutedColor)) //nolint:mnd
	} else {
		panel.AddContent(column(matchWindowGap,
			centered(rosterText(matchSummary(l.entry), 15, leaderboardMutedColor)), //nolint:mnd
			centered(row(matchWindowSidesGap, matchSides(l.match, s.board.endless)...)),
		))
	}

	s.match.open(s.ui, s.screenW, s.screenH, panel.Build(), func() { s.match = nil })
}

// matchSummary is the line under the match window's title.
func matchSummary(e contentclient.LeaderboardEntry) string {
	//nolint:gosmopolitan // in the player's own time zone, like the table
	return fmt.Sprintf("Score %d  •  %d rounds  •  %s",
		e.Score, e.Rounds, e.EndedAt.Local().Format("2 Jan 2006, 15:04"))
}

// matchSides is one party column per side, the winner first, its name in
// the highlight colour. An endless run has only the runner's: the bot's
// enemies were never the party it started with.
func matchSides(m *contentclient.GameMatch, endless bool) []widget.PreferredSizeLocateableWidget {
	sides := make([]widget.PreferredSizeLocateableWidget, 0, len(m.Results))
	for _, r := range m.Results {
		if endless && r.PlayerType == contentclient.PlayerTypeBot {
			continue
		}
		style := arena.MatchPartyStyle{Gap: matchWindowLineGap}
		if r.Won {
			style.TitleColor = leaderboardMeColor
		}
		sides = append(sides, arena.MatchPartyColumn(r.Name, r.Party, style))
	}

	return sides
}
