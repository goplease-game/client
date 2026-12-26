package crawler

import (
	"reflect"
	"testing"
	"time"
)

func TestLegsTellTheLevelsApart(t *testing.T) {
	r := NewRun(1, 2)
	first := r.Level.Name()
	r.CountFight(Fight{Taken: 5, Time: time.Minute})
	r.AddCoins(100)
	r.enter(3)
	r.CountFight(Fight{Taken: 7})
	r.descend()
	r.pay(30)

	legs := r.Legs()
	if len(legs) != 3 {
		t.Fatalf("%d legs", len(legs))
	}
	a, b, c := legs[0], legs[1], legs[2]
	if a.Depth != 1 || a.Rest || a.Name != first || a.Tally.Taken != 5 || a.Tally.Time != time.Minute || a.Tally.Coins != 100 {
		t.Errorf("the first: %+v", a)
	}
	if b.Depth != 3 || b.Rest || b.Tally.Taken != 7 || b.Tally.Coins != 0 || b.Tally.Visited != 1 || b.Tally.Foes == 0 {
		t.Errorf("the second: %+v", b)
	}
	if c.Depth != 3 || !c.Rest || c.Name != restName || c.Tally.CoinsSpent != 30 || c.Tally.Coins != -30 || c.Tally.Visited != 0 {
		t.Errorf("the rest: %+v", c)
	}
	if again := r.Legs(); !reflect.DeepEqual(legs, again) {
		t.Error("asked again, the legs are others")
	}
}

// The legs together come to all of the adventure: no number is left out of them.
func TestLegsAddUp(t *testing.T) {
	var whole, half Tally
	n := 0
	var fill func(v, h reflect.Value)
	fill = func(v, h reflect.Value) {
		for i := range v.NumField() {
			switch f := v.Field(i); f.Kind() { //nolint:exhaustive // all there are
			case reflect.Struct:
				fill(f, h.Field(i))
			case reflect.Map:
			default:
				if v.Type().Field(i).Name == "Survivors" {
					continue
				}
				n++
				f.SetInt(int64(10 * n))
				h.Field(i).SetInt(int64(4 * n))
			}
		}
	}
	fill(reflect.ValueOf(&whole).Elem(), reflect.ValueOf(&half).Elem())
	whole.Slain, half.Slain = map[FoeID]int{FoeWerewolf: 5, FoeHydra: 2}, map[FoeID]int{FoeWerewolf: 3, FoeHydra: 2}

	rest := whole.since(half)
	k := 0
	var check func(v reflect.Value)
	check = func(v reflect.Value) {
		for i := range v.NumField() {
			switch f := v.Field(i); f.Kind() { //nolint:exhaustive // all there are
			case reflect.Struct:
				check(f)
			case reflect.Map:
			default:
				if v.Type().Field(i).Name == "Survivors" {
					continue
				}
				if k++; f.Int() != int64(6*k) {
					t.Errorf("%s is %d, want %d", v.Type().Field(i).Name, f.Int(), 6*k)
				}
			}
		}
	}
	check(reflect.ValueOf(rest))
	if !reflect.DeepEqual(rest.Slain, map[FoeID]int{FoeWerewolf: 2}) {
		t.Errorf("slain: %v", rest.Slain)
	}
}

func TestHasRest(t *testing.T) {
	for depth := 1; depth <= MaxDepth; depth++ {
		at, ok := restAfter(depth, depth+1)
		if want := ok && at == depth && depth < MaxDepth; HasRest(depth, MaxDepth) != want {
			t.Errorf("after level %d: %v", depth, !want)
		}
	}
}
