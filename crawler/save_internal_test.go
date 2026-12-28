package crawler

import (
	"encoding/json"
	"math/rand/v2"
	"reflect"
	"testing"
	"unsafe"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/game-server/ability"
)

// filler sets every field there is, those not exported too, to something of its own.
type filler struct {
	n int64
	// skip are the fields left as they are, by type and name.
	skip map[string]bool
}

func (f *filler) fill(t *testing.T, v reflect.Value) {
	t.Helper()
	f.n++
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int64:
		v.SetInt(f.n)
	case reflect.String:
		v.SetString("s" + string(rune('a'+f.n%26)))
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		f.fill(t, v.Elem())
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 2, 2))
		fallthrough
	case reflect.Array:
		for i := range v.Len() {
			f.fill(t, v.Index(i))
		}
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		for range 2 {
			key, elem := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
			f.fill(t, key)
			f.fill(t, elem)
			v.SetMapIndex(key, elem)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if f.skip[v.Type().Name()+"."+v.Type().Field(i).Name] {
				continue
			}
			at := v.Field(i)
			f.fill(t, reflect.NewAt(at.Type(), unsafe.Pointer(at.UnsafeAddr())).Elem()) //nolint:gosec // to set what is not exported
		}
	default:
		t.Fatalf("no way to fill a %s", v.Type())
	}
}

// A field added to a run and forgotten in the save makes this fail: add it to savedRun
// or, if it need not be saved, to skip.
func TestEveryFieldOfARunIsSaved(t *testing.T) {
	f := filler{skip: map[string]bool{
		"walker.path": true, "walker.step": true, // they stand where they were
		"thief.next": true, "thief.step": true, "thief.owed": true, // and so does he
		"mate.next": true, "mate.step": true,
		"stride.next": true, "stride.step": true, "stride.owed": true,
		"Run.visible": true,                     // seen anew
		"Run.talking": true, "Run.talkTo": true, // nobody is on the way
		"Run.opening": true, "Run.toOpen": true,
		"Run.ticks": true, "Run.journal": true, "Run.acting": true, // saved apart, see Resume
		"Run.unfought": true, // what is seen as the battle begins anew
	}}
	var r Run
	f.fill(t, reflect.ValueOf(&r).Elem())
	r.size = len(r.heroes)

	data, err := json.Marshal(r.saved()) //nolint:musttag // by the names of the fields
	if err != nil {
		t.Fatal(err)
	}
	var sv savedRun
	err = json.Unmarshal(data, &sv) //nolint:musttag // by the names of the fields
	if err != nil {
		t.Fatal(err)
	}
	got := reflect.ValueOf(sv.run()).Elem()
	for i := range got.NumField() {
		at, want := got.Field(i), reflect.ValueOf(&r).Elem().Field(i)
		read := func(v reflect.Value) any {
			return reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem().Interface() //nolint:gosec // to read what is not exported
		}
		if !reflect.DeepEqual(read(at), read(want)) {
			t.Errorf("%s is %+v, was %+v", got.Type().Field(i).Name, read(at), read(want))
		}
	}
}

func TestEveryFieldOfACompanionIsSaved(t *testing.T) {
	var f filler
	var c Companion
	f.fill(t, reflect.ValueOf(&c).Elem())
	c.gear = Equipment{}
	c.gear.Equip(ItemGladius)
	for i := range c.skills {
		c.skills[i].ID, c.skills[i].Level = heal, 3
	}
	data, err := json.Marshal(&c)
	if err != nil {
		t.Fatal(err)
	}
	var got Companion
	err = json.Unmarshal(data, &got)
	if err != nil || !reflect.DeepEqual(got, c) {
		t.Fatalf("%v: %+v, was %+v", err, got, c)
	}
}

// reload returns r written out and read back.
func reload(t *testing.T, r *Run) *Run {
	t.Helper()
	data, err := json.Marshal(r) //nolint:errchkjson // it writes itself out
	if err != nil {
		t.Fatal(err)
	}
	got := &Run{}
	err = json.Unmarshal(data, got)
	if err != nil {
		t.Fatal(err)
	}

	return got
}

// wander has r go somewhere it has seen, and win the battles it gets into. What it
// does depends on rng alone.
func wander(r *Run, rng *rand.Rand) {
	cells := r.field()
	r.WalkTo(cells[rng.IntN(len(cells))])
	for range 400 {
		if ticks(r, 6) == EventEncounter {
			b, _ := r.Battlefield()
			out := make([]HeroOutcome, len(b.Heroes))
			for i, c := range b.Heroes {
				p := r.Practice(i)
				p.Use(ability.BasicMeleeAttack)
				out[i] = HeroOutcome{HP: 1 + rng.IntN(5), Cell: c, Practice: p}
			}
			r.EndBattle(true, out)
		}
		if !r.Walking() {
			break
		}
	}
}

// An adventure goes on from the save just as it would have without it.
func TestAdventureGoesOnFromTheSave(t *testing.T) {
	t.Parallel()
	for seed := range int64(6) {
		r := NewRun(seed, 2)
		r.Strangers = 3
		r.Give(0, ItemGladius)
		r.Give(1, ItemLongbow)
		r.SetPersonality(0, SkillID(ability.AdventureFrenzy))
		rng := rand.New(rand.NewPCG(uint64(seed), 1)) //nolint:gosec // a test
		for depth := 1; depth <= MaxDepth; depth += 3 {
			r.enter(depth)
			for range 12 {
				wander(r, rng)
			}
			if r.Walking() {
				t.Fatal("the party is still on the way")
			}
			saved := reload(t, r)
			a, b := rand.New(rand.NewPCG(7, 7)), rand.New(rand.NewPCG(7, 7)) //nolint:gosec // a test
			for range 12 {
				wander(r, a)
				wander(saved, b)
			}
			x, _ := json.Marshal(r)     //nolint:errchkjson // as in reload
			y, _ := json.Marshal(saved) //nolint:errchkjson // as in reload
			if string(x) != string(y) || !reflect.DeepEqual(r.visible, saved.visible) {
				t.Fatalf("seed %d level %d goes on otherwise from the save", seed, depth)
			}
		}
	}
}

func TestSaveInTheMiddleOfAWalk(t *testing.T) {
	r := NewRun(3, PartySize)
	for i := range r.heroes { // passing through each other
		r.heroes[i] = walker{cell: r.Level.Start, path: []ds.HexCoord{r.Level.Start}, step: 5}
	}
	got := reload(t, r)
	for range 100 {
		ticks(got, 6)
	}
	at := map[ds.HexCoord]bool{}
	for i := range got.Heroes() {
		at[got.Hero(i)] = true
	}
	if len(at) != PartySize || got.Walking() {
		t.Errorf("the heroes stand on %v", at)
	}
}

func TestBadSavesAreRefused(t *testing.T) {
	r := NewRun(3, 1)
	r.Give(0, ItemGladius)
	good, err := json.Marshal(r) //nolint:errchkjson // it writes itself out
	if err != nil {
		t.Fatal(err)
	}
	for name, spoil := range map[string]func(sv *savedRun){
		"no heroes":    func(sv *savedRun) { sv.Heroes = nil },
		"no level":     func(sv *savedRun) { sv.Level = savedLevel{} },
		"in a wall":    func(sv *savedRun) { sv.Heroes[0].Cell = ds.HexCoord{Q: -500} },
		"unknown item": func(sv *savedRun) { sv.Bag = []ItemID{"teapot"} },
		"unknown gear": func(sv *savedRun) { sv.Heroes[0].Gear[0] = "teapot" },
		"unknown foe": func(sv *savedRun) {
			sv.Packs = append(sv.Packs, savedPack{Pack: Pack{Enemies: []Enemy{{Foe: "teapot"}}}})
		},
		"unknown skill":      func(sv *savedRun) { sv.Heroes[0].Skills = []savedSkill{{ID: "teapot", Level: 1}} },
		"fighting nobody":    func(sv *savedRun) { sv.Fighting, sv.Facing = true, -1 },
		"facing no pack":     func(sv *savedRun) { sv.Facing = 99 },
		"a room with no way": func(sv *savedRun) { sv.Level.Hideout = &savedHideout{} },
	} {
		var sv savedRun
		err := json.Unmarshal(good, &sv) //nolint:musttag // by the names of the fields
		if err != nil {
			t.Fatal(err)
		}
		spoil(&sv)
		data, err := json.Marshal(sv) //nolint:musttag // by the names of the fields
		if err != nil {
			t.Fatal(err)
		}
		if json.Unmarshal(data, &Run{}) == nil {
			t.Errorf("%s: goes on", name)
		}
	}
	if json.Unmarshal(good[:len(good)/2], &Run{}) == nil || json.Unmarshal([]byte("{}"), &Run{}) == nil {
		t.Error("half a save goes on")
	}
}

func BenchmarkSave(b *testing.B) {
	r := NewRun(3, PartySize)
	r.enter(MaxDepth)
	for c := range r.Level.Floor {
		r.seen[c] = true
	}
	n := 0
	for b.Loop() {
		data, _ := json.Marshal(r) //nolint:errchkjson // it writes itself out
		n = len(data)
	}
	b.ReportMetric(float64(n), "bytes")
}
