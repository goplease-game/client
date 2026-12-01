package contentclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

var (
	// ErrUnauthorized is returned when the content server no longer accepts
	// the session token (it expired or was revoked).
	ErrUnauthorized = errors.New("session is not valid")

	errUnexpectedStatus = errors.New("unexpected status")
	errEmptyTicket      = errors.New("empty ticket")
)

type gameTicketResponse struct {
	Ticket string `json:"ticket"`
}

// CreateGameTicket exchanges the session token for a short-lived, single-use
// ticket that proves to the game server who the player is.
//
// The token goes in the Authorization header rather than a cookie, because
// the browser build cannot set cookies on its own requests.
func (c *Client) CreateGameTicket(ctx context.Context, token string) (string, error) {
	req, err := c.newRequest(ctx, http.MethodPost, "/api/game-ticket/", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.cl.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return "", ErrUnauthorized
	default:
		return "", fmt.Errorf("create game ticket: %w %d", errUnexpectedStatus, resp.StatusCode)
	}

	var out gameTicketResponse
	err = json.NewDecoder(resp.Body).Decode(&out)
	if err != nil {
		return "", err
	}
	if out.Ticket == "" {
		return "", fmt.Errorf("create game ticket: %w", errEmptyTicket)
	}

	return out.Ticket, nil
}
