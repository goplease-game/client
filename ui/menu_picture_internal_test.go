package ui

import "testing"

// Each time the cursor comes over the button there is another picture on it, and the
// same one for as long as it stays.
func TestButtonShowsAnotherPictureEachHover(t *testing.T) {
	b := NewPrimarySlidingMenuButton("Continue", 18, nil, nil, nil).WithPictures("move.png", "chest.png", "coins.png")
	seen := map[string]bool{}
	for range 100 {
		was := b.pic
		b.label.hovered = true
		b.Update()
		now := b.pic
		if now == was || now == "" {
			t.Fatalf("%q comes after %q", now, was)
		}
		b.Update()
		b.label.hovered = false
		b.Update()
		if b.pic != now {
			t.Fatal("the picture changes with no cursor coming")
		}
		seen[now] = true
	}
	if len(seen) != 3 {
		t.Errorf("only %v are shown", seen)
	}
}
