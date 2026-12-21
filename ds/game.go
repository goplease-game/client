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

	// HideGameLog keeps the game log closed, whatever the settings, and
	// drops its button and key: a scenario may do without it.
	HideGameLog bool `json:"hide_game_log,omitempty"`
	// HideInfoPanel keeps the unit info panel at the top left closed.
	HideInfoPanel bool `json:"hide_info_panel,omitempty"`
	// HideRoundBanner drops the "ROUND X" banner at the start of each round;
	// its sound still plays.
	HideRoundBanner bool `json:"hide_round_banner,omitempty"`
	// SurviveRounds, when above zero, is the round a scenario is won after:
	// the round banner tells how many are left.
	SurviveRounds int `json:"survive_rounds,omitempty"`
	// EndScreen, if set, ends the game with the scenario's own results in
	// place of the match's.
	EndScreen *EndScreen `json:"end_screen,omitempty"`
	// Endless is set when the match is an endless run: where it stands.
	Endless *EndlessState `json:"endless,omitempty"`
	// Offline is set when the match runs on the server built into the
	// client: its result counts on no leaderboard.
	Offline bool `json:"offline,omitempty"`
	// OpenBoard is set when the board is a whole dungeon level, larger than
	// the screen: the arena draws only what lies on it, and its camera
	// follows the unit whose turn it is.
	OpenBoard bool `json:"open_board,omitempty"`
}

// EndlessState is where an endless run stands: the server sends it at the
// start and whenever it changes.
type EndlessState struct {
	Round            int `json:"round"`
	Points           int `json:"points"`
	NextUpgradeRound int `json:"next_upgrade_round"`

	Score         int `json:"score"`
	Kills         int `json:"kills"`
	TopKillLevel  int `json:"top_kill_level"`
	HeroesLost    int `json:"heroes_lost"`
	DamageDealt   int `json:"damage_dealt"`
	DamageTaken   int `json:"damage_taken"`
	ShieldApplied int `json:"shield_applied"`
	HealingDone   int `json:"healing_done"`
}

// EndlessUpgradeChoice is the upgrade chosen for a hero. Upgrade is one of
// server.UpgradeHP, UpgradeATK, UpgradeMP.
type EndlessUpgradeChoice struct {
	UnitID  string `json:"unit_id"`
	Upgrade string `json:"upgrade"`
}

// EndlessUpgradePayload spends the player's upgrade points: one upgrade for
// each hero, all at once.
type EndlessUpgradePayload struct {
	Upgrades []EndlessUpgradeChoice `json:"upgrades"`
}

// EndScreen is how a scenario ends: its objectives, each marked met or
// failed, and the game's length.
type EndScreen struct {
	// VictoryText is the scenario's last word on a win, over the objectives.
	VictoryText string `json:"victory_text,omitempty"`
	// ShowUnits adds both sides' units under the objectives.
	ShowUnits bool `json:"show_units,omitempty"`
	// ShowStats adds the match's detailed score: both sides' stats side by
	// side, between the units if they show.
	ShowStats bool `json:"show_stats,omitempty"`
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
	// Endless is set when the match is an endless run.
	Endless *EndlessState `json:"endless,omitempty"`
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
