package contentclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

var (
	// ErrNotFound is returned when the party does not exist or belongs to
	// someone else.
	ErrNotFound = errors.New("not found")
	// ErrPartyLimit is returned when the user already has as many parties
	// as allowed.
	ErrPartyLimit = errors.New("party limit reached")
)

// InputError is returned when the content server rejects the data sent:
// Fields maps a field ("name", "hp", "abilities.passive", "unit", …) to
// what is wrong with it.
type InputError struct {
	Fields map[string]string
}

func (e *InputError) Error() string {
	keys := make([]string, 0, len(e.Fields))
	for k := range e.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + ": " + e.Fields[k]
	}

	return "invalid input: " + strings.Join(parts, "; ")
}

// Ability is an ability a unit can take.
type Ability struct {
	ID          ability.ID        `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Kind        ability.Kind      `json:"kind"`
	AttackReq   ability.AttackReq `json:"attack_req"`
}

// Party is a party stored on the content server.
type Party struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	// Description is a short text about the party; may be empty.
	Description string     `json:"description"`
	IsDefault   bool       `json:"is_default"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`

	// Valid tells whether the party can go into battle. When it cannot,
	// Problems says what is missing or wrong.
	Valid    bool            `json:"valid"`
	Problems []party.Problem `json:"problems"`

	// Units are the filled slots, in slot order.
	Units []PartyUnit `json:"units"`
}

// Lineup returns a copy of the party's heroes in the form the game rules
// take.
func (p Party) Lineup() party.Party {
	units := make([]party.Unit, len(p.Units))
	for i, u := range p.Units {
		units[i] = u.Unit
		units[i].Abilities = maps.Clone(u.Abilities)
	}

	return party.Party{Units: units}
}

// PartyUnit is a unit of a stored party.
type PartyUnit struct {
	party.Unit

	ID string `json:"id"`
}

// UserParties is the user's parties and how many they may have.
type UserParties struct {
	Parties []Party `json:"parties"`
	Limit   int     `json:"limit"`
}

type abilitiesResponse struct {
	Abilities []Ability `json:"abilities"`
}

// Abilities returns the abilities a unit can take, in catalog order.
func (c *Client) Abilities(ctx context.Context) ([]Ability, error) {
	var out abilitiesResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/abilities/", "", nil, &out)
	if err != nil {
		return nil, fmt.Errorf("abilities: %w", err)
	}

	return out.Abilities, nil
}

// DefaultParty returns the party guests and new players play.
func (c *Client) DefaultParty(ctx context.Context) (*Party, error) {
	var out Party
	err := c.doJSON(ctx, http.MethodGet, "/api/parties/default/", "", nil, &out)
	if err != nil {
		return nil, fmt.Errorf("default party: %w", err)
	}

	return &out, nil
}

// Parties returns the user's parties, oldest first.
func (c *Client) Parties(ctx context.Context, token string) (*UserParties, error) {
	var out UserParties
	err := c.doJSON(ctx, http.MethodGet, "/api/parties/", token, nil, &out)
	if err != nil {
		return nil, fmt.Errorf("parties: %w", err)
	}

	return &out, nil
}

// CreateParty creates an empty party with a generated name. It fails with
// ErrPartyLimit when the user already has the most parties allowed.
func (c *Client) CreateParty(ctx context.Context, token string) (*Party, error) {
	var out Party
	err := c.doJSON(ctx, http.MethodPost, "/api/parties/", token, nil, &out)
	if err != nil {
		return nil, fmt.Errorf("create party: %w", err)
	}

	return &out, nil
}

// Party returns one of the user's parties.
func (c *Client) Party(ctx context.Context, token, partyID string) (*Party, error) {
	var out Party
	err := c.doJSON(ctx, http.MethodGet, partyPath(partyID), token, nil, &out)
	if err != nil {
		return nil, fmt.Errorf("party: %w", err)
	}

	return &out, nil
}

// UpdateParty sets the name and description of one of the user's parties.
func (c *Client) UpdateParty(ctx context.Context, token, partyID, name, description string) (*Party, error) {
	body := map[string]string{"name": name, "description": description}

	var out Party
	err := c.doJSON(ctx, http.MethodPatch, partyPath(partyID), token, body, &out)
	if err != nil {
		return nil, fmt.Errorf("update party: %w", err)
	}

	return &out, nil
}

// DeleteParty deletes one of the user's parties.
func (c *Client) DeleteParty(ctx context.Context, token, partyID string) error {
	err := c.doJSON(ctx, http.MethodDelete, partyPath(partyID), token, nil, nil)
	if err != nil {
		return fmt.Errorf("delete party: %w", err)
	}

	return nil
}

// SaveUnit puts u into its slot (u.Slot) of the party, replacing the unit
// there. A unit that breaks the rules is refused with an *InputError; the
// party as a whole may still be incomplete, see Party.Problems.
func (c *Client) SaveUnit(ctx context.Context, token, partyID string, u party.Unit) (*Party, error) {
	var out Party
	err := c.doJSON(ctx, http.MethodPut, unitPath(partyID, u.Slot), token, u, &out)
	if err != nil {
		return nil, fmt.Errorf("save unit: %w", err)
	}

	return &out, nil
}

// ClearUnit empties a slot of the party.
func (c *Client) ClearUnit(ctx context.Context, token, partyID string, slot int) (*Party, error) {
	var out Party
	err := c.doJSON(ctx, http.MethodDelete, unitPath(partyID, slot), token, nil, &out)
	if err != nil {
		return nil, fmt.Errorf("clear unit: %w", err)
	}

	return &out, nil
}

func partyPath(partyID string) string {
	return "/api/parties/" + partyID + "/"
}

func unitPath(partyID string, slot int) string {
	return partyPath(partyID) + "units/" + strconv.Itoa(slot) + "/"
}

// errorResponse is the content server's error body.
type errorResponse struct {
	Error       string            `json:"error"`
	InputErrors map[string]string `json:"input_errors"`
}

// doJSON sends in (when not nil) as JSON and decodes a 200/201 response
// into out (when not nil). token, when set, goes in the Authorization
// header. Error statuses become ErrUnauthorized, ErrNotFound,
// ErrPartyLimit or *InputError.
func (c *Client) doJSON(ctx context.Context, method, path, token string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}

	req, err := c.newRequest(ctx, method, path, body)
	if err != nil {
		return err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.cl.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated:
		if out == nil {
			return nil
		}
		return json.NewDecoder(resp.Body).Decode(out)
	default:
		return responseError(resp)
	}
}

// responseError turns a response's error status into ErrUnauthorized,
// ErrNotFound, ErrPartyLimit, ErrTooManyRequests, *InputError or, for any
// other, an errUnexpectedStatus error.
func responseError(resp *http.Response) error {
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return ErrUnauthorized
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusConflict:
		return ErrPartyLimit
	case http.StatusTooManyRequests:
		return ErrTooManyRequests
	case http.StatusUnprocessableEntity:
		var e errorResponse
		_ = json.NewDecoder(resp.Body).Decode(&e)
		if len(e.InputErrors) == 0 {
			e.InputErrors = map[string]string{"": e.Error}
		}
		return &InputError{Fields: e.InputErrors}
	default:
		return fmt.Errorf("%w %d", errUnexpectedStatus, resp.StatusCode)
	}
}
