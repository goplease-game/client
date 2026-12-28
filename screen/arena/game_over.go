package arena

import (
	"fmt"
	"image/color"
	"math/rand/v2"
	"strconv"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/tutorial"
	"github.com/goplease-game/client/ui"
	server "github.com/goplease-game/game-server"
	sds "github.com/goplease-game/game-server/ds"
	"github.com/goplease-game/game-server/party"
	"golang.org/x/image/colornames"
)

// Colors for the You/Opponent comparison bars.
var (
	gameOverYouBarTrack = color.NRGBA{60, 60, 60, 255}
	gameOverYouBarFill  = color.NRGBA{80, 180, 255, 255}
	gameOverOppBarTrack = color.NRGBA{60, 60, 60, 255}
	gameOverOppBarFill  = color.NRGBA{255, 120, 90, 255}

	// gameOverMetaColor is the line with the round, duration and first blood.
	gameOverMetaColor = ui.RGBFromHex("d5dee8")
	// gameOverSeparator divides the parties from the stats table.
	gameOverSeparator = color.NRGBA{255, 255, 255, 40}

	gameOverStatBarWidth   = 140
	gameOverStatBarHeight  = 12
	gameOverStatLabelWidth = 150
	gameOverStatValueWidth = 36
)

// gameOverStatRows defines the ordered list of stats shown side-by-side on the game-over screen.
var gameOverStatRows = []struct {
	label string
	get   func(*server.PlayerStats) int
}{
	{"Damage dealt", func(ps *server.PlayerStats) int { return ps.DamageDealt }},
	{"Damage received", func(ps *server.PlayerStats) int { return ps.DamageReceived }},
	{"Overkill damage", func(ps *server.PlayerStats) int { return ps.OverkillDamage }},
	{"Kills", func(ps *server.PlayerStats) int { return ps.Kills }},
	{"Shield applied", func(ps *server.PlayerStats) int { return ps.ShieldApplied }},
	{"Shield destroyed", func(ps *server.PlayerStats) int { return ps.ShieldDestroyed }},
	{"Healing received", func(ps *server.PlayerStats) int { return ps.HealingReceived }},
	{"Healing wasted", func(ps *server.PlayerStats) int { return ps.HealingWasted }},
	{"Cells traveled", func(ps *server.PlayerStats) int { return ps.CellsTraveled }},
	{"Abilities used", func(ps *server.PlayerStats) int { return ps.AbilitiesUsed }},
}

// gameOverTitleSize is the size of the game-over title.
const gameOverTitleSize = 48

// showGameOverOverlay displays the game-over overlay with the given title and match statistics.
// Creates the overlay lazily on first call.
func (s *Screen) showGameOverOverlay(win bool, explain string, stats *server.Stats, localPlayerID string) {
	// A battle of an adventure won just goes on, once the last blow has
	// played out.
	if win && s.OnContinueScreen != nil {
		if s.VictoryMusic != "" {
			sfx.PlayMusic(s.VictoryMusic, false)
		}
		s.continueIn = continueDelay
		return
	}
	// A scenario is won or lost as a battle, not as a match.
	scenario := s.snapshot.EndScreen != nil
	title := "You Lose"
	if scenario {
		title = "Defeat"
	}
	titleColor := gameOverLoseColor
	if s.endless != nil && !win {
		title = endlessFallTitle(s.roundNumber, rand.IntN)
	}
	if win {
		sfx.PlayMusic(youWinMusic, false)
		title = "You Win"
		if scenario {
			title = "Victory!"
		}
		titleColor = gameOverWinColor
	} else {
		sfx.PlayMusic(youLoseMusic, false)
	}

	overlay := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0, 0, 0, 180})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				StretchHorizontal: true,
				StretchVertical:   true,
			}),
		),
	)

	panel := ui.NewPanel()
	panel.CenterControls()

	tf := ui.TextFaceBold(gameOverTitleSize)
	panel.AddContent(widget.NewText(
		widget.TextOpts.Text(title, &tf, titleColor),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
		),
	))

	if explain != "" {
		tf := ui.TextFaceBold(20)
		panel.AddContent(widget.NewText(
			widget.TextOpts.Text(explain, &tf, colornames.Whitesmoke),
			widget.TextOpts.WidgetOpts(
				widget.WidgetOpts.LayoutData(widget.RowLayoutData{
					Position: widget.RowLayoutPositionCenter,
				}),
			),
		))
	}

	switch {
	case s.endless != nil:
		panel.AddContent(s.endlessResults())
	case !win && s.DefeatResults != nil:
		panel.AddContent(s.DefeatResults())
	case s.snapshot.EndScreen != nil:
		panel.AddContent(s.scenarioResults(win, stats, localPlayerID))
	case stats != nil:
		panel.AddContent(s.gameOverHeadline(stats, localPlayerID))
		panel.AddContent(s.gameOverBody(stats, localPlayerID))
	}

	// A lost scenario is a puzzle to have another go at.
	again := "Play Again"
	if scenario && !win {
		again = "Try Again"
	}
	if s.OnContinueScreen != nil && s.RestartText != "" {
		again = s.RestartText
	}
	panel.AddControl(ui.PrimaryButton(again, 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		if s.OnRestartScreen != nil {
			s.nextScreen = s.OnRestartScreen()
		} else {
			printD("Play Again: OnRestartScreen is not set")
		}
	}))
	// A challenge leads back to the list it was picked from.
	if s.OnChallengesScreen != nil {
		panel.AddControl(ui.SecondaryButton("Back to challenges", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			s.nextScreen = s.OnChallengesScreen()
		}))
	}
	panel.AddControl(ui.SecondaryButton("Main Menu", 14, func(_ *widget.ButtonClickedEventArgs) {
		s.nextScreen = s.OnExitScreen()
	}))

	s.showGameOverPanel(overlay, panel)
}

// showGameOverPanel shows panel on overlay as the game-over window.
func (s *Screen) showGameOverPanel(overlay *widget.Container, panel *ui.Panel) {
	overlay.AddChild(panel.Build())

	s.gameOverUI = &ebitenui.UI{Container: overlay}
	s.gameOverVisible = true
}

// gameOverHeadline puts the match score under the title, large and in the
// sides' colours, and below it one line with the round, the duration and
// the first blood.
func (s *Screen) gameOverHeadline(stats *server.Stats, localPlayerID string) *widget.Container {
	you, opp := splitPlayerStats(stats, localPlayerID)

	c := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(6), //nolint:mnd
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}),
		),
	)
	center := widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})

	scoreTF := ui.TextFaceBold(40) //nolint:mnd
	score := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(14))), //nolint:mnd
		widget.ContainerOpts.WidgetOpts(center),
	)
	score.AddChild(
		widget.NewText(widget.TextOpts.Text(strconv.Itoa(you.Score), &scoreTF, gameOverYouBarFill)),
		widget.NewText(widget.TextOpts.Text(":", &scoreTF, colornames.Whitesmoke)),
		widget.NewText(widget.TextOpts.Text(strconv.Itoa(opp.Score), &scoreTF, gameOverOppBarFill)),
	)
	c.AddChild(score)

	c.AddChild(gameOverMeta(stats))

	return c
}

// gameOverMeta is the line with the game's length: its duration and the
// round it ended in.
func gameOverMeta(stats *server.Stats) *widget.Text {
	meta := fmt.Sprintf("%s  •  Round %d", formatDuration(stats.Duration()), stats.RoundNumber)
	metaTF := ui.TextFace(15) //nolint:mnd
	return widget.NewText(
		widget.TextOpts.Text(meta, &metaTF, gameOverMetaColor),
		widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
		})),
	)
}

// scenarioResults is a scenario's own end of the game, in place of the
// match's results: its objectives, each ticked off on a win and the one
// the loss broke crossed out on a loss, then the game's length and, if the
// scenario shows them, both sides' units and their stats.
func (s *Screen) scenarioResults(win bool, stats *server.Stats, localPlayerID string) *widget.Container {
	c := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(12), //nolint:mnd
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}),
		),
	)

	if text := s.snapshot.EndScreen.VictoryText; win && text != "" {
		tf := ui.TextFace(18) //nolint:mnd
		c.AddChild(widget.NewText(
			widget.TextOpts.Text(text, &tf, colornames.Whitesmoke),
			widget.TextOpts.MaxWidth(objectivesWidth),
			widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionStart),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			})),
		))
	}

	// The scenario is lost to its heroes dying, unless the player gave up.
	loss := tutorial.LossHeroDied
	if s.surrendered {
		loss = tutorial.LossNone
	}
	objectives := s.snapshot.Tutorial.Objectives
	if len(objectives) > 0 {
		states := tutorial.ObjectiveStates(objectives, win, loss)
		list := objectivesList(objectives, states, gameOverSeparator)
		list.GetWidget().LayoutData = widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}
		c.AddChild(list)
	}

	if stats != nil {
		c.AddChild(gameOverMeta(stats))
		end := s.snapshot.EndScreen
		if body := s.gameOverBodyOf(stats, localPlayerID, end.ShowUnits, end.ShowStats); body != nil {
			c.AddChild(body)
		}
	}

	return c
}

// gameOverStatsGrid builds the mirrored You/Opponent stats comparison, one row per stat;
// the score is in the headline. Each row has two bars growing outward from a center label:
// the larger value's bar fills its track completely, the smaller value's bar is sized
// relative to it.
func (s *Screen) gameOverStatsGrid(stats *server.Stats, localPlayerID string) *widget.Container {
	you, opp := splitPlayerStats(stats, localPlayerID)

	grid := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(8),
		)),
	)

	for _, row := range gameOverStatRows {
		youVal := row.get(you)
		oppVal := row.get(opp)
		grid.AddChild(s.gameOverStatRow(row.label, youVal, oppVal))
	}

	return grid
}

// gameOverStatRow builds a single row: [you bar] (you value) (label) (opp value) [opp bar].
// Both bars grow outward from the shared center toward their value's edge, so longer bars are
// immediately readable as "more" for that stat, while both numbers and the label stay together
// in the middle so the eye doesn't have to travel to the screen edges.
func (s *Screen) gameOverStatRow(label string, youVal, oppVal int) *widget.Container {
	row := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(10),
		)),
	)

	valFace := ui.TextFaceBold(14)
	labelFace := ui.TextFaceBold(14)

	row.AddChild(s.gameOverStatBar(youVal, oppVal, gameOverYouBarTrack, gameOverYouBarFill, true))

	row.AddChild(widget.NewText(
		widget.TextOpts.Text(strconv.Itoa(youVal), &valFace, gameOverYouBarFill),
		widget.TextOpts.Position(widget.TextPositionEnd, widget.TextPositionCenter),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(gameOverStatValueWidth, 0),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}),
		),
	))

	row.AddChild(widget.NewText(
		widget.TextOpts.Text(label, &labelFace, colornames.Whitesmoke),
		widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(gameOverStatLabelWidth, 0),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}),
		),
	))

	row.AddChild(widget.NewText(
		widget.TextOpts.Text(strconv.Itoa(oppVal), &valFace, gameOverOppBarFill),
		widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionCenter),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(gameOverStatValueWidth, 0),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}),
		),
	))

	row.AddChild(s.gameOverStatBar(oppVal, youVal, gameOverOppBarTrack, gameOverOppBarFill, false))

	return row
}

// gameOverStatBar builds a single horizontal progress bar sized relative to the larger of
// value and other. When inverted is true, the fill grows from the bar's right edge leftward
// (used for the "You" side, so it grows toward the center label); otherwise it grows from the
// left edge rightward (used for the "Opponent" side, growing away from the center label).
func (s *Screen) gameOverStatBar(value, other int, trackColor, fillColor color.NRGBA, inverted bool) *widget.ProgressBar {
	maxVal := max(value, other)
	maxVal = max(maxVal, 1)

	return widget.NewProgressBar(
		widget.ProgressBarOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(gameOverStatBarWidth, gameOverStatBarHeight),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}),
		),
		widget.ProgressBarOpts.Inverted(inverted),
		widget.ProgressBarOpts.Images(
			&widget.ProgressBarImage{
				Idle: image.NewNineSliceColor(trackColor),
			},
			&widget.ProgressBarImage{
				Idle: image.NewNineSliceColor(fillColor),
			},
		),
		widget.ProgressBarOpts.Values(0, maxVal, value),
		widget.ProgressBarOpts.TrackPadding(&widget.Insets{
			Top: 1, Bottom: 1, Left: 1, Right: 1,
		}),
	)
}

// splitPlayerStats returns the local player's and the opponent's PlayerStats,
// falling back to empty stats if either side is missing from the map.
func splitPlayerStats(stats *server.Stats, localPlayerID string) (you, opp *server.PlayerStats) {
	pID, _ := sds.ParseID(localPlayerID)
	you = stats.Players[pID]
	for id, ps := range stats.Players {
		if id != pID {
			opp = ps
			break
		}
	}

	if you == nil {
		you = &server.PlayerStats{}
	}
	if opp == nil {
		opp = &server.PlayerStats{}
	}

	return you, opp
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	m := d / time.Minute
	sec := (d % time.Minute) / time.Second

	return fmt.Sprintf("%02d:%02d", m, sec)
}

// gameOverBody puts the stats table between the parties both sides fielded:
// the player's own on the left, the opponent's on the right.
func (s *Screen) gameOverBody(stats *server.Stats, localPlayerID string) *widget.Container {
	return s.gameOverBodyOf(stats, localPlayerID, true, true)
}

// gameOverBodyOf is gameOverBody with the parties, the stats table or both:
// a scenario may show either alone. Nil when it is to show neither.
func (s *Screen) gameOverBodyOf(stats *server.Stats, localPlayerID string, showUnits, showStats bool) *widget.Container {
	if !showUnits && !showStats {
		return nil
	}
	you, opp := splitParties(stats, localPlayerID)

	// The name the game gave the player, as the game log shows it: the
	// username when the game knows who they are, a guest name otherwise.
	youName := s.player.Name
	if youName == "" {
		youName = "Your party"
	}
	oppName := s.opponentName
	if oppName == "" {
		oppName = "Opponent"
	}

	body := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(24),                      //nolint:mnd
			widget.RowLayoutOpts.Padding(&widget.Insets{Top: 12}), //nolint:mnd
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}),
		),
	)
	switch {
	case showUnits && showStats:
		body.AddChild(
			MatchPartyColumn(youName, you, MatchPartyStyle{TitleColor: gameOverYouBarFill}),
			gameOverDivider(),
			s.gameOverStatsGrid(stats, localPlayerID),
			gameOverDivider(),
			MatchPartyColumn(oppName, opp, MatchPartyStyle{TitleColor: gameOverOppBarFill}),
		)
	case showUnits:
		body.AddChild(
			MatchPartyColumn(youName, you, MatchPartyStyle{TitleColor: gameOverYouBarFill}),
			gameOverDivider(),
			MatchPartyColumn(oppName, opp, MatchPartyStyle{TitleColor: gameOverOppBarFill}),
		)
	default:
		body.AddChild(s.gameOverStatsGrid(stats, localPlayerID))
	}

	return body
}

// gameOverDivider is a thin vertical line as tall as the row it stands in.
func gameOverDivider() *widget.Container {
	return widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(gameOverSeparator)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(1, 0),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	)
}

// splitParties returns the local player's party snapshot and the opponent's.
// Either is nil when the server sent none.
func splitParties(stats *server.Stats, localPlayerID string) (you, opp *party.MatchSnapshot) {
	pID, _ := sds.ParseID(localPlayerID)
	for id, p := range stats.Parties {
		if id == pID {
			you = p
		} else {
			opp = p
		}
	}

	return you, opp
}
