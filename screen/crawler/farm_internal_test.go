package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
)

// Every case is told by all of the farm, with an answer to each verdict from one who may give it.
func TestFarmTales(t *testing.T) {
	for what, tale := range farmTales {
		judged := what.Judgements()
		if len(tale.verdicts) != len(judged) {
			t.Fatalf("case %d has %d verdicts, not %d", what, len(tale.verdicts), len(judged))
		}
		for i, line := range tale.says {
			if line == "" {
				t.Errorf("case %d: the %s says nothing", what, dungeon.Farm[i].ID)
			}
		}
		for n, v := range tale.verdicts {
			if _, ok := dungeon.FoeByID(v.who); !ok || v.say == "" || v.answer == "" {
				t.Errorf("case %d, verdict %d is not answered: %+v", what, n, v)
			}
			if j := judged[n]; j.Joins != "" && v.who != j.Joins {
				t.Errorf("case %d: the %s joins, but the %s answers", what, j.Joins, v.who)
			}
		}
	}
	if len(farmTales) != 5 {
		t.Errorf("%d cases are told", len(farmTales))
	}
}
