package screen

import (
	"fmt"
	"image/color"
	"log"

	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/client/updater"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const linkRestart = "update-restart"

// updateOffered is set once the player was asked to update, so the question
// comes once per run, not at every return to the main menu.
var updateOffered bool

// updateText is the footer line that tells how the auto-update goes.
func (s *MainScreen) updateText(face *text.Face) *widget.Text {
	t := widget.NewText(
		widget.TextOpts.ProcessBBCode(true),
		widget.TextOpts.LinkClickedHandler(func(args *widget.LinkEventArgs) {
			if args.Id == linkRestart {
				s.applyUpdate()
				return
			}
			err := game.OpenLink(args.Id)
			if err != nil {
				fmt.Printf("open URL error: %v\n", err)
			}
		}),
		widget.TextOpts.Text("", face, color.White),
		widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionStart),
	)
	game.SetLinksTheme(t.GetWidget())
	return t
}

// refreshUpdate shows the updater's progress in the footer and, once a new
// version is downloaded, asks the player whether to restart into it. Only
// the main menu asks, so a match is never interrupted.
func (s *MainScreen) refreshUpdate() {
	st := updater.Current()

	var label string
	switch st.State {
	case updater.Downloading:
		label = fmt.Sprintf("Downloading update %s... %d%%", st.Latest, st.Percent())
	case updater.Ready:
		label = fmt.Sprintf("Update %s is ready: [link=%s]restart to update[/link]", st.Latest, linkRestart)
		if !updateOffered && !s.rejoinOpen {
			updateOffered = true
			s.offerUpdate(st.Latest)
		}
	case updater.Restarting:
		label = "Restarting..."
	case updater.Failed:
		// Without a known release (offline, rate limited) there is nothing to say.
		if st.Latest != "" {
			label = fmt.Sprintf("[color=%s]Update %s failed[/color], [link=latest-releases]download it[/link]", badColor, st.Latest)
		}
	case updater.Disabled, updater.Checking, updater.UpToDate:
	}

	if s.updateV.Label != label {
		s.updateV.Label = label
	}
}

// offerUpdate asks the player to restart into the downloaded version.
// Later keeps the current one running; the update is installed when the
// game is closed and runs from the next start.
func (s *MainScreen) offerUpdate(latest string) {
	m := &modal{}
	panel := ui.NewDialog("Update", m.close)
	panel.AddContent(rosterText(
		fmt.Sprintf("A new version %s is available (you have %s). Restart the game to update now?", latest, game.Version),
		16, leaderboardTextColor, widget.TextOpts.MaxWidth(unitConfirmWidth))) //nolint:mnd
	panel.AddControl(
		ui.SecondaryButton("Update now", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			m.close()
			s.applyUpdate()
		}),
		ui.SecondaryButton("Later", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			m.close()
		}),
	)

	m.open(s.ui, s.screenW, s.screenH, panel.Build(), nil)
}

func (s *MainScreen) applyUpdate() {
	err := updater.Apply()
	if err != nil {
		log.Println("apply update:", err)
		return
	}
	s.exit = true
}
