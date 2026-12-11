package screen_test

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/goplease-game/client/screen"
)

// A screenshot is sent as an opaque PNG of the pixels read.
func TestEncodeScreenPNG(t *testing.T) {
	pix := []byte{
		255, 0, 0, 255, 0, 0, 0, 0, // red, and a pixel nothing was drawn on
	}
	data, err := screen.EncodeScreenPNG(pix, 2, 1)
	if err != nil {
		t.Fatal(err)
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if r, g, b, a := img.At(0, 0).RGBA(); r != 0xffff || g != 0 || b != 0 || a != 0xffff {
		t.Errorf("first pixel = %v,%v,%v,%v, want opaque red", r, g, b, a)
	}
	if _, _, _, a := img.At(1, 0).RGBA(); a != 0xffff {
		t.Errorf("empty pixel alpha = %v, want opaque", a)
	}
}

// A send that fails in the background gives the draft back, unless the
// player has typed something new since.
func TestRestoreFeedbackDraft(t *testing.T) {
	t.Cleanup(func() { screen.SetFeedbackDraft("") })

	screen.SetFeedbackDraft("units overlap")
	sent := screen.TakeFeedbackDraft()
	if sent != "units overlap" || screen.FeedbackDraft() != "" {
		t.Fatalf("took %q, left %q", sent, screen.FeedbackDraft())
	}

	screen.RestoreFeedbackDraft(sent)
	if got := screen.FeedbackDraft(); got != "units overlap" {
		t.Fatalf("restored %q, want the sent text", got)
	}

	screen.SetFeedbackDraft("something new")
	screen.RestoreFeedbackDraft(sent)
	if got := screen.FeedbackDraft(); got != "something new" {
		t.Fatalf("draft %q, want what was typed since", got)
	}
}

// A screenshot of a screen larger than 1080p is scaled down to fit it,
// keeping its proportions.
func TestFitWithin(t *testing.T) {
	cases := []struct{ w, h, wantW, wantH int }{
		{1280, 720, 1280, 720},   // fits
		{1920, 1080, 1920, 1080}, // fits exactly
		{3840, 2160, 1920, 1080}, // 4K
		{3440, 1440, 1920, 803},  // ultrawide: the width limits it
		{1440, 2560, 607, 1080},  // tall: the height limits it
	}
	for _, c := range cases {
		w, h := screen.FitWithin(c.w, c.h, 1920, 1080)
		if w != c.wantW || h != c.wantH {
			t.Errorf("%dx%d fits as %dx%d, want %dx%d", c.w, c.h, w, h, c.wantW, c.wantH)
		}
	}
}
