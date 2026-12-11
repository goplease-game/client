package contentclient

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

// FeedbackMaxLen is the most characters feedback can have, as the content
// server allows.
const FeedbackMaxLen = 2000

// FeedbackGameLogMaxLen is the most bytes of game log JSON the content
// server keeps.
const FeedbackGameLogMaxLen = 1 << 20

const (
	// feedbackTries is how many times sending feedback is tried, when it
	// fails on the way or on the server's side.
	feedbackTries = 3
	// feedbackTryTimeout bounds one try: a screenshot on a slow connection
	// takes a while.
	feedbackTryTimeout = 90 * time.Second
)

// feedbackRetryWaits are the waits before the tries after the first.
var feedbackRetryWaits = []time.Duration{2 * time.Second, 5 * time.Second}

// ErrTooManyRequests is returned when the server refuses a request because
// too many of them were made recently.
var ErrTooManyRequests = errors.New("too many requests")

// FeedbackSource tells where in the game feedback is sent from.
type FeedbackSource string

// Feedback sources.
const (
	FeedbackFromMainMenu FeedbackSource = "main_menu"
	FeedbackFromMatch    FeedbackSource = "match"
)

// Feedback is a player's free text for the developers.
type Feedback struct {
	Text   string
	Source FeedbackSource
	// MatchID is the arena the player is in, when sent from a match.
	MatchID string
	// ClientVersion is the client's build.
	ClientVersion string
	// GameLog is the match's game log, oldest line first, when the player
	// sends it. SendFeedback leaves out its first lines past
	// FeedbackGameLogMaxLen.
	GameLog []GameLogEntry
	// Screenshot is a PNG of the game, when the player sends it.
	Screenshot []byte
}

// SendFeedback sends feedback as a multipart form: the game log as a
// gzipped JSON file, the screenshot as a PNG file. token may be empty:
// guests can send it too. It tries again when the request fails on the way
// or on the server's side, within ctx. A text the server refuses comes back
// as an *InputError, and too much feedback in a short time as
// ErrTooManyRequests.
func (c *Client) SendFeedback(ctx context.Context, token string, fb Feedback) error {
	body, contentType, err := feedbackForm(fb)
	if err != nil {
		return fmt.Errorf("send feedback: %w", err)
	}

	for try := range feedbackTries {
		if try > 0 {
			select {
			case <-ctx.Done():
				return fmt.Errorf("send feedback: %w", err)
			case <-time.After(feedbackRetryWaits[min(try-1, len(feedbackRetryWaits)-1)]):
			}
		}

		var retry bool
		retry, err = c.sendFeedbackOnce(ctx, token, body, contentType)
		if !retry || ctx.Err() != nil {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("send feedback: %w", err)
	}

	return nil
}

// sendFeedbackOnce tries to send the feedback form once, and tells whether
// a failure is worth another try.
func (c *Client) sendFeedbackOnce(ctx context.Context, token string, body []byte, contentType string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, feedbackTryTimeout)
	defer cancel()

	req, err := c.newRequest(ctx, http.MethodPost, "/api/feedback/", bytes.NewReader(body))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", contentType)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	// Not c.cl: its timeout is for small requests, and this one may carry
	// megabytes. The try's context bounds it instead.
	resp, err := uploadClient.Do(req)
	if err != nil {
		return true, err
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusOK:
		// Read to the end: the browser aborts a response closed early.
		_, _ = io.Copy(io.Discard, resp.Body)
		return false, nil
	case resp.StatusCode >= http.StatusInternalServerError, resp.StatusCode == http.StatusRequestTimeout:
		return true, responseError(resp)
	default:
		return false, responseError(resp)
	}
}

// uploadClient sends requests that may take long, each bounded by its
// context.
var uploadClient = &http.Client{}

// feedbackForm encodes fb as a multipart form, returning it and its
// content type.
func feedbackForm(fb Feedback) ([]byte, string, error) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fields := [][2]string{
		{"text", fb.Text},
		{"source", string(fb.Source)},
		{"match_id", fb.MatchID},
		{"client_version", fb.ClientVersion},
		{"os", systemName()},
	}
	for _, f := range fields {
		if f[1] == "" {
			continue
		}
		err := mw.WriteField(f[0], f[1])
		if err != nil {
			return nil, "", err
		}
	}

	gameLog, err := zipGameLog(LastGameLogEntries(fb.GameLog, FeedbackGameLogMaxLen))
	if err != nil {
		return nil, "", err
	}
	files := []struct {
		field, name string
		data        []byte
	}{
		{"game_log", "game-log.json.gz", gameLog},
		{"screenshot", "screenshot.png", fb.Screenshot},
	}
	for _, f := range files {
		if len(f.data) == 0 {
			continue
		}
		w, err := mw.CreateFormFile(f.field, f.name)
		if err != nil {
			return nil, "", err
		}
		_, err = w.Write(f.data)
		if err != nil {
			return nil, "", err
		}
	}

	err = mw.Close()
	if err != nil {
		return nil, "", err
	}

	return body.Bytes(), mw.FormDataContentType(), nil
}

// zipGameLog returns entries as a gzipped JSON array; nil for none.
func zipGameLog(entries []GameLogEntry) ([]byte, error) {
	if len(entries) == 0 {
		return nil, nil
	}

	var zipped bytes.Buffer
	zw := gzip.NewWriter(&zipped)
	err := json.NewEncoder(zw).Encode(entries)
	if err != nil {
		return nil, fmt.Errorf("encode game log: %w", err)
	}
	err = zw.Close()
	if err != nil {
		return nil, fmt.Errorf("zip game log: %w", err)
	}

	return zipped.Bytes(), nil
}

// GameLogEntry is a line of a match's game log, as the game shows it.
type GameLogEntry struct {
	Time time.Time `json:"time"`
	// Kind is what the line is about, such as system or action.
	Kind string `json:"kind"`
	// Text is the server's text, with tags naming units and players by ID.
	Text string `json:"text"`
}

// LastGameLogEntries returns the last of entries that together take at
// most maxLen bytes of JSON: the end of a match matters most.
func LastGameLogEntries(entries []GameLogEntry, maxLen int) []GameLogEntry {
	const brackets, comma = 2, 1

	size := brackets
	for i := len(entries) - 1; i >= 0; i-- {
		line, err := json.Marshal(entries[i])
		if err != nil {
			return entries[i+1:]
		}
		size += len(line) + comma
		if size > maxLen {
			return entries[i+1:]
		}
	}

	return entries
}
