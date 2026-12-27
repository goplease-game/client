package crawler

// Stay has the party that has won go on below the last level, as deep as it can: the way out
// is behind it. It reports whether it did.
func (r *Run) Stay() bool {
	defer r.act(DoStay)()
	if !r.won {
		return false
	}
	r.won = false
	r.tally.Survivors = r.size // whatever becomes of them below
	r.descend()

	return true
}

// Endless reports whether the party has gone on below the last level.
func (r *Run) Endless() bool { return r.Level.Depth > MaxDepth }
