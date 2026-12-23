package crawler

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
)

func TestFogShaderCompiles(t *testing.T) {
	_, err := ebiten.NewShader([]byte(fogShader))
	if err != nil {
		t.Fatal(err)
	}
}

func TestLooksChangeSmoothly(t *testing.T) {
	s := &Screen{run: dungeon.NewRun(3, 1)}
	settle(&s.reveal, s.run)

	// Where cells meet they look the same, so no edge shows between them.
	at := map[[2]float64]look{}
	faded := 0
	for _, c := range levelCells(s.run.Level) {
		if s.reveal.alpha(c) == 0 {
			continue
		}
		vs, _ := s.appendLooks(nil, nil, c)
		_, round := s.looks(c)
		for i, k := range round {
			p := [2]float64{float64(vs[i+1].DstX), float64(vs[i+1].DstY)}
			if was, ok := at[p]; ok && was != k {
				t.Fatalf("corner %d of %v: %v, its neighbor has %v", i, c, k, was)
			}
			at[p] = k
			if k.alpha == 0 {
				faded++
			}
		}
	}
	if faded == 0 {
		t.Error("nothing fades into the fog")
	}
}

func TestGroundFadesOnlyTowardTheUnseen(t *testing.T) {
	a, b, c := ds.HexCoord{}, ds.HexCoord{Q: 1}, ds.HexCoord{Q: 2}
	run := dungeon.NewRun(1, 1)
	run.Level = &dungeon.Level{Floor: map[ds.HexCoord]bool{a: true, b: true, c: true}}
	s := &Screen{run: run}
	s.reveal.shown = map[ds.HexCoord]bool{a: true, b: true}

	_, round := s.looks(a)
	for i, k := range round {
		if k.alpha != 1 {
			t.Errorf("corner %d by a wall is %v opaque", i, k.alpha)
		}
	}
	// Corners 1 and 2 of b are those it shares with c.
	_, round = s.looks(b)
	for i, k := range round {
		want := 1.0
		if i == 1 || i == 2 {
			want = 0
		}
		if k.alpha != want {
			t.Errorf("corner %d of the last cell seen is %v opaque, want %v", i, k.alpha, want)
		}
	}
}
