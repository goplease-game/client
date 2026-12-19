package scenario

import (
	"github.com/goplease-game/game-server/party"
)

// Endless is the endless run played offline, on the server built into the
// client: the player's party against the bot's, whose dead come back
// stronger, and more of them join over time. Its score counts on no
// leaderboard; an online run, on the game server, does.
const Endless ID = "endless"

func init() {
	addScenario(Endless, endless)
}

// endless builds an endless run: a regular match against the bot, made
// endless by the arena (see server.Arena.EnableEndless).
func endless(p1 party.Party) *Scenario {
	s := NewSimpleScenario(p1)
	s.Title = "Endless"
	s.Description = "Hold out against the bot for as long as you can: its dead come back stronger."
	s.Endless = true

	return s
}
