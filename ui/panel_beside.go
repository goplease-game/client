package ui

import "github.com/ebitenui/ebitenui/widget"

// PanelContentBg is the background of a panel's content, for NoiseContainer:
// a tab in it looks a part of the panel it touches.
const PanelContentBg = panelContentBgColor

// PanelBorder is how wide the frame round a panel is.
const PanelBorder = panelBorderWidth

// BuildAt is Build, but the panel does not stand in the middle: the top left
// corner of its content, under the title, is at (x, y).
func (p *Panel) BuildAt(x, y int) *widget.Container {
	root := p.Build()
	titleH := 0
	if p.title != nil {
		_, titleH = p.title.PreferredSize()
	}
	const edge = panelShadowSpread + panelBorderWidth
	root.Children()[0].GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionStart,
		VerticalPosition:   widget.AnchorLayoutPositionStart,
		Padding:            &widget.Insets{Left: x - edge, Top: y - edge - titleH},
	}

	return root
}
