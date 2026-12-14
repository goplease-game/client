package arena

import (
	"image/color"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/tutorial"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	objectiveTextSize  = 16
	objectiveCheckSize = 18
	objectiveRowPad    = 8
	objectivesWidth    = 420 // the list's least width, so its separators show
)

var (
	// objectiveCheckColor greys the box out: an objective is not met yet.
	objectiveCheckColor = ui.RGBFromHex("8a9bab")
	// objectiveMetColor ticks a met objective off; a failed one is crossed
	// out in the "You Lose" colour.
	objectiveMetColor = ui.RGBFromHex("3ddc84")
	// objectiveSepColor is the line between the rows, on the briefing's
	// panel and on the objectives window alike.
	objectiveSepColor = color.NRGBA{R: 0, G: 0, B: 0, A: 35}
)

// objectiveCheck is the box before an objective: empty and grey while it
// is pending, ticked green once met, crossed red once failed.
func objectiveCheck(state tutorial.ObjectiveState) *ebiten.Image {
	switch state {
	case tutorial.ObjectiveMet:
		return asset.Icon(asset.IconSquareCheck, objectiveCheckSize, objectiveMetColor)
	case tutorial.ObjectiveFailed:
		return asset.Icon(asset.IconSquareX, objectiveCheckSize, gameOverLoseColor)
	default:
		return asset.Icon(asset.IconSquare, objectiveCheckSize, objectiveCheckColor)
	}
}

// objectivesList lists a scenario's objectives one a row, each after its
// checkbox, with a thin line of sep between the rows. states says where
// each stands; nil leaves them all pending.
func objectivesList(objectives []tutorial.Objective, states []tutorial.ObjectiveState, sep color.Color) *widget.Container {
	list := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
			widget.WidgetOpts.MinSize(objectivesWidth, 0),
		),
	)

	tf := ui.TextFace(objectiveTextSize)
	for i, o := range objectives {
		if i > 0 {
			list.AddChild(widget.NewContainer(
				widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(sep)),
				widget.ContainerOpts.WidgetOpts(
					widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
					widget.WidgetOpts.MinSize(0, 1),
				),
			))
		}

		row := widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
				widget.RowLayoutOpts.Spacing(10), //nolint:mnd
				widget.RowLayoutOpts.Padding(&widget.Insets{Top: objectiveRowPad, Bottom: objectiveRowPad}),
			)),
		)
		state := tutorial.ObjectivePending
		if i < len(states) {
			state = states[i]
		}
		row.AddChild(widget.NewGraphic(
			widget.GraphicOpts.Image(objectiveCheck(state)),
			widget.GraphicOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			})),
		))
		row.AddChild(widget.NewText(
			widget.TextOpts.Text(o.Text, &tf, tutorialTextColor),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			})),
		))
		list.AddChild(row)
	}

	return list
}

// openObjectives shows the scenario's objectives in a window over the game,
// in the game menu's place: Esc or the window's × closes it.
func (s *Screen) openObjectives() {
	s.openMenuOverlay(s.createObjectivesWindow())
}

// briefingText joins the text of a briefing's own steps, its objectives
// left out, one paragraph each: the scenario's story, to read again.
// Pictures in the steps are left out too.
func briefingText(ch tutorial.Chapter) string {
	var paras []string
	for _, step := range ch.Steps {
		var para strings.Builder
		for _, seg := range parseTutorialMessage(expandTutorialKeys(step.Message, config.Get().Keybindings)) {
			para.WriteString(seg.text)
		}
		if p := strings.TrimSpace(para.String()); p != "" {
			paras = append(paras, p)
		}
	}
	return strings.Join(paras, "\n\n")
}

// createObjectivesWindow builds a full-screen semi-transparent overlay with
// a centered window headed by the scenario's name: its objectives, and
// under them the briefing's story.
func (s *Screen) createObjectivesWindow() *widget.Container {
	overlay := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0, 0, 0, 160})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				StretchHorizontal: true,
				StretchVertical:   true,
			}),
		),
	)

	ch := s.snapshot.Tutorial
	dialog := ui.NewDialog(ch.Name, s.closeGameMenu)
	dialog.AddContent(objectivesList(ch.Objectives, nil, objectiveSepColor))
	if story := briefingText(ch); story != "" {
		// A gap sets the story apart from the list above it.
		holder := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Padding(&widget.Insets{Top: 12}), //nolint:mnd
		)))
		tf := ui.TextFace(objectiveTextSize)
		holder.AddChild(widget.NewText(
			widget.TextOpts.Text(story, &tf, tutorialTextColor),
			widget.TextOpts.MaxWidth(objectivesWidth),
		))
		dialog.AddContent(holder)
	}
	overlay.AddChild(dialog.Build())

	return overlay
}
