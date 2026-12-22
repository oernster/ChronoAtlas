// Command chronoatlas is the composition root: it builds every adapter, hands
// them to the run loop and owns nothing else.
package main

import (
	"context"
	"image"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/infrastructure/shelf"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"chronoatlas"
	"chronoatlas/internal/application"
	"chronoatlas/internal/infrastructure/borders"
	"chronoatlas/internal/ui/app"
	"chronoatlas/internal/ui/layout"
	"chronoatlas/internal/ui/paint"
)

const (
	appName   = "chronoatlas"
	stateFile = "state.json"
	// stateFormat versions the state file.
	stateFormat = 1
)

func main() {
	os.Exit(run())
}

func run() int {
	// The window keeps the portrait size, the panel's own shape (FR-034).
	session, ok := launch.Start(appName, chronoatlas.Version, image.Pt(layout.Portrait.Width, layout.Portrait.Height))
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log

	// From here only what is built into the binary can end the run.
	info, err := screens.NewInfo(screens.Files{
		Manifest: chronoatlas.Manifest, Logo: chronoatlas.Logo, Subtitle: application.Subtitle, Version: chronoatlas.Version,
		Licence: chronoatlas.Licence, Address: chronoatlas.LicenceAddress, Credits: paint.Credits,
	})
	if err != nil {
		log.Printf("about: %v", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	atlas, err := borders.Load()
	if err != nil {
		log.Printf("borders: %v", err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	app.New(app.Deps{
		Desk:  application.Open(atlas, statefile.New[application.State](filepath.Join(session.Config, stateFile), stateFormat), log),
		Stock: shelf.Open(session.Cache, chronoatlas.Agent(), log),
		Has:   paint.Has(fonts),
		Log:   log,
		Painters: app.Painters{
			Landscape: paint.New(layout.Landscape, fonts, info.About, atlas),
			Portrait:  paint.New(layout.Portrait, fonts, info.About, atlas),
		},
		Screen: session.Screen,
		After:  time.After,
		Awake:  awake.New(appName, log).Hold,
		Info:   info,
	}).Run(ctx)
	return 0
}
