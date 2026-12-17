package contentclient_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	contentclient "github.com/goplease-game/client/content-client"
)

func TestPosts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/posts/" || r.URL.Query().Get("page") != "2" || r.URL.Query().Get("per_page") != "10" {
			t.Errorf("request %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"a","kind":"changelog","title":"T","body_html":"<p>x</p>",` +
			`"version":"0.6.0","highlight":true,"published":"2026-12-14T10:00:00Z"}],"count":11}`))
	}))
	defer srv.Close()

	page, err := contentclient.NewWithURL(srv.URL).Posts(context.Background(), 2, 10)
	if err != nil {
		t.Fatal(err)
	}
	if page.Count != 11 || len(page.Data) != 1 {
		t.Fatalf("page %+v", page)
	}
	p := page.Data[0]
	if p.Kind != contentclient.PostChangelog || p.BodyHTML != "<p>x</p>" || p.Version != "0.6.0" || !p.Highlight || p.Published.Day() != 14 {
		t.Errorf("post %+v", p)
	}
}

func TestPostsStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	_, err := contentclient.NewWithURL(srv.URL).Posts(context.Background(), 1, 10)
	if err == nil {
		t.Error("no error for a failed request")
	}
}
