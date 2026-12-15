package arena

import (
	"fmt"
	"image/color"
	"log"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/tutorial"
	"github.com/hajimehoshi/ebiten/v2"
)

func (s *Screen) setupTutorial() {
	if !showTutorial(config.Get(), s.snapshot.Tutorial) {
		return
	}
	briefing := s.snapshot.Tutorial.Briefing

	s.tutorialOverlay = NewTutorialOverlay(s.snapshot.Tutorial,
		func() {
			s.clearTutorialHighlights()
			if !briefing { // a briefing is skipped for this game only
				config.Get().SkipTutorial = true
				err := config.Save()
				if err != nil {
					log.Printf("tutorial: failed to save skip state: %v", err)
				}
			}
			s.tutorialOverlay = nil
			s.refreshStatusBar()
		},
		func() {
			s.clearTutorialHighlights()
			if !briefing { // a briefing is done once the game is won
				markTutorialCompleted(s.snapshot.Tutorial.Name)
			}
			s.tutorialOverlay = nil
			s.refreshStatusBar()
		},
		s.applyTutorialStep,
		func(visible bool) {
			if !visible {
				s.clearTutorialHighlights()
			}
			s.refreshStatusBar()
		},
	)
	s.refreshStatusBar()
}

func (s *Screen) applyTutorialStep(step tutorial.Step) {
	s.clearTutorialHighlights()

	switch step.Highlight {
	case tutorial.HighlightUnitPanel:
		if s.unitPanelRef != nil {
			s.unitPanelRef.SetBackgroundImage(tutorialHighlightImage(unitPanelBgColor))
		}
	case tutorial.HighlightQueue:
		if s.queuePanelRef != nil {
			s.queuePanelRef.SetBackgroundImage(tutorialHighlightImage(unitPanelBgColor))
		}
	case tutorial.HighlightAbilityPanel:
		// The ability cards only, not the Move button beside them.
		if s.abilityCardsRef != nil {
			s.abilityCardsRef.SetBackgroundImage(tutorialHighlightImage(abilitiesPanelBgColor))
		}
	case tutorial.HighlightMoveButton:
		if s.moveButtonRef != nil {
			// The gold frame takes the place of the button's own border.
			s.moveButtonRef.SetBackgroundImage(tutorialHighlightImage(s.moveButtonBgColor))
		}
	case tutorial.HighlightEndTurn:
		if img := s.nextActionButtonImage(); img != nil {
			img.Idle = tutorialHighlightImage(color.NRGBA{0x22, 0x8B, 0x22, 0xff})
			img.Hover = tutorialHighlightImage(color.NRGBA{0x32, 0xAB, 0x32, 0xff})
		}
	}
}

func (s *Screen) refreshTutorialStep() {
	if s.tutorialOverlay != nil && s.tutorialOverlay.IsVisible() {
		step, ok := s.tutorialOverlay.CurrentStep()
		if !ok {
			return
		}
		s.applyTutorialStep(step)
	}
}

func (s *Screen) clearTutorialHighlights() {
	if s.unitPanelRef != nil {
		s.unitPanelRef.SetBackgroundImage(image.NewNineSliceColor(unitPanelBgColor))
	}
	if s.queuePanelRef != nil {
		s.queuePanelRef.SetBackgroundImage(image.NewNineSliceColor(unitPanelBgColor))
	}
	if s.abilityCardsRef != nil {
		s.abilityCardsRef.SetBackgroundImage(image.NewNineSliceColor(abilitiesPanelBgColor))
	}
	if s.moveButtonRef != nil {
		s.moveButtonRef.SetBackgroundImage(moveButtonImage(s.moveButtonBgColor))
	}
	if img := s.nextActionButtonImage(); img != nil && !s.endTurnBtnPulseActive {
		img.Idle = endTurnBtnIdle()
		img.Hover = endTurnBtnHover()
	}
}

func (s *Screen) nextActionButtonImage() *widget.ButtonImage {
	if s.nextActionBtn == nil {
		return nil
	}
	return s.nextActionBtn.Image()
}

// showTutorial tells whether ch opens at the start of a game: a lesson until
// it is done or tutorials are skipped, a scenario's briefing until a win.
func showTutorial(conf *config.Config, ch tutorial.Chapter) bool {
	if len(ch.AllSteps()) == 0 || tutorialCompleted(conf, ch.Name) {
		return false
	}
	return ch.Briefing || !conf.SkipTutorial
}

func tutorialCompleted(conf *config.Config, name string) bool {
	return slices.Contains(conf.TutorialsCompleted, name)
}

func markTutorialCompleted(name string) {
	conf := config.Get()
	if tutorialCompleted(conf, name) {
		return
	}

	conf.TutorialsCompleted = append(conf.TutorialsCompleted, name)
	err := config.Save()
	if err != nil {
		log.Printf("tutorial: failed to save completion state: %v", err)
	}
}

// expandTutorialKeys replaces key placeholders in a tutorial message with the
// player's current bindings, e.g. "{key:move}" becomes "[M]", so the text
// stays right after a key is rebound. An unbound key shows as "[None]".
func expandTutorialKeys(msg string, kb *config.Keybindings) string {
	if kb == nil {
		kb = &config.Keybindings{}
	}
	if !strings.Contains(msg, "{key:") {
		return msg
	}
	return strings.NewReplacer(
		"{key:move}", tutorialKeyLabel(kb.Move),
		"{key:end_turn}", tutorialKeyLabel(kb.EndTurn),
	).Replace(msg)
}

func tutorialKeyLabel(k *ebiten.Key) string {
	if k == nil || *k < 0 {
		return "[None]"
	}
	return "[" + game.ConvertKeyName(*k) + "]"
}

// tutorialHighlightBorder is the width of the tutorial's gold frame.
const tutorialHighlightBorder = 3

func tutorialHighlightImage(fill color.Color) *image.NineSlice {
	return image.NewBorderedNineSliceColor(
		fill,
		tutorialHighlightColor,
		tutorialHighlightBorder,
	)
}

// parseTutorialMessage splits a message string into text and image segments.
// Image tags have the form [@pic:filename.png;WxH].
func parseTutorialMessage(msg string) []tutorialMessageSegment {
	var segments []tutorialMessageSegment
	rest := msg
	for {
		start := strings.Index(rest, "[@pic:")
		if start == -1 {
			if rest != "" {
				segments = append(segments, tutorialMessageSegment{text: rest})
			}
			break
		}
		if start > 0 {
			segments = append(segments, tutorialMessageSegment{text: rest[:start]})
		}
		end := strings.Index(rest[start:], "]")
		if end == -1 {
			segments = append(segments, tutorialMessageSegment{text: rest})
			break
		}
		tag := rest[start+6 : start+end] // content after [@pic:

		var filename string
		var w, h int
		before, remainder, found := strings.Cut(tag, ";")
		if found {
			filename = before
			_, err := fmt.Sscanf(remainder, "%dx%d", &w, &h)
			if err != nil {
				fmt.Printf("tutorial: failed to parse tag %s: %s\n", tag, err.Error())
			}
		} else {
			filename = tag
		}

		segments = append(segments, tutorialMessageSegment{image: filename, imgW: w, imgH: h})
		rest = rest[start+end+1:]
	}
	return segments
}

type tutorialMessageSegment struct {
	text  string
	image string
	imgW  int
	imgH  int
}
