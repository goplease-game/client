package crawler

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"log"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

// saveVersion is the version of what an adventure is saved as. Raise it on a change
// that an adventure saved before cannot be read with.
const saveVersion = 1

const (
	// The adventure is saved as things happen, and besides that as the party stops,
	// if it is saveSoon seconds since it was last, and in saveLate at the latest.
	saveSoon = 3.0
	saveLate = 10.0
)

var (
	// ErrOtherVersion is the error of an adventure saved by a version of the game that
	// saves them otherwise.
	ErrOtherVersion = errors.New("saved by another version of the game")
	errNoHeroes     = errors.New("the heroes are not those of the adventure")
)

// SaveInfo is what to tell of a saved adventure before it is loaded.
type SaveInfo struct {
	Version int
	Hero    string // the name of the first of the party
	Place   string // where the party is, as "level 3"
}

// saved is an adventure as it is written out.
type saved struct {
	SaveInfo

	Run       *dungeon.Run
	Heroes    []savedHero
	Party     []savedHero
	Others    []savedHero
	Strangers []savedHero
	Turns     []savedTurn
	Reasons   map[string]string
	Greeting  int
	// Journal is what the player has done, to play the adventure over; nil in an old save.
	Journal *dungeon.Journal
}

// savedHero is a Hero: the fields of its own it has are written out by it.
type savedHero struct {
	Hero

	Own  bool
	Back *dungeon.Companion
}

type savedTurn struct {
	Hero  savedHero
	Fate  fate
	Depth int
}

func saveHeroes(heroes []Hero) []savedHero {
	out := make([]savedHero, 0, len(heroes))
	for _, h := range heroes {
		out = append(out, savedHero{Hero: h, Own: h.own, Back: h.back})
	}

	return out
}

func (s *savedHero) hero() Hero {
	h := s.Hero
	h.own, h.back = s.Own, s.Back

	return h
}

func loadHeroes(heroes []savedHero) []Hero {
	out := make([]Hero, 0, len(heroes))
	for i := range heroes {
		out = append(out, heroes[i].hero())
	}

	return out
}

// PeekSave returns what to tell of the adventure saved as data.
func PeekSave(data []byte) (SaveInfo, error) {
	var info SaveInfo
	err := json.Unmarshal(data, &info) //nolint:musttag // by the names of the fields
	if err != nil {
		return SaveInfo{}, fmt.Errorf("saved adventure: %w", err)
	}

	return info, nil
}

// readSave reads the adventure saved as data.
func readSave(data []byte) (*saved, error) {
	info, err := PeekSave(data)
	if err != nil {
		return nil, err
	}
	if info.Version != saveVersion {
		return nil, fmt.Errorf("saved adventure: %w: %d, not %d", ErrOtherVersion, info.Version, saveVersion)
	}
	var sv saved
	err = json.Unmarshal(data, &sv) //nolint:musttag // by the names of the fields
	if err != nil {
		return nil, fmt.Errorf("saved adventure: %w", err)
	}
	if sv.Run == nil || sv.Run.Heroes() != len(sv.Heroes) || len(sv.Party) == 0 || sv.Run.Strangers > len(sv.Strangers) {
		return nil, fmt.Errorf("saved adventure: %w", errNoHeroes)
	}

	return &sv, nil
}

// SavePictureShadow is how far from the left and the top of a SavePicture its card is: its
// shadow is there.
var SavePictureShadow = image.Pt(ui.TipShadow, ui.TipShadow-ui.TipShadowDrop)

// SavePicture returns a picture of the adventure saved as data: a card with the name
// of the level the party is on, and the heroes under it, on its shadow.
func SavePicture(data []byte) (*ebiten.Image, error) {
	sv, err := readSave(data)
	if err != nil {
		return nil, err
	}
	face := ui.TextFaceBold(depthSize)
	card := cardBox()
	card.AddChild(widget.NewText(widget.TextOpts.Text(placeName(sv.Run.Level), &face, textColor)), tipLine())
	for _, c := range heroCards(sv.Run, loadHeroes(sv.Heroes)) {
		card.AddChild(row(cardPad, heroLook(c)...))
	}

	return drawnCard(ui.Shadowed(card)), nil
}

// LoadScreen returns the screen of the adventure saved as data, as OnSave was given it.
// seed is as NewScreen takes it. A battle the party was in begins anew, once OnBattle
// is set.
func LoadScreen(data []byte, seed func() int64) (*Screen, error) {
	sv, err := readSave(data)
	if err != nil {
		return nil, err
	}

	s := newScreen(loadHeroes(sv.Party), loadHeroes(sv.Others), seed)
	s.run, s.heroes, s.strangers = sv.Run, loadHeroes(sv.Heroes), loadHeroes(sv.Strangers)
	for i := range sv.Turns {
		t := &sv.Turns[i]
		s.turns = append(s.turns, turn{Hero: t.Hero.hero(), fate: t.Fate, depth: t.Depth})
	}
	s.run.Resume(sv.Journal)
	s.enterLevel()
	if sv.Reasons != nil {
		s.reasons = sv.Reasons
	}
	s.greeting = sv.Greeting
	s.rejoinBattle = s.run.Fighting()

	return s, nil
}

// saveData returns the adventure written out.
func (s *Screen) saveData() ([]byte, error) {
	place := fmt.Sprintf("level %d", s.run.Depth())
	if s.run.Level.Rest {
		place = s.run.Level.Name()
	}
	sv := saved{
		SaveInfo: SaveInfo{Version: saveVersion, Hero: s.heroes[0].Name, Place: place},
		Run:      s.run,
		Heroes:   saveHeroes(s.heroes), Party: saveHeroes(s.party), Others: saveHeroes(s.others),
		Strangers: saveHeroes(s.strangers), Reasons: s.reasons, Greeting: s.greeting,
		Journal: s.run.Journal(),
	}
	for _, t := range s.turns {
		sv.Turns = append(sv.Turns, savedTurn{Hero: savedHero{Hero: t.Hero, Own: t.own, Back: t.back}, Fate: t.fate, Depth: t.depth})
	}

	return json.Marshal(sv) //nolint:musttag // by the names of the fields
}

// save saves the adventure, unless it is over, and reports whether it is safe to
// leave. The player is told once if it cannot be saved.
func (s *Screen) save() bool {
	s.sinceSave = 0
	if s.OnSave == nil || s.over || len(s.heroes) == 0 {
		return true
	}
	data, err := s.saveData()
	if err == nil {
		err = s.OnSave(data)
	}
	if err != nil {
		log.Printf("save adventure: %v", err)
		if !s.saveFailed {
			s.addLoot(asset.Image("dungeon_gate_stairs.png", lootIcon), "Your adventure could not be saved", nil)
		}
	}
	s.saveFailed = err != nil

	return err == nil
}

// autosave saves the adventure dt seconds later, if it is time to.
func (s *Screen) autosave(dt float64) {
	walks := s.run.Walking()
	stopped := s.walked && !walks
	s.walked = walks
	s.sinceSave += dt
	if s.unsaved || s.sinceSave >= saveLate || stopped && s.sinceSave >= saveSoon {
		s.unsaved = false
		s.save()
	}
}

// finish ends the adventure: there is nothing to go on with, and its save goes.
func (s *Screen) finish() {
	if s.over {
		return
	}
	s.over = true
	if s.OnForget != nil {
		s.OnForget()
	}
	if r := s.record(); s.OnRecord != nil && r.Begun() {
		s.OnRecord(r)
	}
}

// saveAndLeave goes back to the screen the adventure was started from, to go on with
// it another time. If it cannot be saved the party stays.
func (s *Screen) saveAndLeave() {
	s.saveFailed = false
	if !s.save() {
		s.resume()
		return
	}
	s.leave()
}
