// Package ws ...
package ws

import (
	"encoding/json"
)

// Client is the interface implemented by both the real WebSocket client and
// the mock client used in practice mode.
type Client interface {
	Inbox() <-chan InMessage
	Status() ConnStatus
	Send(v OutMessage)
	Connect(playerID string)
	Disconnect()
	// GuestWarning tells why a signed-in player ended up connected as a
	// guest, or returns "" when there is nothing to warn about.
	GuestWarning() string
}

// InMessage is a message received from the server, with the payload left
// as raw JSON until the action is known.
type InMessage struct {
	Action Action          `json:"action"`
	Data   json.RawMessage `json:"data"`
}

// OutMessage is a message sent to the server.
type OutMessage struct {
	Action Action `json:"action"`
	Data   any    `json:"data"`
}

// ConnStatus represents the current state of the WebSocket connection.
type ConnStatus int

// Connection status values.
const (
	StatusDisconnected ConnStatus = iota
	StatusConnecting
	StatusConnected
	StatusError
)

// Action identifies the type of message exchanged over the WebSocket connection.
type Action string

// Action identifiers exchanged between client and server.
const (
	ConnectedAction         Action = "connected"
	SearchingOppAction      Action = "searching_opp"
	NewGameAction           Action = "new_game"
	NewEndlessGameAction    Action = "new_endless_game"
	ReadyToPlay             Action = "ready_to_play"
	WaitingForOpponent      Action = "waiting_for_opponent"
	EndTurnAction           Action = "end_turn"
	PlaceUnitAction         Action = "place_unit"
	UnitPlacedAction        Action = "unit_placed"
	PlayUnitAction          Action = "play_unit"
	UnitMovedAction         Action = "unit_moved"
	UseAbility              Action = "use_ability"
	UseItem                 Action = "use_item"
	ApplyState              Action = "apply_state"
	NewRound                Action = "new_round"
	OppDisconnectedAction   Action = "opp_disconnected"
	ActivityAction          Action = "activity"
	RejoinMatchAction       Action = "rejoin_match"
	RejoinFailedAction      Action = "rejoin_failed"
	CancelMatchAction       Action = "cancel_match"
	MatchCancelledAction    Action = "match_canceled"
	Surrender               Action = "surrender"
	OpponentSurrendered     Action = "opponent_surrendered"
	EscapedAction           Action = "escaped"
	YouWin                  Action = "you_win"
	YouLose                 Action = "you_lose"
	ErrorAction             Action = "error"
	ActiveUnitChangedAction Action = "active_unit_changed"

	CreateFriendGameAction   Action = "create_friend_game"
	JoinFriendGameAction     Action = "join_friend_game"
	FriendRoomCreatedAction  Action = "friend_room_created"
	FriendRoomNotFoundAction Action = "friend_room_not_found"
	FriendRoomExpiredAction  Action = "friend_room_expired"
	CancelFriendRoomAction   Action = "cancel_friend_room"

	GameLogAction Action = "game_log"

	// EndlessStateAction tells where an endless run stands;
	// EndlessUpgradeAction spends one of the player's upgrade points.
	EndlessStateAction   Action = "endless_state"
	EndlessUpgradeAction Action = "endless_upgrade"
)
