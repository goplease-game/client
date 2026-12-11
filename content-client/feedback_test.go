package contentclient_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	contentclient "github.com/goplease-game/client/content-client"
)

func testEntries(n int) []contentclient.GameLogEntry {
	at := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	entries := make([]contentclient.GameLogEntry, n)
	for i := range entries {
		entries[i] = contentclient.GameLogEntry{Time: at, Kind: "action", Text: "line " + strconv.Itoa(i)}
	}

	return entries
}

// A log that fits is sent whole.
func TestLastGameLogEntriesFits(t *testing.T) {
	entries := testEntries(3)
	if got := contentclient.LastGameLogEntries(entries, 1<<20); len(got) != len(entries) {
		t.Errorf("kept %d entries, want all %d", len(got), len(entries))
	}
}

// A long log keeps its last lines, within the limit.
func TestLastGameLogEntriesKeepsEnd(t *testing.T) {
	entries := testEntries(100)
	const maxLen = 1000

	got := contentclient.LastGameLogEntries(entries, maxLen)
	if len(got) == 0 || len(got) >= len(entries) {
		t.Fatalf("kept %d of %d entries", len(got), len(entries))
	}
	if got[len(got)-1] != entries[len(entries)-1] {
		t.Errorf("last entry = %v, want %v", got[len(got)-1], entries[len(entries)-1])
	}
	data, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) > maxLen {
		t.Errorf("kept %d bytes, want at most %d", len(data), maxLen)
	}
}

// feedbackServer is a content server's feedback endpoint answering with
// statuses in turn, the last one from then on. It counts the requests and
// keeps the last one's form.
type feedbackServer struct {
	statuses []int
	calls    atomic.Int32
	form     *multipart.Form
	auth     string
}

func (s *feedbackServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	n := int(s.calls.Add(1))
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.form, s.auth = r.MultipartForm, r.Header.Get("Authorization")

	status := s.statuses[min(n, len(s.statuses))-1]
	w.WriteHeader(status)
	if status == http.StatusUnprocessableEntity {
		_, _ = w.Write([]byte(`{"error":"bad","input_errors":{"text":"is required"}}`))
	}
}

func startFeedbackServer(t *testing.T, statuses ...int) (*feedbackServer, *contentclient.Client) {
	t.Helper()
	t.Cleanup(contentclient.SetFeedbackRetryWaits(time.Millisecond))

	s := &feedbackServer{statuses: statuses}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)

	return s, contentclient.NewWithURL(srv.URL)
}

// Feedback goes as a form: the game log as a gzipped JSON file, the
// screenshot as the PNG it is.
func TestSendFeedbackForm(t *testing.T) {
	s, cl := startFeedbackServer(t, http.StatusCreated)
	entries := testEntries(2)
	shot := []byte("\x89PNG not really")

	err := cl.SendFeedback(context.Background(), "tok", contentclient.Feedback{
		Text: "units overlap", Source: contentclient.FeedbackFromMatch, MatchID: "arena-1",
		ClientVersion: "abc", GameLog: entries, Screenshot: shot,
	})
	if err != nil {
		t.Fatal(err)
	}

	if s.auth != "Bearer tok" {
		t.Errorf("authorization %q", s.auth)
	}
	want := map[string]string{
		"text": "units overlap", "source": "match", "match_id": "arena-1", "client_version": "abc",
		"os": contentclient.SystemName(),
	}
	for k, v := range want {
		if got := s.form.Value[k]; len(got) != 1 || got[0] != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}

	var gotLog []contentclient.GameLogEntry
	zr, err := gzip.NewReader(bytes.NewReader(formFile(t, s.form, "game_log")))
	if err != nil {
		t.Fatal(err)
	}
	err = json.NewDecoder(zr).Decode(&gotLog)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotLog, entries) {
		t.Errorf("game log %v, want %v", gotLog, entries)
	}
	if got := formFile(t, s.form, "screenshot"); !bytes.Equal(got, shot) {
		t.Errorf("screenshot %q, want %q", got, shot)
	}
}

// From the main menu there is nothing to attach.
func TestSendFeedbackWithoutFiles(t *testing.T) {
	s, cl := startFeedbackServer(t, http.StatusCreated)

	err := cl.SendFeedback(context.Background(), "", contentclient.Feedback{
		Text: "hi", Source: contentclient.FeedbackFromMainMenu,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.form.File) != 0 || s.auth != "" {
		t.Errorf("files %v, authorization %q: want none", s.form.File, s.auth)
	}
}

// A failure on the server's side is tried again.
func TestSendFeedbackRetries(t *testing.T) {
	s, cl := startFeedbackServer(t, http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusCreated)

	err := cl.SendFeedback(context.Background(), "", contentclient.Feedback{Text: "hi", Source: "main_menu"})
	if err != nil {
		t.Fatal(err)
	}
	if n := s.calls.Load(); n != 3 {
		t.Errorf("tried %d times, want 3", n)
	}
}

// Sending gives up after a few tries.
func TestSendFeedbackGivesUp(t *testing.T) {
	s, cl := startFeedbackServer(t, http.StatusBadGateway)

	err := cl.SendFeedback(context.Background(), "", contentclient.Feedback{Text: "hi", Source: "main_menu"})
	if err == nil {
		t.Fatal("sent, want an error")
	}
	if n := s.calls.Load(); n != 3 {
		t.Errorf("tried %d times, want 3", n)
	}
}

// What the server refuses is not tried again.
func TestSendFeedbackRefused(t *testing.T) {
	cases := map[int]error{
		http.StatusUnprocessableEntity: new(contentclient.InputError),
		http.StatusTooManyRequests:     contentclient.ErrTooManyRequests,
	}
	for status, want := range cases {
		s, cl := startFeedbackServer(t, status)

		err := cl.SendFeedback(context.Background(), "", contentclient.Feedback{Text: "hi", Source: "main_menu"})
		var inputErr *contentclient.InputError
		switch {
		case errors.As(want, &inputErr):
			if !errors.As(err, &inputErr) {
				t.Errorf("%d: error %v, want an *InputError", status, err)
			}
		case !errors.Is(err, want):
			t.Errorf("%d: error %v, want %v", status, err, want)
		}
		if n := s.calls.Load(); n != 1 {
			t.Errorf("%d: tried %d times, want once", status, n)
		}
	}
}

func formFile(t *testing.T, form *multipart.Form, name string) []byte {
	t.Helper()

	fhs := form.File[name]
	if len(fhs) != 1 {
		t.Fatalf("%d %s files, want 1", len(fhs), name)
	}
	f, err := fhs[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}

	return data
}
