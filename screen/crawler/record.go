package crawler

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
)

// Record is what the report of an adventure is made from: all there is to tell of it, and
// little enough to keep once it is over. It is written out by the names of its fields.
type Record struct {
	// Seed tells adventures apart: one gone on with after its end has the same.
	Seed  int64
	Ended time.Time // when it was over; for one going on, now
	Over  bool
	Won   bool // the party has left by the last stairs
	Lost  bool
	// Endless is whether the party went on below the last level, Levels being how many there
	// were to go through.
	Endless bool
	Levels  int
	Depth   int
	Place   string // the name of the level the party was on
	Rest    bool   // it was a place to rest, the one after level Depth
	Boss    string // the last of the dungeon
	Score   int
	Tally   dungeon.Tally
	Legs    []dungeon.Leg
	// Party are those who set out, and Heroes those there at the end.
	Party, Heroes []Face
	Turns         []Turn
}

// Face is all a Record keeps of a hero.
type Face struct{ Name, Portrait string }

// Turn is what became of a hero, and on which level.
type Turn struct {
	Face

	Fate  fate
	Depth int
}

// faces are the faces of heroes.
func faces(heroes []Hero) []Face {
	out := make([]Face, 0, len(heroes))
	for _, h := range heroes {
		out = append(out, Face{Name: h.Name, Portrait: h.Portrait})
	}

	return out
}

// hero is a Hero with nothing but the face.
func (f Face) hero() Hero { return Hero{Unit: party.Unit{Name: f.Name, Portrait: f.Portrait}} }

// record returns what there is to tell of the adventure so far.
func (s *Screen) record() *Record {
	boss, _ := dungeon.FoeByID(dungeon.BossOf(s.run.Seed, dungeon.MaxDepth))
	t := s.run.Tally()
	r := &Record{
		Seed: s.run.Seed, Ended: time.Now(),
		Over: s.over, Won: s.run.Won(), Lost: s.run.Lost(), Endless: s.run.Endless(),
		Levels: dungeon.MaxDepth, Depth: s.run.Depth(),
		Place: s.run.Level.Name(), Rest: s.run.Level.Rest, Boss: boss.Name,
		Score: t.Score(), Tally: t, Legs: s.run.Legs(),
		Party: faces(s.party), Heroes: faces(s.heroes),
	}
	for _, t := range s.allTurns() {
		r.Turns = append(r.Turns, Turn{Face: Face{Name: t.Name, Portrait: t.Portrait}, Fate: t.fate, Depth: t.depth})
	}

	return r
}

// RecordOfSave returns the Record of the adventure saved as data, as if it were given up now.
func RecordOfSave(data []byte) (*Record, error) {
	s, err := LoadScreen(data, func() int64 { return 0 })
	if err != nil {
		return nil, err
	}
	s.over = true

	return s.record(), nil
}

// Begun reports whether anything has come of the adventure: a battle, or a level passed.
func (r *Record) Begun() bool { return r.Tally.Battles > 0 || r.Tally.Passed > 0 }

// Outcome tells in a few words how the adventure ended.
func (r *Record) Outcome() string {
	at := fmt.Sprintf("level %d", r.Depth)
	how := "Turned back on "
	switch {
	case r.Won:
		return "Victory"
	case r.Lost:
		how = "Fell on "
	case r.Rest:
		how = "Turned back after "
	}
	if r.Endless {
		return "Victory, then " + lowerFirst(how) + at
	}

	return how + at
}

// lowerFirst writes str, of plain letters, with a small one first.
func lowerFirst(str string) string {
	if str == "" || str[0] < 'A' || str[0] > 'Z' {
		return str
	}

	return string(str[0]+'a'-'A') + str[1:]
}

// Lasted tells how long the adventure was.
func (r *Record) Lasted() string { return playTime(r.Tally.Time) }

// Points is the score as it is written.
func (r *Record) Points() string { return thousands(r.Score) }

const (
	// mostRecords is how many adventures are kept: the oldest go first, but for the
	// bestRecords with the highest score.
	mostRecords = 100
	bestRecords = 10
)

// AddRecord returns history, the last adventure first, with r in it: at the top, in place of
// what it had of the same adventure.
func AddRecord(history []Record, r *Record) []Record {
	kept := slices.DeleteFunc(slices.Clone(history), func(old Record) bool { return old.Seed == r.Seed })
	kept = slices.Insert(kept, 0, *r)

	for len(kept) > mostRecords {
		best := ByScore(kept)[:bestRecords]
		for i := len(kept) - 1; i >= 0; i-- {
			if !slices.ContainsFunc(best, func(b *Record) bool { return b.Seed == kept[i].Seed }) {
				kept = slices.Delete(kept, i, i+1)
				break
			}
		}
	}

	return kept
}

// ByScore returns the adventures of history, the best first, of those as good the first there.
func ByScore(history []Record) []*Record {
	return sorted(history, func(r *Record) int { return r.Score })
}

// ByTime returns the adventures of history, the longest first.
func ByTime(history []Record) []*Record {
	return sorted(history, func(r *Record) int { return int(r.Tally.Time) })
}

// ByDate returns the adventures of history, the last first.
func ByDate(history []Record) []*Record {
	return sorted(history, func(r *Record) int { return int(r.Ended.Unix()) })
}

// sorted returns the adventures of history, those with the most of what is measured first.
func sorted(history []Record, of func(r *Record) int) []*Record {
	out := make([]*Record, len(history))
	for i := range history {
		out[i] = &history[i]
	}
	slices.SortStableFunc(out, func(a, b *Record) int { return cmp.Compare(of(b), of(a)) })

	return out
}
