package arena

import (
	"image/color"
	"log"
	"time"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/ability"
	"github.com/hajimehoshi/ebiten/v2"
)

// Advice is what to do with a unit: first go to Move, then use Ability at Target.
// Either may be missing; with neither its turn is over.
type Advice struct {
	Move    *ds.HexCoord
	Ability ability.ID // "" for none
	Target  *ds.HexCoord
}

// autoBattle is a bot playing for the player.
type autoBattle struct {
	// advise returns what the bot would do with the player's unit whose turn it is;
	// nil in a battle it may not play.
	advise func(unitID string) (Advice, error)
	on     bool
	// onToggle is told each time the player switches it on or off.
	onToggle func(on bool)
	btn      *widget.Button

	// plan is what is left to do of what the bot has decided on for unitID; nil
	// before it has.
	plan   *Advice
	unitID string
	ticks  int // since anything has last happened
}

// autoBattleDelay is the pause before each thing the bot does for the player: as long as
// the bot on the other side takes.
const autoBattleDelay = 500 * time.Millisecond

// EnableAutoBattle puts AUTO BATTLE by the button that ends the turn: while it is on a bot
// plays for the player, as advise says. on is whether the battle begins so; onToggle is
// told each time the player switches it.
func (s *Screen) EnableAutoBattle(advise func(unitID string) (Advice, error), on bool, onToggle func(on bool)) {
	const size, gap, right = 80, 8, 12
	s.auto.advise, s.auto.on, s.auto.onToggle = advise, on, onToggle
	tf := ui.TextFace(16) //nolint:mnd
	s.auto.btn = widget.NewButton(
		widget.ButtonOpts.Image(autoBattleImage(on)),
		widget.ButtonOpts.Text("AUTO\nBATTLE", &tf, &widget.ButtonTextColor{Idle: color.White}),
		widget.ButtonOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(size, size),
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionEnd,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
				Padding:            &widget.Insets{Right: right + size + gap},
			}),
		),
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			s.toggleAutoBattle()
		}),
	)
	s.footerRef.AddChild(s.auto.btn)
}

// autoBattleImage is how the button looks: orange, in a light frame, while it is on.
func autoBattleImage(on bool) *widget.ButtonImage {
	bg, edge := ui.RGBFromHex("3f6d9b"), ui.RGBFromHex("24425f")
	if on {
		bg, edge = ui.RGBFromHex("c96a12"), ui.RGBFromHex("ffd27a")
	}
	const border, shade = 3, 20

	return &widget.ButtonImage{
		Idle:    image.NewBorderedNineSliceColor(bg, edge, border),
		Hover:   image.NewBorderedNineSliceColor(ui.LightenRGB(bg, shade), edge, border),
		Pressed: image.NewBorderedNineSliceColor(ui.DarkenRGB(bg, shade), edge, border),
	}
}

// toggleAutoBattle hands the player's units over to the bot, or back to the player, at
// once: in the middle of a turn too, with what the unit has left for it.
func (s *Screen) toggleAutoBattle() {
	s.auto.on = !s.auto.on
	s.auto.onToggle(s.auto.on)
	if u := s.unitByID(s.activeUnitID); u == nil || !u.Pet { // a pet goes on with what it does
		s.auto.plan, s.auto.ticks = nil, 0
	}
	img, look := s.auto.btn.Image(), autoBattleImage(s.auto.on)
	img.Idle, img.Hover, img.Pressed = look.Idle, look.Hover, look.Pressed

	u := s.unitByID(s.activeUnitID)
	if !s.ready || u == nil || u.IsOpponent {
		return
	}
	if s.auto.on {
		s.cancelAbilitySelection()
		s.deselectUnit()
		s.disableNextActionBtn()
	} else {
		s.enableNextActionBtn()
	}
	s.showAbilityPanel(u)
	s.updateActiveUnitStatusLabel()
}

// botPlays reports whether it is not for the player to command the unit whose turn it is: the bot
// plays for them, or it is a pet, which the bot always plays.
func (s *Screen) botPlays() bool {
	if s.auto.on {
		return true
	}
	u := s.unitByID(s.activeUnitID)

	return u != nil && u.Pet && !u.IsOpponent
}

// updateAutoBattle has the bot do its next thing for the player, once all before it has
// played out. It waits while the player is in the menu or looks at a unit.
func (s *Screen) updateAutoBattle() {
	if !s.botPlays() || s.auto.advise == nil {
		return
	}
	u := s.unitByID(s.activeUnitID)
	if !s.ready || s.matchOver || u == nil || u.IsOpponent || s.animating() || s.menuVisible || s.unitDetailsOpen() {
		s.auto.ticks = 0
		return
	}
	s.auto.ticks++
	if float64(s.auto.ticks) < autoBattleDelay.Seconds()*float64(ebiten.TPS()) {
		return
	}
	s.auto.ticks = 0

	// It takes no AP: the unit goes on with its turn after it.
	if canUseItem(u) && u.CurrentHP*2 <= u.BaseHP {
		s.drink(u)
		return
	}
	if s.auto.plan == nil || s.auto.unitID != u.ID {
		plan, err := s.auto.advise(u.ID)
		if err != nil {
			log.Println("auto battle:", err)
		}
		s.auto.plan, s.auto.unitID = &plan, u.ID
	}
	switch p := s.auto.plan; {
	case p.Move != nil:
		to := *p.Move
		p.Move = nil
		s.walkTo(u, to)
	case p.Ability != "":
		id := p.Ability
		p.Ability = ""
		s.sendUseAbility(id, p.Target)
	default:
		s.auto.plan = nil
		s.endTurn()
	}
}

// autoBattleRefused has the unit the bot plays for the player do no more this turn: the
// server has refused what it did.
func (s *Screen) autoBattleRefused() {
	if s.auto.plan != nil {
		s.auto.plan = &Advice{}
	}
}
