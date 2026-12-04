package screen

import (
	stdImage "image"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ui"
)

// modal is a window centred over a dimmed screen. It closes on a click
// outside it or a call to close.
type modal struct {
	closeDim    widget.RemoveWindowFunc
	closeWindow widget.RemoveWindowFunc
}

// close removes the window; its closed handler removes the dimmed layer.
// It does nothing before open.
func (m *modal) close() {
	if m.closeWindow != nil {
		m.closeWindow()
	}
}

// open shows contents in the middle of a screen of the given size. onClose
// runs once the window is gone, however it was closed.
func (m *modal) open(gameUI *ebitenui.UI, screenW, screenH int, contents *widget.Container, onClose func()) {
	dim := widget.NewWindow(
		widget.WindowOpts.Contents(widget.NewContainer(
			widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(ui.RGBFromHex("000000", 55))), //nolint:mnd
		)),
		widget.WindowOpts.Location(stdImage.Rect(0, 0, screenW, screenH)),
		widget.WindowOpts.BlockLower(true),
		widget.WindowOpts.CloseMode(widget.NONE),
	)

	w, h := contents.PreferredSize()
	x, y := (screenW-w)/2, max((screenH-h)/2, 0) //nolint:mnd

	window := widget.NewWindow(
		widget.WindowOpts.Contents(contents),
		widget.WindowOpts.Modal(),
		widget.WindowOpts.CloseMode(widget.CLICK_OUT),
		widget.WindowOpts.Location(stdImage.Rect(x, y, x+w, y+h)),
		widget.WindowOpts.ClosedHandler(func(_ *widget.WindowClosedEventArgs) {
			m.closeDim()
			if onClose != nil {
				onClose()
			}
		}),
	)

	m.closeDim = gameUI.AddWindow(dim)
	m.closeWindow = gameUI.AddWindow(window)
}
