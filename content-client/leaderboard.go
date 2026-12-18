package contentclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// LeaderboardPeriod selects the time window of the leaderboard.
type LeaderboardPeriod string

// Leaderboard periods supported by the content server.
const (
	LeaderboardToday LeaderboardPeriod = "today"
	LeaderboardWeek  LeaderboardPeriod = "week"
	LeaderboardMonth LeaderboardPeriod = "month"
	LeaderboardYear  LeaderboardPeriod = "year"
)

// LeaderboardEntry is a user's best ranked win within the period.
type LeaderboardEntry struct {
	Rank            int       `json:"rank"`
	UserID          string    `json:"user_id"`
	Username        string    `json:"username"`
	MatchID         string    `json:"match_id"`
	Score           int       `json:"score"`
	Rounds          int       `json:"rounds"`
	DurationSeconds int       `json:"duration_seconds"`
	EndedAt         time.Time `json:"ended_at"`
}

// Leaderboard is the top of a period plus the player's own place.
type Leaderboard struct {
	Top []LeaderboardEntry `json:"top"`
	// Me is the player's own entry, inside or outside Top. Nil for guests
	// and for players without a ranked win in the period.
	Me *LeaderboardEntry `json:"me"`
}

// Leaderboard returns the top 10 of the period. With a session token it
// also returns the player's own place; pass "" for a guest.
func (c *Client) Leaderboard(ctx context.Context, period LeaderboardPeriod, token string) (*Leaderboard, error) {
	return c.leaderboard(ctx, "/api/leaderboard/"+string(period)+"/", token)
}

// EndlessLeaderboard returns the top 10 of the period ranked by each
// player's best endless run, as Leaderboard does by their best ranked win.
func (c *Client) EndlessLeaderboard(ctx context.Context, period LeaderboardPeriod, token string) (*Leaderboard, error) {
	return c.leaderboard(ctx, "/api/leaderboard/endless/"+string(period)+"/", token)
}

// leaderboard loads the leaderboard at path.
func (c *Client) leaderboard(ctx context.Context, path, token string) (*Leaderboard, error) {
	req, err := c.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.cl.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("leaderboard: %w %d", errUnexpectedStatus, resp.StatusCode)
	}

	var out Leaderboard
	err = json.NewDecoder(resp.Body).Decode(&out)
	if err != nil {
		return nil, err
	}

	return &out, nil
}
