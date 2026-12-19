package arena_test

import (
	"testing"

	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/client/tutorial"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestExpandTutorialKeys(t *testing.T) {
	move := ebiten.KeyM
	endTurn := ebiten.KeySpace
	kb := &config.Keybindings{Move: &move, EndTurn: &endTurn}

	tests := []struct {
		name string
		msg  string
		kb   *config.Keybindings
		want string
	}{
		{"no placeholders", "Plain text.", kb, "Plain text."},
		{"move", "Press {key:move} to move.", kb, "Press [M] to move."},
		{"end turn", "Press {key:end_turn}.", kb, "Press [Space]."},
		{"both", "{key:move} then {key:end_turn}", kb, "[M] then [Space]"},
		{"unbound", "Press {key:move}.", &config.Keybindings{}, "Press [None]."},
		{"keeps pic tags", "Look [@pic:a.png;1x1] {key:move}", kb, "Look [@pic:a.png;1x1] [M]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := arena.ExpandTutorialKeys(tt.msg, tt.kb); got != tt.want {
				t.Errorf("expandTutorialKeys(%q) = %q, want %q", tt.msg, got, tt.want)
			}
		})
	}
}

func TestShowTutorial(t *testing.T) {
	steps := []tutorial.Step{{Message: "Hi"}}
	lesson := tutorial.Chapter{ID: "lesson", Name: "Lesson", Steps: steps}
	briefing := tutorial.Chapter{ID: "briefing", Name: "Briefing", Steps: steps, Briefing: true}

	tests := []struct {
		name string
		conf config.Config
		ch   tutorial.Chapter
		want bool
	}{
		{"lesson, new", config.Config{}, lesson, true},
		{"lesson, tutorials skipped", config.Config{SkipTutorial: true}, lesson, false},
		{"lesson, done", config.Config{TutorialsCompleted: []string{"lesson"}}, lesson, false},
		{"briefing, not won", config.Config{}, briefing, true},
		{"briefing, tutorials skipped", config.Config{SkipTutorial: true}, briefing, true},
		{"briefing, won", config.Config{TutorialsCompleted: []string{"briefing"}}, briefing, false},
		{"no steps", config.Config{}, tutorial.Chapter{Name: "Empty", Briefing: true}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := arena.ShowTutorial(&tt.conf, tt.ch); got != tt.want {
				t.Errorf("showTutorial = %v, want %v", got, tt.want)
			}
		})
	}
}

// The objectives window retells the briefing: its steps' text, a paragraph
// each, without pictures or the objectives step.
func TestBriefingText(t *testing.T) {
	ch := tutorial.Chapter{
		Steps: []tutorial.Step{
			{Message: "Ambush! [@pic:shield.png]"},
			{Message: "Teach them."},
		},
		Objectives: []tutorial.Objective{{Text: "Kill all enemies"}},
	}
	if got, want := arena.BriefingText(ch), "Ambush!\n\nTeach them."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
