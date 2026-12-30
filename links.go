package game

import (
	"image/color"
	"log"

	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ui"
	"golang.org/x/image/colornames"
)

var links = map[string]string{
	"source":          "https://github.com/goplease-game",
	"source-client":   "https://github.com/goplease-game/client",
	"source-server":   "https://github.com/goplease-game/game-server",
	"golang":          "https://go.dev",
	"ebitengine":      "https://ebitengine.org",
	"ebitenui":        "https://github.com/ebitenui/ebitenui",
	"postgresql":      "https://www.postgresql.org",
	"author":          "https://ognev.dev",
	"freesound":       "https://freesound.org",
	"game-icons":      "https://game-icons.net",
	"music-credits":   "https://github.com/goplease-game/client/blob/main/asset/data/music/CREDITS.txt",
	"sfx-credits":     "https://github.com/goplease-game/client/blob/main/asset/data/sfx/CREDITS.txt",
	"credits":         "https://github.com/goplease-game/client/blob/main/asset/data/CREDITS.MD",
	"discord":         "https://discord.gg/8KPNMrFT9v",
	"latest-releases": "https://github.com/goplease-game/client/releases/latest",
}

// LinkURL returns the address of the link by given key; "" if there is none.
func LinkURL(key string) string { return links[key] }

// OpenLink opens the link by given key.
func OpenLink(key string) error {
	url, ok := links[key]
	if !ok {
		log.Println("No link found for key:", key)
	}

	return OpenURL(url)
}

// The colours of text links, for things drawn to look like one.
var (
	LinkColor      = ui.RGBFromHex("#00a8e8")
	LinkHoverColor = colornames.Gold
)

// SetLinksTheme applies a custom theme to the widget with colors for text links.
func SetLinksTheme(w *widget.Widget) { SetLinksColors(w, LinkColor, LinkHoverColor) }

// SetLinksColors is SetLinksTheme with colors of the caller's own: a text takes those of its
// links from the theme.
func SetLinksColors(w *widget.Widget, idle, hover color.Color) {
	th := themes.GetBasicLightTheme()
	th.TextTheme.LinkColor = &widget.TextLinkColor{
		Idle:  idle,
		Hover: hover,
	}

	w.SetTheme(th)
}
