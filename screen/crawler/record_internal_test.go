package crawler

import (
	"encoding/json"
	"reflect"
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
)

// What is kept of an adventure tells the same once it is read back.
func TestRecordIsReadAsItWas(t *testing.T) {
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	s.tell(adventurer("Grit", 1), fateFell)
	s.run.CountFight(dungeon.Fight{Dealt: 7})
	var kept []*Record
	s.OnRecord = func(r *Record) { kept = append(kept, r) }
	won(t, s)
	if len(kept) != 1 || !kept[0].Over || !kept[0].Won || kept[0].Outcome() != "Victory" {
		t.Fatalf("%d are kept: %+v", len(kept), kept)
	}
	data, err := json.Marshal(kept[0]) //nolint:musttag // by the names of the fields
	if err != nil {
		t.Fatal(err)
	}
	var got Record
	err = json.Unmarshal(data, &got) //nolint:musttag // by the names of the fields
	if err != nil {
		t.Fatal(err)
	}
	if !got.Ended.Equal(kept[0].Ended) {
		t.Error("the end is another")
	}
	got.Ended = kept[0].Ended
	if !reflect.DeepEqual(&got, kept[0]) {
		t.Errorf("%+v\nwas\n%+v", got, *kept[0])
	}
	if got.headline() != s.record().headline() || got.Report() == nil {
		t.Error("its report is another")
	}

	// Gone on with below, it is the same adventure.
	s.stay()
	s.finish()
	if len(kept) != 2 {
		t.Fatalf("%d are kept", len(kept))
	}
	history := AddRecord(AddRecord(nil, kept[0]), kept[1])
	if len(history) != 1 || history[0].Outcome() != "Victory, then turned back on level 11" {
		t.Errorf("the history is %+v", history)
	}
}

func TestOnlyAnAdventureBegunIsKept(t *testing.T) {
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	s.OnRecord = func(*Record) { t.Error("one left at once is kept") }
	s.finish()
}

func TestHistoryHasTheLastFirst(t *testing.T) {
	var history []Record
	for i := range mostRecords + 5 {
		history = AddRecord(history, &Record{Seed: int64(i)})
	}
	if len(history) != mostRecords || history[0].Seed != mostRecords+4 {
		t.Fatalf("%d are kept, the first %d", len(history), history[0].Seed)
	}
	history = AddRecord(history, &Record{Seed: 50, Score: 1})
	if len(history) != mostRecords || history[0].Seed != 50 || history[0].Score != 1 {
		t.Error("one gone on with is not in place of itself")
	}
}

func TestTheBestAreKept(t *testing.T) {
	var history []Record
	for i := range 3 * mostRecords {
		r := Record{Seed: int64(i), Score: i % 7}
		if i < bestRecords+2 {
			r.Score = 100 + i
		}
		history = AddRecord(history, &r)
	}
	if len(history) != mostRecords {
		t.Fatalf("%d are kept", len(history))
	}
	best := ByScore(history)
	for i := range bestRecords {
		if best[i].Seed != int64(bestRecords+1-i) {
			t.Errorf("the best but %d is %d", i, best[i].Seed)
		}
	}
	if best[bestRecords].Score >= 100 {
		t.Error("more of the best are kept than told")
	}
	if history[0].Seed != 3*mostRecords-1 {
		t.Error("the last is not the first")
	}
}

// An adventure left for a new one is told of as it was saved.
func TestRecordOfASave(t *testing.T) {
	var k saver
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	k.on(s)
	s.save()
	r, err := RecordOfSave(k.data)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Over || r.Seed != s.run.Seed || r.Outcome() != "Turned back on level 1" || r.Heroes[0].Name != "Bas" {
		t.Errorf("%+v", r)
	}
	if _, err = RecordOfSave([]byte("{}")); err == nil {
		t.Error("nothing is told of")
	}
}
