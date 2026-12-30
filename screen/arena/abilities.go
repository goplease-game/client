// Package arena ...
package arena

import (
	"fmt"
	stdImg "image"
	"image/color"
	"strconv"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/ability/status"
	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/colornames"
)

type abilitySlot struct {
	ability     ability.Ability
	card        *widget.Container
	bgColor     color.Color
	iconGraphic *widget.Graphic
}

// showAbilityPanel builds and attaches the action row (Move button + ability
// cards) to the footer for the given unit. Any previously shown panel is
// removed first.
func (s *Screen) showAbilityPanel(unit *ds.Unit) {
	s.hideAbilityPanel()

	s.abilityPanelRef = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(8),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
	)

	s.moveButtonRef = s.buildMoveButton(unit)
	s.abilityPanelRef.AddChild(s.moveButtonRef)

	// The ability cards' own panel, apart from the Move button; the tutorial
	// highlights it on its abilities step. Its padding is wider than the
	// highlight frame, so the cards don't cover the frame.
	abilitiesContainer := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(abilitiesPanelBgColor)),
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(len(unit.Abilities)),
			widget.GridLayoutOpts.Padding(widget.NewInsetsSimple(5)),
			widget.GridLayoutOpts.Spacing(4, 4),
		)),
	)

	s.abilitySlots = s.abilitySlots[:0] // reset before rebuild

	for i, abilityID := range unit.Abilities {
		ab := ability.ByID(abilityID)
		card, bgColor, iconGraphic := s.buildAbilityCard(ab, i)
		abilitiesContainer.AddChild(card)

		s.abilitySlots = append(s.abilitySlots, abilitySlot{
			ability:     ab,
			card:        card,
			bgColor:     bgColor,
			iconGraphic: iconGraphic,
		})
	}

	s.abilityPanelRef.AddChild(abilitiesContainer)
	s.abilityCardsRef = abilitiesContainer

	if btn := s.buildItemButton(unit); btn != nil {
		s.abilityPanelRef.AddChild(btn)
	}

	s.footerRef.AddChild(s.abilityPanelRef)
	s.abilityPanelIn = true
}

// hideAbilityPanel removes the ability panel from the footer and resets panel state.
// Safe to call when no panel is currently shown.
func (s *Screen) hideAbilityPanel() {
	if !s.abilityPanelIn || s.abilityPanelRef == nil {
		return
	}
	s.footerRef.RemoveChild(s.abilityPanelRef)
	s.abilityPanelRef = nil
	s.abilityCardsRef = nil
	s.moveButtonRef = nil
	s.abilityPanelIn = false
}

// buildAbilityCard builds a single ability card widget with hover highlight,
// tooltip, ability icon, and an optional cooldown badge.
func (s *Screen) buildAbilityCard(ab ability.Ability, slot int) (*widget.Container, color.Color, *widget.Graphic) {
	bgColor := AbilityCardBgColor(ab)
	u := s.unitByID(s.activeUnitID)
	onCooldown := u != nil && !u.AbilityReady(ab.ID)
	disabled := !onCooldown && u != nil && !ab.IsPassive && (!s.unitCanAct(u) || disruptedFor(u, ab))
	blocked := onCooldown || disabled

	iconGraphic := buildAbilityIcon(ab)
	card := s.buildAbilityCardContainer(ab, bgColor, blocked, iconGraphic)
	card.AddChild(iconGraphic)
	if key := abilityKeyForSlot(slot); key != nil && !ab.IsPassive {
		card.AddChild(buildKeyHint(key))
	}
	if u != nil {
		if dmg := abilityDamage(ab, u.CurrentAtk+steadyAimBonus(u, ab)); dmg != "" {
			card.AddChild(buildCardBadge(dmg, widget.AnchorLayoutPositionStart, widget.AnchorLayoutPositionStart))
		}
	}

	switch {
	case onCooldown:
		card.AddChild(s.buildCooldownOverlay(u.Cooldowns[ab.ID]))
	case disabled:
		card.AddChild(s.buildDisabledOverlay())
	}

	return card, bgColor, iconGraphic
}

// buildMoveButton builds the Move toggle card shown to the left of the
// ability cards. It mirrors clicking the unit on the board: selects the unit
// for movement, or deselects it if already selected. Disabled (greyed out)
// if the unit has no movement points left.
func (s *Screen) buildMoveButton(u *ds.Unit) *widget.Container {
	disabled := !u.CanMove()
	selected := s.selectedUnitID == u.ID

	bgColor := moveButtonBgColor
	if selected {
		bgColor = moveButtonActiveBgColor
	}
	s.moveButtonBgColor = bgColor

	iconGraphic := widget.NewGraphic(
		widget.GraphicOpts.Image(asset.Image("move.png", moveButtonSize)),
	)

	iconWrapper := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(6)),
		)),
	)
	iconGraphic.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionCenter,
		VerticalPosition:   widget.AnchorLayoutPositionCenter,
	}
	iconWrapper.AddChild(iconGraphic)

	var card *widget.Container
	card = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(moveButtonImage(bgColor)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(moveButtonSize, moveButtonSize),
			widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
				if disabled {
					return
				}
				sfx.Play(unitHoverSound)
				card.SetBackgroundImage(image.NewBorderedNineSliceColor(ui.DarkenRGB(bgColor, 20), ui.DarkenRGB(bgColor, 40), 3))
			}),
			widget.WidgetOpts.CursorExitHandler(func(_ *widget.WidgetCursorExitEventArgs) {
				if disabled {
					return
				}
				card.SetBackgroundImage(moveButtonImage(bgColor))
			}),
			widget.WidgetOpts.MouseButtonReleasedHandler(func(args *widget.WidgetMouseButtonReleasedEventArgs) {
				if args.Button == ebiten.MouseButtonLeft && args.Inside {
					if disabled {
						return
					}
					s.onMoveButtonClicked(u)
				}
			}),
		),
	)
	card.AddChild(iconWrapper)

	// MP remaining, top-left corner.
	mpFace := ui.TextFaceBold(14)
	card.AddChild(widget.NewText(
		widget.TextOpts.Text(strconv.Itoa(u.CurrentMP), &mpFace, colornames.White),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionStart,
				VerticalPosition:   widget.AnchorLayoutPositionStart,
				Padding:            &widget.Insets{Left: 4, Top: 2},
			}),
		),
	))

	// Keybind hint, bottom-right corner.
	if moveKey := config.Get().Keybindings.Move; moveKey != nil {
		hintFace := ui.TextFaceBold(14)
		card.AddChild(widget.NewText(
			widget.TextOpts.Text(game.KeyName(moveKey), &hintFace, colornames.White),
			widget.TextOpts.WidgetOpts(
				widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
					HorizontalPosition: widget.AnchorLayoutPositionEnd,
					VerticalPosition:   widget.AnchorLayoutPositionEnd,
					Padding:            &widget.Insets{Right: 4, Bottom: 2},
				}),
			),
		))
	}

	if disabled {
		card.AddChild(s.buildDisabledOverlay(75))
	}

	return card
}

// moveButtonImage is the Move button's normal background: its colour with a
// darker border.
func moveButtonImage(bgColor color.Color) *image.NineSlice {
	return image.NewBorderedNineSliceColor(bgColor, ui.DarkenRGB(bgColor, 20), 3)
}

// onMoveButtonClicked toggles unit selection for movement, same as clicking
// the unit on the board would, then refreshes the panel to reflect the new
// selection state (highlight on/off).
func (s *Screen) onMoveButtonClicked(u *ds.Unit) {
	if s.botPlays() || !u.CanMove() {
		sfx.Play(selectError)
		return
	}

	// Moving drops the ability the player was aiming.
	s.cancelAbilitySelection()
	s.selectUnit(u)
	s.showAbilityPanel(u)
}

// unitCanAct reports whether the unit has AP available to use an ability.
// A unit can act if it has base AP, or if the team has Phantom AP remaining
// and the unit hasn't already spent its phantom AP allowance this turn.
func (s *Screen) unitCanAct(u *ds.Unit) bool {
	if u.CurrentAP > 0 {
		return true
	}
	if s.player.PhantomAP < 1 {
		return false
	}

	return u.PhantomAPUsedThisTurn < s.maxPhantomAPPerUnitPerTurn
}

func (s *Screen) buildAbilityCardContainer(ab ability.Ability, bgColor color.Color, blocked bool, iconGraphic *widget.Graphic) *widget.Container {
	var card *widget.Container
	card = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(bgColor)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(abilityCardSize, abilityCardSize),
			widget.WidgetOpts.ToolTip(
				aboveCard(s.buildAbilityToolTip(ab)),
			),
			widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
				if blocked || s.selectedAbility != nil || s.selectedUnitID != "" {
					return
				}
				s.clearAbilityHighlight()
				sfx.Play(unitHoverSound)
				card.SetBackgroundImage(image.NewNineSliceColor(ui.DarkenRGB(bgColor, 30)))
				s.highlightAbilityRange(ab)
			}),
			widget.WidgetOpts.CursorExitHandler(func(_ *widget.WidgetCursorExitEventArgs) {
				if blocked || s.selectedAbility != nil || s.selectedUnitID != "" {
					return
				}
				if s.selectedAbility == nil || s.selectedAbility.ID != ab.ID {
					card.SetBackgroundImage(image.NewNineSliceColor(bgColor))
					s.clearAbilityHighlight()
				}
			}),
			widget.WidgetOpts.MouseButtonReleasedHandler(func(args *widget.WidgetMouseButtonReleasedEventArgs) {
				if args.Button == ebiten.MouseButtonLeft && args.Inside {
					s.activateAbilitySlot(ab, card, bgColor, iconGraphic)
				}
			}),
		),
	)

	return card
}

func buildAbilityIcon(ab ability.Ability) *widget.Graphic {
	return widget.NewGraphic(
		widget.GraphicOpts.Image(abilityImage(string(ab.ID))),
		widget.GraphicOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
	)
}

func (s *Screen) buildCooldownOverlay(remaining int) *widget.Container {
	overlay := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(
			color.NRGBA{0x00, 0x00, 0x00, 0x99},
		)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				StretchHorizontal: true,
				StretchVertical:   true,
			}),
		),
	)
	overlay.AddChild(widget.NewText(
		widget.TextOpts.Text(strconv.Itoa(remaining), &abilityCooldownCounterTF, abilityCooldownCounterColor),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
	))

	return overlay
}

// buildDisabledOverlay returns a black overlay container that stretches to
// fill its parent, used to visually grey out a disabled card or button.
// opacityOpt is an optional transparency percent (0 = fully opaque,
// 100 = fully transparent); defaults to 25 if not provided.
func (s *Screen) buildDisabledOverlay(opacityOpt ...int) *widget.Container {
	opacity := 25
	if len(opacityOpt) > 0 {
		opacity = opacityOpt[0]
	}

	alpha := 255 * (100 - opacity) / 100

	return widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(
			color.NRGBA{0x00, 0x00, 0x00, uint8(alpha)},
		)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				StretchHorizontal: true,
				StretchVertical:   true,
			}),
		),
	)
}

// steadyAimBonus returns what Steady Aim adds to the damage of ab, used by u now: it does
// to the basic attack of one who has not moved this turn.
func steadyAimBonus(u *ds.Unit, ab ability.Ability) int {
	if u.MovedThisTurn || !ab.IsBasicAttack() {
		return 0
	}
	for _, id := range u.Abilities {
		if id.Is(ability.SteadyAim) {
			return ability.ByID(id).Effect.BonusDamage
		}
	}

	return 0
}

// attackStatuses are the statuses that add to the ATK of a unit, in the order they are told of.
var attackStatuses = []status.Type{status.Rallied, status.Frenzied, status.Sharpened, status.Impatience}

// statusBonus is how much ATK a unit has by a status.
type statusBonus struct {
	by  status.Type
	atk int
}

// statusBonuses returns how much of the damage of ab, used by u now, is by each of the
// statuses they are in.
func statusBonuses(u *ds.Unit, ab ability.Ability) (bonuses []statusBonus) {
	if !strings.Contains(ab.DamageHint, ability.HintCurrentATK) {
		return nil
	}
	for _, st := range attackStatuses {
		sv := u.Statuses[st]
		atk := sv.Value
		if st == status.Impatience { // more each turn
			atk = sv.Gained
		}
		if atk > 0 {
			bonuses = append(bonuses, statusBonus{by: st, atk: atk})
		}
	}

	return bonuses
}

// abilityDamage returns the damage ab deals when used by a unit with the
// given ATK, such as "3", or "3/6" when it depends on the situation. It is
// empty for an ability that deals none.
func abilityDamage(ab ability.Ability, atk int) string {
	if ab.DamageHint == "" {
		return ""
	}

	amounts := strings.Split(ab.DamageHint, "/")
	for i, amount := range amounts {
		sum := 0
		for term := range strings.SplitSeq(amount, "+") {
			if term == ability.HintCurrentATK {
				sum += atk
				continue
			}
			n, err := strconv.Atoi(term)
			if err != nil { // a hint of a form not known here is shown as it is
				return strings.ReplaceAll(ab.DamageHint, ability.HintCurrentATK, strconv.Itoa(atk))
			}
			sum += n
		}
		amounts[i] = strconv.Itoa(sum)
	}

	return strings.Join(amounts, "/")
}

// buildKeyHint returns the hotkey hint of an ability card, in its
// bottom-right corner.
func buildKeyHint(key *ebiten.Key) *widget.Container {
	return buildCardBadge(game.KeyName(key), widget.AnchorLayoutPositionEnd, widget.AnchorLayoutPositionEnd)
}

// buildCardBadge returns a small label for the corner of an ability card
// that h and v name. The semi-transparent dark background keeps the text
// readable regardless of the card's own background color.
func buildCardBadge(text string, h, v widget.AnchorLayoutPosition) *widget.Container {
	face := ui.TextFaceBold(14)

	label := widget.NewText(
		widget.TextOpts.Text(text, &face, colornames.White),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
	)

	badge := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(
			color.NRGBA{0x00, 0x00, 0x00, 100},
		)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(&widget.Insets{Left: 4, Right: 4, Top: 1, Bottom: 1}),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: h,
				VerticalPosition:   v,
				Padding:            widget.NewInsetsSimple(2),
			}),
		),
	)
	badge.AddChild(label)

	return badge
}

// activateAbilitySlot mirrors the mouse-click path: checks whether the
// ability is currently blocked (on cooldown / unit can't act), invokes the
// shared click handler, and applies the "selected" icon tint on success.
// Used by both the mouse handler and hotkey handling in Update().
func (s *Screen) activateAbilitySlot(ab ability.Ability, card *widget.Container, bgColor color.Color, iconGraphic *widget.Graphic) {
	u := s.unitByID(s.activeUnitID)
	onCooldown := u != nil && !u.AbilityReady(ab.ID)
	disabled := !onCooldown && u != nil && !ab.IsPassive && (!s.unitCanAct(u) || disruptedFor(u, ab))
	if s.botPlays() || onCooldown || disabled {
		sfx.Play(selectError)
		return
	}

	s.cancelAbilitySelection()
	s.onAbilityCardClicked(ab, card, bgColor)

	if s.selectedAbility != nil && s.selectedAbility.ID == ab.ID {
		iconGraphic.Image = asset.TintedImage(ui.AbilityImagePath(string(ab.ID)), activeAbilityFgColor, abilityCardSize)
		s.selectedAbilityIcon = iconGraphic
	}
}

// AbilityCardBgColor returns the background colour for an ability card
// based on its type: basic attack, passive, or regular ability.
func AbilityCardBgColor(ab ability.Ability) color.Color {
	switch {
	case ab.IsBasicAttack():
		return basicAttackBgColor
	case ab.IsPassive:
		return passiveAbilityBgColor
	default:
		return abilityBgColor
	}
}

// abilityImage loads the icon for the given ability ID at the specified size.
// Size defaults to 64px if not provided.
func abilityImage(abilityID string, sizeOpt ...int) *ebiten.Image {
	size := 64
	if len(sizeOpt) > 0 {
		size = sizeOpt[0]
	}
	return ui.AbilityImage(abilityID, size)
}

// buildAbilityToolTip constructs the tooltip content for an ability card,
// including icon, name, description, and optional stat rows (cooldown, range, passive).
func (s *Screen) buildAbilityToolTip(ab ability.Ability) *widget.Container {
	u := s.unitByID(s.activeUnitID)
	if u == nil {
		return abilityToolTipContent(ab, -1, 0)
	}
	atk := u.CurrentAtk
	var plates []*widget.Container
	plate := func(icon *ebiten.Image, bonus int) {
		plates = append(plates, ui.Plate(icon, fmt.Sprintf("+%d", bonus)))
	}
	// What the statuses add is in the unit's ATK already: it is told of apart.
	for _, b := range statusBonuses(u, ab) {
		atk -= b.atk
		plate(asset.Image(fmt.Sprintf("statuses/%s.png", b.by), bonusIcon), b.atk)
	}
	if bonus := steadyAimBonus(u, ab); bonus > 0 {
		plate(abilityImage(string(ability.SteadyAim), bonusIcon), bonus)
	}

	return abilityToolTipContent(ab, atk, u.ExtraCooldown[ab.ID.Plain()], plates...)
}

// AbilityToolTip is the tooltip of an ability card, shown above the card:
// icon, name, description and stat rows. atk fills in the damage; a
// negative atk leaves the damage out. A non-empty hint is a muted last line,
// such as how to act on the card.
func AbilityToolTip(ab ability.Ability, atk int, hint string) *widget.ToolTip {
	content := abilityToolTipContent(ab, atk, 0)
	if hint != "" {
		content.AddChild(buildToolTipRow(hint, ttHintColor))
	}

	return aboveCard(content)
}

// aboveCard is the tooltip with content, on its shadow, shown above the card it is of.
func aboveCard(content *widget.Container) *widget.ToolTip {
	return widget.NewToolTip(
		widget.ToolTipOpts.Content(ui.Shadowed(content)),
		widget.ToolTipOpts.Position(widget.TOOLTIP_POS_WIDGET),
		widget.ToolTipOpts.Offset(stdImg.Point{X: 0, Y: ui.TipShadow + ui.TipShadowDrop - 8}),
		widget.ToolTipOpts.AnchorOriginHorizontal(widget.TOOLTIP_ANCHOR_MIDDLE),
		widget.ToolTipOpts.AnchorOriginVertical(widget.TOOLTIP_ANCHOR_START),
		widget.ToolTipOpts.ContentOriginHorizontal(widget.TOOLTIP_ANCHOR_MIDDLE),
		widget.ToolTipOpts.ContentOriginVertical(widget.TOOLTIP_ANCHOR_END),
	)
}

// EgoClash is what it is called when heroes have the same skill, and each waits longer
// for it.
const EgoClash = "Ego Clash"

// bonusIcon is the size of the picture of an ability or a status by what it adds to the damage.
const bonusIcon = 15

// abilityToolTipContent is what a tooltip tells of ab, used by one with the given atk; see
// AbilityToolTip. extraCooldown is how many turns longer they wait for it. more goes after
// the damage, on the same line.
func abilityToolTipContent(ab ability.Ability, atk, extraCooldown int, more ...*widget.Container) *widget.Container {
	level := ""
	if ab.Level > 0 {
		level = fmt.Sprintf("Lv.%d", ab.Level)
	}
	c := buildToolTipBase(abilityImage(string(ab.ID), 28), ab.Name, level)

	c.AddChild(widget.NewText(
		widget.TextOpts.Text(ab.Description, &toolTipTextTF, ttTextColor),
		widget.TextOpts.MaxWidth(350),
	))

	if ab.DamageHint != "" && atk >= 0 {
		val := strings.ReplaceAll(ab.DamageHint, ability.HintCurrentATK, strconv.Itoa(atk))
		row := buildToolTipRow("Damage: "+val, colornames.Orange)
		for _, m := range more {
			m.GetWidget().LayoutData = widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}
			row.AddChild(m)
		}
		c.AddChild(row)
	}
	if ab.Cooldown > 0 {
		text := fmt.Sprintf("Cooldown: %d", ab.Cooldown+extraCooldown)
		if extraCooldown > 0 {
			text += fmt.Sprintf(" (+%d for %s)", extraCooldown, EgoClash)
		}
		c.AddChild(buildToolTipRow(text, colornames.Skyblue))
	}
	if ab.Range > 0 {
		label := "Melee"
		if ab.Range > 1 {
			label = fmt.Sprintf("Range: %d", ab.Range)
		}
		c.AddChild(buildToolTipRow(label, colornames.Palegreen))
	}
	if ab.IsPassive {
		c.AddChild(buildToolTipRow("Passive", colornames.Plum))
	}

	return c
}

// buildToolTipRow returns a horizontal row container with a single coloured text label.
// Used to display ability stats (cooldown, range, passive) in tooltips.
func buildToolTipRow(text string, c color.Color) *widget.Container {
	row := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(4),
		)),
	)
	row.AddChild(widget.NewText(
		widget.TextOpts.Text(text, &toolTipTextTF, c),
	))
	return row
}

// abilityKeyForSlot returns the configured hotkey for the ability in the
// given slot (0-based: 0 → Ability1, 1 → Ability2, ...), or nil if the
// slot has no keybinding (either out of range or unbound).
func abilityKeyForSlot(slot int) *ebiten.Key {
	kb := config.Get().Keybindings
	switch slot {
	case 0:
		return kb.Ability1
	case 1:
		return kb.Ability2
	case 2:
		return kb.Ability3
	case 3:
		return kb.Ability4
	case 4: //nolint:mnd
		return kb.Ability5
	case 5: //nolint:mnd
		return kb.Ability6
	default:
		return nil
	}
}

// disruptedFor reports whether Disrupt keeps u from using ab: a disrupted
// unit has only its basic attack.
func disruptedFor(u *ds.Unit, ab ability.Ability) bool {
	return u.HasStatus(status.Disrupted) && !ab.IsBasicAttack()
}
