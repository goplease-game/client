package screen

import (
	"errors"
	"fmt"
	"log"

	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/savefile"
	"github.com/goplease-game/client/screen/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

// savedAdventure is the adventure the player may go on with.
type savedAdventure struct {
	data []byte
	info crawler.SaveInfo
	// picture is the level the party is on and the heroes' cards; nil if the
	// adventure cannot be gone on with.
	picture *ebiten.Image
}

// loadSavedAdventure returns the adventure saved on this device; nil if there is none.
// One that cannot be read at all is told of once the player wants to go on with it.
func loadSavedAdventure() *savedAdventure {
	data, err := savefile.Load()
	if err != nil {
		log.Println(err)
	}
	if len(data) == 0 {
		return nil
	}
	info, err := crawler.PeekSave(data)
	if err != nil {
		log.Println(err)
	}

	picture, err := crawler.SavePicture(data)
	if err != nil {
		log.Println(err)
	}

	return &savedAdventure{data: data, info: info, picture: picture}
}

// where tells who is in the adventure and where they are.
func (a *savedAdventure) where() string {
	if a.info.Hero == "" {
		return "Go on with your last adventure"
	}

	return fmt.Sprintf("%s, %s", a.info.Hero, a.info.Place)
}

// LoadCrawlerScreen returns the screen of the adventure saved as data, as
// NewCrawlerScreen does that of a new one.
func LoadCrawlerScreen(ctx *game.Context, data []byte) (game.Screen, error) {
	s, err := crawler.LoadScreen(data, newSeed)
	if err != nil {
		return nil, err
	}

	return playCrawler(ctx, s), nil
}

// adventureButton makes the menu's Adventure button. It starts a new adventure; with one to go
// on with, or some over, it opens a menu of what there is.
func (s *MainScreen) adventureButton() *widget.Button {
	const (
		name, desc = "Adventure", "Find your way to the bottom of the dungeon"
		size       = 22
		itemSize   = 16
	)
	s.adventure = loadSavedAdventure()
	past := hasHistory()
	if s.adventure == nil && !past {
		return s.mainMenuButtonWithDesc(name, asset.IconSpider, size, desc, func(_ *widget.ButtonClickedEventArgs) {
			s.newAdventure()
		})
	}

	return s.newMenuGroup(name, asset.IconSpider, size, desc, func() {
		if s.adventure != nil {
			btn := s.menuButtonWithDesc(ui.NewPrimarySlidingMenuButton, "Continue", "", itemSize, s.adventure.where(),
				func(_ *widget.ButtonClickedEventArgs) {
					s.goOnAdventure()
				})
			s.menuBtns[len(s.menuBtns)-1].WithPictures(adventurePictures...)
			if s.adventure.picture != nil {
				s.descPic = newMenuPicture(btn, s.adventure.picture)
				s.descArea.AddChild(s.descPic)
			}
		}
		s.mainMenuButtonWithDesc("Start new", "", itemSize, "Choose a hero and set out", func(_ *widget.ButtonClickedEventArgs) {
			s.newAdventure()
		})
		s.menuBtns[len(s.menuBtns)-1].WithPictures("stairs.png")
		if past {
			s.mainMenuButtonWithDesc("History", asset.IconBook, itemSize, "How your adventures went", func(_ *widget.ButtonClickedEventArgs) {
				s.nextScreen = NewHistoryScreen(s)
			})
		}
	}).header.Button
}

// forgetAdventure removes the saved adventure.
func forgetAdventure() {
	err := savefile.Remove()
	if err != nil {
		log.Println(err)
	}
}

// goOnAdventure goes on with the adventure saved.
func (s *MainScreen) goOnAdventure() {
	next, err := LoadCrawlerScreen(s.ctx, s.adventure.data)
	if err == nil {
		s.music.FadeOut(practiceMusicFade)
		s.nextScreen = next

		return
	}
	log.Println(err)

	why := "This adventure is damaged and cannot be continued."
	if errors.Is(err, crawler.ErrOtherVersion) {
		why = "This adventure was started in another version of the game and cannot be continued."
	}
	s.askAdventure("Cannot continue", why)
}

// newAdventure goes to choose a hero for a new adventure. The player is asked first if
// they have one to go on with: it is kept until the new one begins.
func (s *MainScreen) newAdventure() {
	if s.adventure == nil {
		s.nextScreen = NewHeroPickScreen(s.ctx, s)
		return
	}
	s.askAdventure("Adventure in progress",
		"You already have an adventure to continue. It will be lost once you start a new one.")
}

// askAdventure tells text, and goes to choose a hero if the player answers yes.
func (s *MainScreen) askAdventure(title, text string) {
	m := &modal{}
	panel := ui.NewDialog(title, m.close)
	panel.AddContent(rosterText(text, 16, leaderboardTextColor, widget.TextOpts.MaxWidth(unitConfirmWidth))) //nolint:mnd
	panel.AddControl(
		ui.SecondaryButton("New adventure", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			m.close()
			s.nextScreen = NewHeroPickScreen(s.ctx, s)
		}),
		ui.SecondaryButton("Cancel", 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			m.close()
		}),
	)
	m.open(s.ui, s.screenW, s.screenH, panel.Build(), nil)
}

// menuPicture is a picture shown beside a menu button in place of its description.
type menuPicture struct {
	*widget.Graphic

	btn  *widget.Button
	full *ebiten.Image // the picture; what the Graphic shows is as faded as it is now
}

func newMenuPicture(btn *widget.Button, img *ebiten.Image) *menuPicture {
	b := img.Bounds()
	p := &menuPicture{
		Graphic: widget.NewGraphic(widget.GraphicOpts.Image(ebiten.NewImage(b.Dx(), b.Dy()))),
		btn:     btn, full: img,
	}
	p.GetWidget().SetVisibility(widget.Visibility_Hide)

	return p
}

// fade makes the picture as see-through as alpha, from 0 to 1.
func (p *menuPicture) fade(alpha float64) {
	p.Image.Clear()
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(float32(alpha))
	p.Image.DrawImage(p.full, op)
}
