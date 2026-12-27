package ds

import (
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/ability/status"
)

// ApplyState represents a single, atomic state mutation applied to a unit.
// Sequential execution of these states forms the visual timeline on the client side.
// TODO need review:
//
//	if I apply ChangeX, I always need to apply SetX, Change & Set can be combined into one struct?
//	ApplyState constructors also will be simpler
type ApplyState struct {
	ToUnitID string `json:"to_unit_id,omitempty"`

	SetPhantomAP *int `json:"set_phantom_ap,omitempty"`

	SkipTurn bool    `json:"skip_turn,omitempty"`
	ShowText *string `json:"show_text,omitempty"`
	// Lesson is a skill of the unit that has got better with practice.
	Lesson string `json:"lesson,omitempty"`

	// Movement
	MoveTo *HexCoord `json:"move_to,omitempty"` // New position on the grid

	// Delta changes used to trigger floating text or combat UI animations
	ChangeHP     *int `json:"change_hp,omitempty"`
	ChangeAP     *int `json:"change_ap,omitempty"`
	ChangeMP     *int `json:"change_mp,omitempty"`
	ChangeShield *int `json:"change_shield,omitempty"`
	ChangeAtk    *int `json:"change_atk,omitempty"`

	// Absolute values used for hard state synchronization after the animation plays
	SetHP     *int `json:"set_hp,omitempty"`
	SetBaseHP *int `json:"set_base_hp,omitempty"`
	SetAP     *int `json:"set_ap,omitempty"`
	SetMP     *int `json:"set_mp,omitempty"`
	SetBaseMP *int `json:"set_base_mp,omitempty"`
	SetShield *int `json:"set_shield,omitempty"`
	SetAtk    *int `json:"set_atk,omitempty"`

	SetCooldown *map[ability.ID]int `json:"set_cooldown,omitempty"`
	// SetAbility is an ability of the unit at its new level.
	SetAbility *ability.ID `json:"set_ability,omitempty"`

	// Statuses and effects
	IsDead        bool           `json:"is_dead,omitempty"`
	RemoveCorpse  bool           `json:"remove_corpse,omitempty"` // corpse is gone from the board
	AddStatus     *status.Type   `json:"add_status,omitempty"`
	AddStatusMeta map[string]any `json:"add_status_meta,omitempty"`
	RemoveStatus  *status.Type   `json:"remove_status,omitempty"`

	// Raised is set when a corpse is a living unit again, last in the queue, with nothing
	// left of what it had on.
	Raised bool `json:"raised,omitempty"`

	SetStatusDuration map[status.Type]int `json:"set_status_duration,omitempty"`
	// SetStatusValue is sent for a status stronger than it usually is.
	SetStatusValue map[status.Type]int `json:"set_status_value,omitempty"`
	// SetStatusGained is how much ATK a status has given by now, see status.Value.
	SetStatusGained map[status.Type]int `json:"set_status_gained,omitempty"`

	UseAbility *UseAbilityPayload `json:"use_ability,omitempty"`

	// ItemUsed is set when the unit has used up the item it carried.
	ItemUsed bool `json:"item_used,omitempty"`
	// NextItem is what it carries from then on, nil if nothing.
	NextItem *Item `json:"next_item,omitempty"`
}

// ApplyStates represents a collection of atomic state mutations bound to a single unit.
type ApplyStates []ApplyState

// NewUnitStates initializes a new ApplyStates slice dedicated to a specific unit's timeline events.
func NewUnitStates(ss ...ApplyState) ApplyStates {
	return ss
}

// Add appends new states to this unit's timeline.
func (s *ApplyStates) Add(ss ...ApplyState) ApplyStates {
	*s = append(*s, ss...)
	return *s
}
