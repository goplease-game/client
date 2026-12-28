package crawler

// What an adventure scores for. There is only so much of each in a dungeon: what
// can be had without end, such as damage dealt or healed, scores nothing.
const (
	scorePassed   = 500 // a level passed
	scoreCleared  = 300 // a level cleared
	scoreSurvivor = 500 // a hero who made it out
	scoreHideout  = 250 // a secret room found
	scoreDoor     = 100 // a locked door opened
	scoreChest    = 50  // a chest opened
	scoreFoe      = 10  // a foe slain
	// goldPerPoint is how many coins found score a point. Spending them costs none.
	goldPerPoint = 10
)

// Score returns what the adventure is worth in one number.
func (t *Tally) Score() int {
	return t.Passed*scorePassed + t.Cleared*scoreCleared + t.Survivors*scoreSurvivor +
		t.HideoutsFound*scoreHideout + t.DoorsOpened*scoreDoor + t.ChestsOpened*scoreChest +
		t.SlainAll()*scoreFoe + t.CoinsFound/goldPerPoint
}
