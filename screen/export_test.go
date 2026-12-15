package screen

import (
	"image/color"
	"strings"

	"github.com/goplease-game/client/ds"
)

// Internals the screen_test package tests.

// ArenaUnitStats lists the stats as "icon value" pairs joined by " · ".
func ArenaUnitStats(u *ds.Unit) string {
	stats := arenaUnitStats(u)
	parts := make([]string, 0, len(stats))
	for _, st := range stats {
		parts = append(parts, st.icon+" "+st.value)
	}
	return strings.Join(parts, " · ")
}

func ArenaUnitStatuses(u *ds.Unit) string { return arenaUnitStatuses(u) }

func OnlineSnapshot(data ds.NewGamePayload) ds.GameSnapshot { return onlineSnapshot(data) }

func WithAlpha(c color.Color, a float64) color.NRGBA { return withAlpha(c, a) }

// EncodeScreenPNG encodes w×h pixels as feedback sends a screenshot.
func EncodeScreenPNG(pix []byte, w, h int) ([]byte, error) {
	return (&screenPixels{pix: pix, w: w, h: h}).png()
}

// FeedbackDraft returns the feedback draft.
func FeedbackDraft() string { return loadFeedbackDraft() }

// SetFeedbackDraft sets the feedback draft, as typing does.
func SetFeedbackDraft(s string) { storeFeedbackDraft(s) }

// TakeFeedbackDraft takes the draft as sending does.
func TakeFeedbackDraft() string { return takeFeedbackDraft() }

// RestoreFeedbackDraft gives a draft back as a failed send does.
func RestoreFeedbackDraft(s string) { restoreFeedbackDraft(s) }

// FitWithin scales w×h down to fit maxW×maxH, as a screenshot is.
func FitWithin(w, h, maxW, maxH int) (int, int) { return fitWithin(w, h, maxW, maxH) }
