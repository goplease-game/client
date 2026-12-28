package arena

import (
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// buildToolTipBase creates the common tooltip shell: a bordered vertical
// container with a header row consisting of an icon and a title.
// Callers (ability panel, unit panel) append their own content rows to the
// returned container. note, unless it is empty, is at the right end
// of the header, smaller.
func buildToolTipBase(icon *ebiten.Image, title, note string) *widget.Container {
	c := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewBorderedNineSliceColor(ttBgColor, ttBorderColor, 2)),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(8)),
			widget.RowLayoutOpts.Spacing(4),
		)),
		widget.ContainerOpts.AutoDisableChildren(),
	)

	columns := 2
	if note != "" {
		columns++
	}
	header := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(columns),
			widget.GridLayoutOpts.Stretch([]bool{false, true, false}[:columns], []bool{false}),
			widget.GridLayoutOpts.Spacing(8, 0),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	)
	header.AddChild(widget.NewGraphic(
		widget.GraphicOpts.Image(icon),
		widget.GraphicOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(24, 24),
		),
	))
	titleGap := 0
	if note != "" {
		titleGap = 16
	}
	header.AddChild(widget.NewText(
		widget.TextOpts.Text(title, &toolTipTitleTF, ttTitleColor),
		widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionCenter),
		// On the title, not the note: padded, a text at the end is drawn off it.
		widget.TextOpts.Padding(&widget.Insets{Right: titleGap}),
	))
	if note != "" {
		header.AddChild(widget.NewText(
			widget.TextOpts.Text(note, &toolTipTextTF, mpColor),
			widget.TextOpts.Position(widget.TextPositionEnd, widget.TextPositionCenter),
		))
	}

	c.AddChild(header)
	return c
}
