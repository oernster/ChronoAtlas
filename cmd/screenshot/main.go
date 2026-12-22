// Command screenshot draws the atlas's screens on a computer, for the pictures
// in the README and on the project site:
//
//	go run ./cmd/screenshot -out docs
//
// The folder must exist.
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"remarkablepro-common/ui/screens"

	"chronoatlas"
	"chronoatlas/internal/infrastructure/borders"
	"chronoatlas/internal/ui/shot"
)

func main() {
	out := flag.String("out", ".", "the folder the pictures are written to")
	flag.Parse()
	if err := run(*out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(out string) error {
	about, err := screens.NewAbout(chronoatlas.Manifest, chronoatlas.Logo)
	if err != nil {
		return fmt.Errorf("about: %w", err)
	}
	atlas, err := borders.Load()
	if err != nil {
		return err
	}
	shots, err := shot.Draw(atlas, about, log.Default())
	if err != nil {
		return err
	}
	for _, sh := range shots {
		if err := save(filepath.Join(out, sh.Name), sh); err != nil {
			return err
		}
	}
	return nil
}

func save(path string, sh shot.Shot) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, sh.Image); err != nil {
		f.Close()
		return err
	}
	fmt.Println("wrote", path)
	return f.Close()
}
