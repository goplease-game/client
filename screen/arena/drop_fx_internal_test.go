package arena

import "testing"

// An effect with nothing to do when it ends, such as the landing dust,
// finishes and goes away.
func TestFxWithoutOnDoneFinishes(t *testing.T) {
	s := &Screen{activeFxAnims: []*ActiveFxAnim{{programFx: fxDropDust, programDuration: dropDustFrames}}}

	for range dropDustFrames + 1 {
		s.updateFxAnims()
	}
	if len(s.activeFxAnims) != 0 {
		t.Errorf("%d effect(s) still playing, want none", len(s.activeFxAnims))
	}
}
