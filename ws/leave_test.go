package ws

import (
	"sync"
	"testing"
	"time"

	"github.com/goplease-game/client/ds"
)

// fakeLeaveClient is a Client whose connection status and answers the
// test sets.
type fakeLeaveClient struct {
	mu           sync.Mutex
	status       ConnStatus
	sent         []OutMessage
	disconnected bool
	inbox        chan InMessage
}

func newFakeLeaveClient(status ConnStatus) *fakeLeaveClient {
	return &fakeLeaveClient{status: status, inbox: make(chan InMessage, 1)}
}

func (f *fakeLeaveClient) Inbox() <-chan InMessage { return f.inbox }
func (f *fakeLeaveClient) GuestWarning() string    { return "" }
func (f *fakeLeaveClient) Connect(string)          {}

func (f *fakeLeaveClient) Status() ConnStatus {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status
}

func (f *fakeLeaveClient) Send(v OutMessage) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, v)
}

func (f *fakeLeaveClient) Disconnect() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.disconnected = true
}

// runLeave runs leaveMatch on c and fails the test if it does not return
// within a second.
func runLeave(t *testing.T, c *fakeLeaveClient, timeout time.Duration) {
	t.Helper()

	done := make(chan struct{})
	go func() {
		leaveMatch(c, "tok", timeout)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("leaveMatch did not return")
	}
	if !c.disconnected {
		t.Fatal("leaveMatch did not disconnect")
	}
}

func TestLeaveMatchSendsAbandon(t *testing.T) {
	c := newFakeLeaveClient(StatusConnected)
	c.inbox <- InMessage{Action: YouLose}

	runLeave(t, c, time.Minute)

	if len(c.sent) != 1 || c.sent[0].Action != RejoinMatchAction {
		t.Fatalf("sent %+v, want one rejoin_match", c.sent)
	}
	want := ds.RejoinMatchPayload{Token: "tok", Abandon: true}
	if c.sent[0].Data != want {
		t.Fatalf("sent %+v, want %+v", c.sent[0].Data, want)
	}
}

func TestLeaveMatchGivesUpWithoutServer(t *testing.T) {
	runLeave(t, newFakeLeaveClient(StatusError), time.Minute)
}

func TestLeaveMatchGivesUpOnTimeout(t *testing.T) {
	runLeave(t, newFakeLeaveClient(StatusConnecting), 50*time.Millisecond) //nolint:mnd
}
