// Package main ...
package main

import (
	"image"
	"log"

	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/config"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/screen"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/updater"
	"github.com/goplease-game/client/user"
	"github.com/goplease-game/client/ws"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	updater.Cleanup()
	conf := config.Get()
	// A new version is offered once in a dialog, then in the main menu footer.
	updater.Start(game.Version)

	ebiten.SetWindowSize(game.FitWindow(conf.StartWindowSize()))
	ebiten.SetWindowTitle("go, please")

	ebiten.SetWindowIcon([]image.Image{asset.Image("window-icon.png")})
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if w := conf.Window; w != nil && w.Maximized {
		ebiten.MaximizeWindow()
	}

	if conf.Fullscreen {
		ebiten.SetFullscreen(true)
	}

	sfx.SetVolume(conf.SoundVolume.General)
	sfx.SetMusicVolume(conf.SoundVolume.Music)
	sfx.SetEffectsVolume(conf.SoundVolume.Effects)

	contentCl := contentclient.New()
	usr := user.Load(contentCl)
	serverCl := ws.NewClientProvider(usr.GameTicket)

	ctx := &game.Context{
		Server:  serverCl,
		Content: contentCl,
		User:    usr,
	}

	err := ebiten.RunGame(game.New(screen.NewMainScreen(ctx)))
	// An update the player put off is installed now, to run next time.
	updater.InstallOnExit()
	if err != nil {
		log.Fatal(err)
	}
}
