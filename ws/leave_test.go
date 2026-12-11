package ws_test

import (
	"sync"
	"testing"
	"time"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ws"
)

// fakeLeaveClient is a Client whose connection status and answers the
// test sets.
type fakeLeaveClient struct {
	mu           sync.Mutex
	status       ws.ConnStatus
	sent         []ws.OutMessage
	disconnected bool
	inbox        chan ws.InMessage
}

func newFakeLeaveClient(status ws.ConnStatus) *fakeLeaveClient {
	return &fakeLeaveClient{status: status, inbox: make(chan ws.InMessage, 1)}
}

func (f *fakeLeaveClient) Inbox() <-chan ws.InMessage { return f.inbox }
func (f *fakeLeaveClient) GuestWarning() string       { return "" }
func (f *fakeLeaveClient) Connect(string)             {}

func (f *fakeLeaveClient) Status() ws.ConnStatus {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status
}

func (f *fakeLeaveClient) Send(v ws.OutMessage) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, v)
}

func (f *fakeLeaveClient) Disconnect() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.disconnected = true
}

// runLeave runs LeaveMatchWithin on c and fails the test if it does not return
// within a second.
func runLeave(t *testing.T, c *fakeLeaveClient, timeout time.Duration) {
	t.Helper()

	done := make(chan struct{})
	go func() {
		ws.LeaveMatchWithin(c, "tok", timeout)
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
	c := newFakeLeaveClient(ws.StatusConnected)
	c.inbox <- ws.InMessage{Action: ws.YouLose}

	runLeave(t, c, time.Minute)

	if len(c.sent) != 1 || c.sent[0].Action != ws.RejoinMatchAction {
		t.Fatalf("sent %+v, want one rejoin_match", c.sent)
	}
	want := ds.RejoinMatchPayload{Token: "tok", Abandon: true}
	if c.sent[0].Data != want {
		t.Fatalf("sent %+v, want %+v", c.sent[0].Data, want)
	}
}

func TestLeaveMatchGivesUpWithoutServer(t *testing.T) {
	runLeave(t, newFakeLeaveClient(ws.StatusError), time.Minute)
}

func TestLeaveMatchGivesUpOnTimeout(t *testing.T) {
	runLeave(t, newFakeLeaveClient(ws.StatusConnecting), 50*time.Millisecond) //nolint:mnd
}
