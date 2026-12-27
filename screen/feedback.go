package screen

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	feedbackTextWidth = 480
	feedbackLines     = 8
	feedbackTextSize  = 16
	feedbackHintSize  = 16
	feedbackNoteSize  = 14

	// feedbackOptionIndent lines up an option's description with its
	// label: the checkbox's width and the space after it.
	feedbackOptionIndent  = 28
	feedbackOptionSpacing = 8
	// feedbackCheckboxSize is the checkbox's width, as checkboxGraphic draws it.
	feedbackCheckboxSize = 20

	// feedbackSendTimeout bounds sending feedback in the background, its
	// tries and the waits between them included.
	feedbackSendTimeout = 5 * time.Minute

	// A screenshot is sent at most this large, as a 1080p screen.
	feedbackShotMaxW = 1920
	feedbackShotMaxH = 1080
)

// feedbackMatch is what a feedback window opened in a match can send
// about it.
type feedbackMatch struct {
	// gameLog is nil where there is no log to send: the player is not asked then.
	gameLog func() []contentclient.GameLogEntry
	// screenshot is the game under the window; nil if there is none yet.
	screenshot func() *ebiten.Image
}

var (
	// feedbackDraft is what the player typed and has not sent yet. It
	// outlives the window, so closing it by a stray click loses nothing. A
	// send failing in the background gives it back, so it is locked.
	feedbackDraft   string
	feedbackDraftMu sync.Mutex
)

func loadFeedbackDraft() string {
	feedbackDraftMu.Lock()
	defer feedbackDraftMu.Unlock()

	return feedbackDraft
}

func storeFeedbackDraft(s string) {
	feedbackDraftMu.Lock()
	defer feedbackDraftMu.Unlock()

	feedbackDraft = s
}

// takeFeedbackDraft returns the draft being sent and clears it.
func takeFeedbackDraft() string {
	feedbackDraftMu.Lock()
	defer feedbackDraftMu.Unlock()

	d := feedbackDraft
	feedbackDraft = ""

	return d
}

// restoreFeedbackDraft gives back the draft of a send that failed, unless
// the player has typed something new since.
func restoreFeedbackDraft(d string) {
	feedbackDraftMu.Lock()
	defer feedbackDraftMu.Unlock()

	if feedbackDraft == "" {
		feedbackDraft = d
	}
}

// feedbackForm is the feedback window's contents.
type feedbackForm struct {
	*widget.Container

	close  func()
	box    *ui.TextBox
	status *widget.Text

	// In a match: what it can send about it, and the player's choice.
	match    *feedbackMatch
	sendLog  *widget.Checkbox
	sendShot *widget.Checkbox

	// sent is set once the feedback is on its way, to thank the player
	// when the form closes.
	sent bool
}

// openFeedback opens the window where the player writes feedback and sends
// it to the content server, signed in or not. source tells where it is sent
// from; matchID is the arena for a match, empty otherwise. match, set in a
// match, lets the player send its game log and a screenshot too.
func openFeedback(ctx *game.Context, source contentclient.FeedbackSource, matchID string, match *feedbackMatch,
	gameUI *ebitenui.UI, screenW, screenH int, onClose func(),
) *modal {
	m := &modal{}
	f := &feedbackForm{match: match, close: m.close}

	panel := ui.NewDialog("Feedback", m.close)
	panel.AddContent(rosterText("Found a bug, have an idea or anything else to say? Tell us here.",
		feedbackHintSize, leaderboardTextColor, widget.TextOpts.MaxWidth(feedbackTextWidth)))

	f.box = ui.NewTextBox(feedbackTextWidth, feedbackLines, feedbackTextSize, contentclient.FeedbackMaxLen,
		"Type your feedback...")
	f.box.SetText(loadFeedbackDraft())
	f.box.OnChange = storeFeedbackDraft
	panel.AddContent(f.box)

	if match != nil {
		if match.gameLog != nil {
			f.sendLog = feedbackOption(panel, "Send the game log",
				"Helps us find the cause of the issue. No personal data is sent.", true)
		}
		f.sendShot = feedbackOption(panel, "Send a game screenshot",
			"Helps us see visual issues as you see them.", false)
	}

	// A space keeps the line's height, so a message later fits the window.
	f.status = rosterText(" ", feedbackNoteSize, leaderboardMutedColor,
		widget.TextOpts.MaxWidth(feedbackTextWidth))
	panel.AddContent(f.status)

	send := ui.PrimaryButton("Send", feedbackNoteSize, func(_ *widget.ButtonClickedEventArgs) {
		f.submit(ctx, contentclient.Feedback{
			Source:        source,
			MatchID:       matchID,
			ClientVersion: game.Commit,
		})
	})
	closeBtn := ui.SecondaryButton("Close", feedbackNoteSize, func(_ *widget.ButtonClickedEventArgs) {
		m.close()
	})
	// A clicked button keeps the focus, and Space or Enter would press it
	// again while the player goes on typing.
	send.DisableDefaultKeys = true
	closeBtn.DisableDefaultKeys = true
	panel.AddControl(send, closeBtn)

	f.Container = panel.Build()
	contents := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	contents.AddChild(f)
	m.open(gameUI, screenW, screenH, contents, func() {
		f.box.Release()
		if f.sent {
			// The same modal shows the thanks, so its close still closes
			// what is open.
			openFeedbackSent(m, gameUI, screenW, screenH, onClose)
			return
		}
		if onClose != nil {
			onClose()
		}
	})

	return m
}

// submit sends the typed text with the rest of fb in the background and
// thanks the player right away: they do not wait for the content server.
func (f *feedbackForm) submit(ctx *game.Context, fb contentclient.Feedback) {
	if f.sent {
		return
	}

	fb.Text = strings.TrimSpace(f.box.Text())
	if fb.Text == "" {
		f.setStatus("Write something first.", rosterErrorColor)
		return
	}

	// Read here, on the game loop: the screen can only be read on it.
	var shot *screenPixels
	if f.match != nil {
		if f.sendLog != nil && f.sendLog.State() == widget.WidgetChecked {
			fb.GameLog = f.match.gameLog()
		}
		if f.sendShot.State() == widget.WidgetChecked {
			shot = readScreenPixels(f.match.screenshot())
		}
	}

	draft := takeFeedbackDraft()
	go sendFeedback(ctx.Content, ctx.User.Token(), fb, shot, draft)

	f.box.SetText("")
	f.sent = true
	// This runs while the window updates, and ebitenui breaks if a window
	// goes away in its own update: close it once the frame is done.
	closing := &event.Event{}
	closing.AddHandler(func(any) { f.close() })
	closing.Fire(nil)
}

// sendFeedback encodes the screenshot, if any, and sends fb. The player was
// already thanked, so a failure is logged and gives draft back to the
// window, unless something new was typed there since, not to lose it.
func sendFeedback(content *contentclient.Client, token string, fb contentclient.Feedback,
	shot *screenPixels, draft string,
) {
	c, cancel := context.WithTimeout(context.Background(), feedbackSendTimeout)
	defer cancel()

	var err error
	// A PNG of the screen takes a while to encode: done here too.
	if shot != nil {
		fb.Screenshot, err = shot.png()
	}
	if err == nil {
		err = content.SendFeedback(c, token, fb)
	}
	if err != nil {
		log.Printf("send feedback: %v", err)
		restoreFeedbackDraft(draft)
	}
}

// feedbackOption adds a checkbox labelled label, checked or not, with
// desc under it, to panel.
func feedbackOption(panel *ui.Panel, label, desc string, checked bool) *widget.Checkbox {
	face := ui.TextFace(feedbackHintSize)
	cb := widget.NewCheckbox(
		widget.CheckboxOpts.Image(buildCheckboxImages()),
		widget.CheckboxOpts.Text(label, &face, &widget.LabelColor{
			Idle:     leaderboardTextColor,
			Disabled: leaderboardMutedColor,
		}),
		widget.CheckboxOpts.Spacing(feedbackOptionIndent-feedbackCheckboxSize),
		// Space typed into the text box must not tick it.
		widget.CheckboxOpts.DisableDefaultKeys(),
	)
	setCheckboxState(cb, checked)

	note := rosterText(desc, feedbackNoteSize, leaderboardMutedColor,
		widget.TextOpts.MaxWidth(feedbackTextWidth-feedbackOptionIndent))

	option := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		widget.RowLayoutOpts.Spacing(2), //nolint:mnd
	)))
	option.AddChild(cb)
	indented := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout(
		widget.AnchorLayoutOpts.Padding(&widget.Insets{Left: feedbackOptionIndent, Bottom: feedbackOptionSpacing}),
	)))
	indented.AddChild(note)
	option.AddChild(indented)
	panel.AddContent(option)

	return cb
}

// screenPixels are an image's pixels, read on the game loop to encode
// elsewhere.
type screenPixels struct {
	pix  []byte
	w, h int
}

// readScreenPixels reads img's pixels, scaled down to fit
// feedbackShotMaxW×feedbackShotMaxH; nil for no image.
func readScreenPixels(img *ebiten.Image) *screenPixels {
	if img == nil {
		return nil
	}

	b := img.Bounds()
	w, h := fitWithin(b.Dx(), b.Dy(), feedbackShotMaxW, feedbackShotMaxH)
	if w != b.Dx() || h != b.Dy() {
		small := ebiten.NewImage(w, h)
		defer small.Deallocate()

		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(float64(w)/float64(b.Dx()), float64(h)/float64(b.Dy()))
		small.DrawImage(img, op)
		img = small
	}

	p := &screenPixels{pix: make([]byte, 4*w*h), w: w, h: h} //nolint:mnd
	img.ReadPixels(p.pix)

	return p
}

// fitWithin returns w×h scaled down, keeping its proportions, to fit
// maxW×maxH; as it is if it fits already.
func fitWithin(w, h, maxW, maxH int) (int, int) {
	if w <= maxW && h <= maxH {
		return w, h
	}

	scale := min(float64(maxW)/float64(w), float64(maxH)/float64(h))

	return max(1, int(float64(w)*scale)), max(1, int(float64(h)*scale))
}

// png encodes the pixels as an opaque PNG, as the screen looked.
func (p *screenPixels) png() ([]byte, error) {
	for i := 3; i < len(p.pix); i += 4 {
		p.pix[i] = 0xff
	}

	img := &image.RGBA{Pix: p.pix, Stride: 4 * p.w, Rect: image.Rect(0, 0, p.w, p.h)} //nolint:mnd
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	err := enc.Encode(&buf, img)
	if err != nil {
		return nil, fmt.Errorf("encode screenshot: %w", err)
	}

	return buf.Bytes(), nil
}

func (f *feedbackForm) setStatus(text string, clr color.Color) {
	f.status.Label = text
	f.status.SetColor(clr)
	f.RequestRelayout()
}

// openFeedbackSent shows in m that the feedback went. onClose runs once it
// is closed.
func openFeedbackSent(m *modal, gameUI *ebitenui.UI, screenW, screenH int, onClose func()) {
	panel := ui.NewDialog("Feedback", m.close)
	panel.AddContent(rosterText("Thank you! Your feedback has been sent.",
		feedbackHintSize, leaderboardTextColor, widget.TextOpts.MaxWidth(feedbackTextWidth)))
	panel.AddControl(ui.PrimaryButton("OK", feedbackNoteSize, func(_ *widget.ButtonClickedEventArgs) {
		m.close()
	}))

	m.open(gameUI, screenW, screenH, panel.Build(), onClose)
}
