package screen

import (
	"fmt"
	"image/color"
	"log"

	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/client/updater"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// linkRetry is the "try again" link after a failed update.
const linkRetry = "update-retry"

var (
	// updateOffered is set once the player was asked to update, so the
	// question comes once per run, not at every return to the main menu.
	updateOffered bool
	// updateAccepted is set once the player agreed to update: the game
	// restarts into the new version as soon as it is downloaded.
	updateAccepted bool
)

// updateText is the footer line that tells how the auto-update goes.
func (s *MainScreen) updateText(face *text.Face) *widget.Text {
	t := widget.NewText(
		widget.TextOpts.ProcessBBCode(true),
		widget.TextOpts.LinkClickedHandler(func(args *widget.LinkEventArgs) {
			if args.Id == linkRetry {
				s.startUpdate()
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

// clientLine puts the client version text in a row with the update notice
// after it, hidden until refreshUpdate shows it.
func (s *MainScreen) clientLine(clientV *widget.Text, face *text.Face) *widget.Container {
	row := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(8),
		)),
	)
	centred := widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})
	clientV.GetWidget().LayoutData = widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}
	row.AddChild(clientV)

	s.updateNotice = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(8),
		)),
		widget.ContainerOpts.WidgetOpts(centred),
	)
	s.updateNotice.AddChild(widget.NewText(
		widget.TextOpts.Text("- New version is out!", face, game.LinkHoverColor),
		widget.TextOpts.WidgetOpts(centred),
	))
	btn := ui.TightButton("Update now", 12, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.startUpdate()
	})
	btn.GetWidget().LayoutData = widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}
	s.updateNotice.AddChild(btn)
	s.updateNotice.GetWidget().SetVisibility(widget.Visibility_Hide)
	row.AddChild(s.updateNotice)

	return row
}

// refreshUpdate asks the player once whether to update when a new version
// is found, shows the download's progress, and restarts into the new
// version once it is downloaded. Only the main menu does this, so a match
// is never interrupted.
func (s *MainScreen) refreshUpdate() {
	st := updater.Current()

	var label string
	switch st.State {
	case updater.Available:
		// Asked about once per version; put off, it waits after the client
		// version, also at later starts.
		if !updateDismissed(st.Latest) && !updateOffered && !s.rejoinOpen {
			updateOffered = true
			s.offerUpdate(st.Latest)
		}
	case updater.Downloading:
		label = fmt.Sprintf("Downloading %s... %d%%", st.Latest, st.Percent())
	case updater.Ready:
		label = "Restarting..."
		if updateAccepted {
			s.applyUpdate()
		}
	case updater.Restarting:
		label = "Restarting..."
	case updater.Installed:
		label = fmt.Sprintf("Update %s is installed: restart the game to use it.", st.Latest)
	case updater.Failed:
		// Without a known release (offline, rate limited) there is nothing to say.
		if st.Latest != "" {
			label = fmt.Sprintf("[color=%s]Update %s failed:[/color] ", badColor, st.Latest)
			if updater.CanRetry() {
				label += fmt.Sprintf("[link=%s]try again[/link] or ", linkRetry)
			}
			label += "[link=latest-releases]download manually[/link]"
		}
	case updater.Disabled, updater.Checking, updater.UpToDate:
	}

	notice := widget.Visibility_Hide
	if st.State == updater.Available && updateDismissed(st.Latest) {
		notice = widget.Visibility_Show
	}
	if s.updateNotice.GetWidget().GetVisibility() != notice {
		s.updateNotice.GetWidget().SetVisibility(notice)
	}

	if s.updateV.Label != label {
		s.updateV.Label = label
	}
	if s.updateProgress != nil && s.updateProgress.Label != label {
		s.updateProgress.Label = label
	}
}

// offerUpdate asks the player whether to download the new version and
// restart into it. Later is remembered: the game does not ask about this
// version again, the footer offers it instead.
func (s *MainScreen) offerUpdate(latest string) {
	m := &modal{}
	panel := ui.NewDialog("Update", m.close)
	panel.AddContent(rosterText(
		fmt.Sprintf("A new version %s is available (you have %s). Download it and restart the game?", latest, game.Version),
		16, leaderboardTextColor, widget.TextOpts.MaxWidth(unitConfirmWidth))) //nolint:mnd
	panel.AddControl(
		ui.SecondaryButton("Update now", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			updateAccepted = true // before close, so it does not count as Later
			m.close()
			s.startUpdate()
		}),
		ui.SecondaryButton("Later", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			m.close()
		}),
	)

	// Closed any way but Update now counts as Later.
	m.open(s.ui, s.screenW, s.screenH, panel.Build(), func() {
		if !updateAccepted {
			dismissUpdate(latest)
		}
	})
}

// startUpdate downloads the new version and shows how it goes; the game
// restarts once it is downloaded. Closing the window keeps the download
// going, with its progress in the footer.
// Try again comes here too: it replaces the window it was clicked in.
func (s *MainScreen) startUpdate() {
	updateAccepted = true
	updater.Download()

	if s.updateModal != nil {
		s.updateModal.close()
	}
	m := &modal{}
	s.updateModal = m
	panel := ui.NewDialog("Updating", m.close)
	// The same line as in the footer, so its links work here too; wide
	// enough for the longest one, as the window does not grow.
	face := ui.TextFace(16) //nolint:mnd
	progress := s.updateText(&face)
	progress.GetWidget().MinWidth = unitConfirmWidth
	s.updateProgress = progress
	panel.AddContent(progress)
	s.refreshUpdate()

	// The window being replaced may close after the new one opened: forget
	// only what is still this window's.
	m.open(s.ui, s.screenW, s.screenH, panel.Build(), func() {
		if s.updateModal == m {
			s.updateModal = nil
		}
		if s.updateProgress == progress {
			s.updateProgress = nil
		}
	})
}

func (s *MainScreen) applyUpdate() {
	err := updater.Apply()
	if err != nil {
		log.Println("apply update:", err)
		return
	}
	s.exit = true
}

// updateDismissed reports whether the player said Later to version.
func updateDismissed(version string) bool {
	return config.Get().UpdateDismissed == version
}

// dismissUpdate remembers that the player said Later to version, so it is
// not asked about again, even after a restart.
func dismissUpdate(version string) {
	config.Get().UpdateDismissed = version
	err := config.Save()
	if err != nil {
		log.Println("remember dismissed update:", err)
	}
}
