package contentclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// PostKind is what a post is about.
type PostKind string

// Post kinds the content server knows.
const (
	PostAnnouncement PostKind = "announcement"
	PostChangelog    PostKind = "changelog"
)

// Post is an announcement or a changelog shown on the main screen.
type Post struct {
	ID    string   `json:"id"`
	Kind  PostKind `json:"kind"`
	Title string   `json:"title"`
	// BodyHTML is the body as the server rendered and cleaned it: a small
	// set of tags, see the posttext package.
	BodyHTML string `json:"body_html"`
	// Version is the game version a changelog is for; empty otherwise.
	Version   string    `json:"version,omitempty"`
	Highlight bool      `json:"highlight"`
	Published time.Time `json:"published"`
}

// PostsPage is one page of posts, newest first, and how many there are in
// all.
type PostsPage struct {
	Data  []Post `json:"data"`
	Count int    `json:"count"`
}

// Posts returns page (from 1) of the published posts, perPage to a page,
// newest first.
func (c *Client) Posts(ctx context.Context, page, perPage int) (*PostsPage, error) {
	q := url.Values{}
	q.Set("page", strconv.Itoa(page))
	q.Set("per_page", strconv.Itoa(perPage))

	req, err := c.newRequest(ctx, http.MethodGet, "/api/posts/?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.cl.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("posts: %w %d", errUnexpectedStatus, resp.StatusCode)
	}

	var out PostsPage
	err = json.NewDecoder(resp.Body).Decode(&out)
	if err != nil {
		return nil, err
	}

	return &out, nil
}
