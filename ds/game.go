package ds

import "github.com/goplease-game/client/tutorial"

// GameSnapshot is a serializable snapshot of the full game state.
type GameSnapshot struct {
	ArenaID         string  `json:"arena_id"`
	Board           Board   `json:"board"`
	Player          Player  `json:"player"`
	OpponentName    string  `json:"opponent_name"`
	OpponentIsBot   bool    `json:"opponent_is_bot,omitempty"`
	UnitsQueue      []*Unit `json:"units_queue"`
	ActiveUnitID    string  `json:"active_unit_id"`
	Round           int     `json:"round"`
	TurnTimeSeconds int     `json:"turn_time_seconds"`

	MaxPhantomAPPerUnitPerTurn int `json:"max_phantom_ap_per_unit_per_turn"`

	// RejoinToken gets the player back into an online match after the
	// connection drops; "" in practice.
	RejoinToken string `json:"rejoin_token,omitempty"`

	Tutorial tutorial.Chapter
}

// NewGamePayload is sent to the client when a new match starts, containing
// the initial board, player, and match configuration.
type NewGamePayload struct {
	ArenaID                    string  `json:"arena_id"`
	Board                      Board   `json:"board"`
	Queue                      []*Unit `json:"queue,omitempty"`
	Player                     *Player `json:"player"`
	Opponent                   string  `json:"opponent"`
	TurnTimeSeconds            int     `json:"turn_time_seconds"` // 0 = no timer
	MaxPhantomAPPerUnitPerTurn int     `json:"max_phantom_ap_per_unit_per_turn"`
	Round                      int     `json:"round"`
	// ActiveUnitID is the unit whose turn it is, when rejoining a match in play.
	ActiveUnitID string `json:"active_unit_id,omitempty"`
	// RejoinToken is the secret key to get back into this match.
	RejoinToken string `json:"rejoin_token,omitempty"`
	// OpponentIsBot is set when the opponent is computer-controlled.
	OpponentIsBot bool `json:"opponent_is_bot,omitempty"`
}

// RejoinMatchPayload asks the server to get back into a match, or, with
// Abandon, to leave it and lose.
type RejoinMatchPayload struct {
	Token   string `json:"token"`
	Abandon bool   `json:"abandon,omitempty"`
}

// ErrorResponse is sent to the client to report an error condition.
type ErrorResponse struct {
	Message string `json:"message"`
}

// FriendRoomCreatedPayload is received when the server successfully creates a friend room.
type FriendRoomCreatedPayload struct {
	JoinCode string `json:"join_code"`
}
