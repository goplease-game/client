package screen

import "testing"

func TestEveryPresetHasAStory(t *testing.T) {
	presets := adventurePresets()
	for _, u := range presets {
		if heroStories[u.Name] == "" {
			t.Errorf("%s has no story", u.Name)
		}
	}
	if len(heroStories) != len(presets) {
		t.Errorf("%d stories for %d heroes", len(heroStories), len(presets))
	}
}

func TestHeroPickFitsTheSmallestScreen(t *testing.T) {
	s := NewHeroPickScreen(nil, &MainScreen{})
	if w, h := s.ui.Container.PreferredSize(); w > 1000 || h > 750 {
		t.Errorf("the screen is %d by %d", w, h)
	}
}
