package tutorial_test

import (
	"slices"
	"testing"

	"github.com/goplease-game/client/tutorial"
)

// A scenario's briefing is not a tutorial, so its skip button says so.
func TestSkipLabel(t *testing.T) {
	if got := (tutorial.Chapter{}).SkipLabel(); got != "Skip tutorial" {
		t.Errorf("lesson: %q, want %q", got, "Skip tutorial")
	}
	if got := (tutorial.Chapter{Briefing: true}).SkipLabel(); got != "Skip" {
		t.Errorf("briefing: %q, want %q", got, "Skip")
	}
}

// A chapter with objectives ends with a step that lists them; one without
// is left as it is.
func TestAllStepsEndWithObjectives(t *testing.T) {
	intro := tutorial.Step{Message: "Ambush!", Anchor: tutorial.AnchorBottomCenter}
	ch := tutorial.Chapter{Steps: []tutorial.Step{intro}, Objectives: []tutorial.Objective{{Text: "Kill all enemies"}, {Text: "Survive", FailedBy: tutorial.LossHeroDied}}}

	steps := ch.AllSteps()
	if len(steps) != 2 {
		t.Fatalf("%d steps, want 2", len(steps))
	}
	last := steps[1]
	if last.Title != tutorial.ObjectivesTitle {
		t.Errorf("last step's title is %q, want %q", last.Title, tutorial.ObjectivesTitle)
	}
	if !slices.Equal(last.Objectives, ch.Objectives) {
		t.Errorf("last step lists %v, want %v", last.Objectives, ch.Objectives)
	}
	if last.Anchor != intro.Anchor {
		t.Errorf("last step moved the panel to %v, want %v", last.Anchor, intro.Anchor)
	}
	if len(ch.Steps) != 1 {
		t.Errorf("the chapter's own steps changed: %d", len(ch.Steps))
	}

	if got := (tutorial.Chapter{Steps: []tutorial.Step{intro}}).AllSteps(); len(got) != 1 {
		t.Errorf("a chapter without objectives got %d steps, want 1", len(got))
	}
}

// At the end a win meets every objective; a loss fails only those it
// breaks, and a surrender breaks none.
func TestObjectiveStates(t *testing.T) {
	objectives := []tutorial.Objective{
		{Text: "Kill all enemies"},
		{Text: "All of your party must survive", FailedBy: tutorial.LossHeroDied},
	}
	const (
		pending = tutorial.ObjectivePending
		met     = tutorial.ObjectiveMet
		failed  = tutorial.ObjectiveFailed
	)

	for _, tc := range []struct {
		name string
		won  bool
		loss tutorial.Loss
		want []tutorial.ObjectiveState
	}{
		{"won", true, tutorial.LossNone, []tutorial.ObjectiveState{met, met}},
		{"a hero died", false, tutorial.LossHeroDied, []tutorial.ObjectiveState{pending, failed}},
		{"surrendered", false, tutorial.LossNone, []tutorial.ObjectiveState{pending, pending}},
	} {
		got := tutorial.ObjectiveStates(objectives, tc.won, tc.loss)
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}
