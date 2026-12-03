package contentclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

var (
	// ErrUnauthorized is returned when the content server no longer accepts
	// the session token (it expired or was revoked).
	ErrUnauthorized = errors.New("session is not valid")
	// ErrPartyNotReady is returned when the chosen party cannot go into
	// battle yet: a slot is empty or it breaks the rules.
	ErrPartyNotReady = errors.New("party is not ready for battle")

	errUnexpectedStatus = errors.New("unexpected status")
	errEmptyTicket      = errors.New("empty ticket")
)

type gameTicketRequest struct {
	PartyID string `json:"party_id,omitempty"`
}

type gameTicketResponse struct {
	Ticket string `json:"ticket"`
}

// CreateGameTicket exchanges the session token for a short-lived, single-use
// ticket that proves to the game server who the player is and which party
// they play. With partyID "" the player plays the default party; otherwise
// it must be one of their valid parties (see ErrNotFound, ErrPartyNotReady).
//
// The token goes in the Authorization header rather than a cookie, because
// the browser build cannot set cookies on its own requests.
func (c *Client) CreateGameTicket(ctx context.Context, token, partyID string) (string, error) {
	var body io.Reader
	if partyID != "" {
		b, err := json.Marshal(gameTicketRequest{PartyID: partyID})
		if err != nil {
			return "", err
		}
		body = bytes.NewReader(b)
	}

	req, err := c.newRequest(ctx, http.MethodPost, "/api/game-ticket/", body)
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
	case http.StatusNotFound:
		return "", fmt.Errorf("create game ticket: party %s: %w", partyID, ErrNotFound)
	case http.StatusUnprocessableEntity:
		return "", fmt.Errorf("create game ticket: party %s: %w", partyID, ErrPartyNotReady)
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
