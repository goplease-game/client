package ui

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// The picture a button without a text shows is its idle one, even when it
// is off, so that is the one to be grey.
func TestRoundIconButtonOffIsGrey(t *testing.T) {
	icon := ebiten.NewImage(8, 8)

	on := RoundIconButton(icon, 20, false, nil, nil)
	on.Validate()
	if on.GetWidget().Disabled || on.GraphicImage().Idle != icon {
		t.Error("a button that is on does not show its picture as it is")
	}

	off := RoundIconButton(icon, 20, true, nil, nil)
	off.Validate()
	if !off.GetWidget().Disabled || off.GraphicImage().Idle == icon {
		t.Error("a button that is off shows its picture in color")
	}
}
