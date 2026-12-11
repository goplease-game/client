package ui

// WrapText exposes wrapText to the tests.
var WrapText = wrapText

// Top returns the first line shown.
func (b *TextBox) Top() int { return b.top }

// ScrollWheel scrolls as a wheel offset of wy does, as Update would for
// the cursor over the box, and syncs the slider.
func (b *TextBox) ScrollWheel(wy float64) {
	b.followSlider()
	b.wheeled = wy != 0
	if b.wheeled {
		b.scrollWheel(wy)
	}
	b.syncSlider()
}

// MoveSlider puts the slider at top, as the player dragging it would.
func (b *TextBox) MoveSlider(top int) { b.slider.Current = top }

// Follow runs the start of an update with no wheel: the box catches up
// with the slider.
func (b *TextBox) Follow() {
	b.wheeled = false
	b.followSlider()
	b.syncSlider()
}
