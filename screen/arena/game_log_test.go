package arena_test

import (
	"strings"
	"testing"

	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/client/ui"
)

// In the game log the bot's name, and only the bot's, has the bot icon.
func TestGameLogMarksBot(t *testing.T) {
	const line = `<player id="me">Ann</player> hits <player id="bot">Richard</player>`
	robot := ui.InlineIcon(asset.IconSpider)

	got := arena.PlayerLogText("me", true, line)
	if !strings.Contains(got, robot+" Richard") {
		t.Errorf("bot name without the icon: %q", got)
	}
	if strings.Count(got, robot) != 1 {
		t.Errorf("icon not only on the bot: %q", got)
	}

	got = arena.PlayerLogText("me", false, line)
	if strings.Contains(got, robot) {
		t.Errorf("person marked as a bot: %q", got)
	}
}
