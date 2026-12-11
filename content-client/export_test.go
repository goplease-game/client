package contentclient

import "time"

// SetFeedbackRetryWaits sets the waits between tries to send feedback, for
// a test; restore sets them back.
func SetFeedbackRetryWaits(waits ...time.Duration) (restore func()) {
	prev := feedbackRetryWaits
	feedbackRetryWaits = waits

	return func() { feedbackRetryWaits = prev }
}

// SystemName is the system feedback says the client runs on.
func SystemName() string { return systemName() }
