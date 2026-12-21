package screen

import (
	"time"

	game "github.com/goplease-game/client"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/screen/crawler"
	"github.com/goplease-game/game-server/party"
)

// NewCrawlerScreen starts a dungeon crawl adventure with the first heroes
// of the default party. Leaving it goes back to the main menu.
func NewCrawlerScreen(ctx *game.Context) game.Screen {
	var portraits []string
	for _, u := range party.Default().Units {
		if len(portraits) == dungeon.PartySize {
			break
		}
		portraits = append(portraits, u.Portrait)
	}

	s := crawler.NewScreen(portraits, func() int64 { return time.Now().UnixNano() })
	s.OnExit = func() game.Screen {
		return NewMainScreen(ctx)
	}

	return s
}
