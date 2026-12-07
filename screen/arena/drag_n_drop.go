package arena

import (
	"image/color"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/sfx"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// dndUnit builds and caches the drag widget for a unit card.
// It implements the EbitenUI DragAndDrop creator interface.
type dndUnit struct {
	unit       *ds.Unit
	dragWidget *widget.Container // lazily created and reused across drags
}

// Create returns the drag widget and the unit as the drop payload.
// The widget is created once and reused on subsequent drags.
func (d *dndUnit) Create(_ widget.HasWidget) (*widget.Container, any) {
	if d.dragWidget == nil {
		d.dragWidget = widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		)
		d.dragWidget.AddChild(widget.NewGraphic(
			widget.GraphicOpts.Image(dragUnitImage(d.unit)),
			widget.GraphicOpts.WidgetOpts(
				widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
					HorizontalPosition: widget.AnchorLayoutPositionCenter,
					VerticalPosition:   widget.AnchorLayoutPositionCenter,
				}),
			),
		))
	}

	sfx.Play(unitDragSound)
	return d.dragWidget, d.unit
}

// dragUnitPortraitSize is the portrait size inside the dragged unit's circle,
// a little smaller than on the hand card.
const dragUnitPortraitSize = 44

// dragUnitShadowOffset is how far below the dragged unit's circle its shadow falls.
const dragUnitShadowOffset = 4

// dragUnitImage draws what follows the cursor while a unit is dragged: the
// unit's portrait on a round background the size of a hand card, with a soft
// shadow under it. The shadow only adds room at the bottom, so the circle
// keeps its place relative to the cursor.
func dragUnitImage(u *ds.Unit) *ebiten.Image {
	const size = unitCardSize
	img := ebiten.NewImage(size, size+dragUnitShadowOffset)

	// Soft edge: stacked translucent circles, darkest in the middle.
	for i, alpha := range []uint8{0x20, 0x30, 0x40} {
		vector.FillCircle(img, size/2, size/2+dragUnitShadowOffset, float32(size/2-i),
			color.NRGBA{A: alpha}, true)
	}
	vector.FillCircle(img, size/2, size/2, size/2, unitDragBgColor, true)

	portrait := unitImage(u, dragUnitPortraitSize)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(
		float64(size-portrait.Bounds().Dx())/2,
		float64(size-portrait.Bounds().Dy())/2,
	)
	img.DrawImage(portrait, op)
	return img
}

// dndHandler manages drag-and-drop interactions for placing units onto safe-zone cells.
// It highlights valid drop targets when a drag starts and tracks the hovered cell.
type dndHandler struct {
	*dndUnit

	safeCells   []*DropZoneCell // all safe-zone cells that can receive a drop
	currentCell *DropZoneCell   // cell currently under the dragged card; nil if none
	canDrag     func() bool     // returns false when dragging is not allowed (e.g. not the player's turn)
	onDragStart func()          // optional; called when a drag actually begins
	onDragEnd   func()          // optional; called when a drag ends, dropped or cancelled
}

// Create is called by EbitenUI when a drag begins.
// Returns nil to cancel the drag if canDrag reports false.
// Otherwise highlights all safe-zone cells and delegates to dndUnit.Create.
func (d *dndHandler) Create(parent widget.HasWidget) (*widget.Container, any) {
	if !d.canDrag() {
		return nil, nil
	}

	for _, sc := range d.safeCells {
		sc.SetHighlight(true)
	}
	if d.onDragStart != nil {
		d.onDragStart()
	}

	return d.dndUnit.Create(parent)
}

// Update is called each frame while a drag is in progress.
// It tracks which safe-zone cell is currently hovered and updates its tint.
func (d *dndHandler) Update(canDrop bool, target widget.HasWidget, _ any) {
	if d.currentCell != nil {
		d.currentCell.SetHover(false)
		d.currentCell = nil
	}
	if canDrop && target != nil {
		for _, sc := range d.safeCells {
			if sc.cell == target {
				sc.SetHover(true)
				d.currentCell = sc
				break
			}
		}
	}
}

// EndDrag is called by EbitenUI when the drag ends (drop or cancel).
// Clears the highlight on all safe-zone cells regardless of outcome.
func (d *dndHandler) EndDrag(_ bool, _ widget.HasWidget, _ any) {
	for _, sc := range d.safeCells {
		sc.SetHighlight(false)
	}
	if d.onDragEnd != nil {
		d.onDragEnd()
	}
}
