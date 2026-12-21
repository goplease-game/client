package contentclient

import (
	"context"
	"net/http"
	"time"

	"github.com/goplease-game/game-server/party"
)

// MatchResult is one side of a finished match.
type MatchResult struct {
	// PlayerType is user, guest or PlayerTypeBot.
	PlayerType string `json:"player_type"`
	UserID     string `json:"user_id"`
	// Name is the player's name at the time of the match.
	Name  string `json:"name"`
	Won   bool   `json:"won"`
	Score int    `json:"score"`
	// Party is the party the player fielded, as it was in that match.
	// Nil for matches played before snapshots existed.
	Party *party.MatchSnapshot `json:"party"`
	// Endless is how the player's endless run went. Nil for the enemies'
	// bot, for other matches and for runs played before it was kept.
	Endless *EndlessStats `json:"endless"`
}

// EndlessStats is how an endless run went, besides its score and rounds.
type EndlessStats struct {
	Kills         int `json:"kills"`
	DamageDealt   int `json:"damage_dealt"`
	DamageTaken   int `json:"damage_taken"`
	ShieldApplied int `json:"shield_applied"`
	HealingDone   int `json:"healing_done"`
}

// PlayerTypeBot is the player type of a bot's seat.
const PlayerTypeBot = "bot"

// GameMatch is a finished ranked match or endless run with both sides.
type GameMatch struct {
	ID        string    `json:"id"`
	Ranked    bool      `json:"ranked"`
	EndReason string    `json:"end_reason"`
	Rounds    int       `json:"rounds"`
	StartedAt time.Time `json:"started_at"`
	EndedAt   time.Time `json:"ended_at"`
	// Results come winner first.
	Results []MatchResult `json:"results"`
}

// GameMatch returns a ranked match with both sides' parties.
func (c *Client) GameMatch(ctx context.Context, id string) (*GameMatch, error) {
	var out GameMatch
	err := c.doJSON(ctx, http.MethodGet, "/api/matches/"+id+"/", "", nil, &out)
	if err != nil {
		return nil, err
	}

	return &out, nil
}
