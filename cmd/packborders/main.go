// Command packborders makes the borders built into the atlas from the
// published sources, which it downloads or reads from a folder holding them
// already. Each must have the SHA-256 written here, so the atlas is only ever
// made from the versions it names (REQUIREMENTS.md C-7):
//
//	go run ./cmd/packborders
//	go run ./cmd/packborders -from C:\somewhere
//
// It writes internal/infrastructure/borders/borders.bin and says what is in it.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/rings"

	"inkepoch/internal/infrastructure/borders"
	"inkepoch/internal/infrastructure/sources"
)

const (
	target = "internal/infrastructure/borders/borders.bin"
	// patience is how long the largest source, 177 MB, may take.
	patience = 10 * time.Minute

	coasts = "https://raw.githubusercontent.com/nvkelso/natural-earth-vector/v5.1.2/geojson/"
)

// The sources: Cliopatria 0.2.2 and Natural Earth 5.1.2's land and lakes
// at 1:50 million.
var (
	states = pinned.Source{Name: "cliopatria.geojson", Address: "https://raw.githubusercontent.com/Seshat-Global-History-Databank/cliopatria/04b4e06bb4cce4f4834a057efbd23d4453619256/cliopatria.geojson.zip",
		Sum: "b099e8dd5efb1e7572b3ad59f5b69e2229fcd1688a46aaaefcb45cd99eb6d8d9"}
	land = pinned.Source{Name: "land50.geojson", Address: coasts + "ne_50m_land.geojson",
		Sum: "e874b27a51d146452be360cafb3cc50c86001074a67d534113e6534682f9826b"}
	lakes = pinned.Source{Name: "lakes50.geojson", Address: coasts + "ne_50m_lakes.geojson",
		Sum: "d350b75978b26fe839b797c2c529b2fb8f47fb3983c03f4964e36d5df9378a52"}
)

func main() {
	from := flag.String("from", "", "the folder holding the sources; they are downloaded when none is named")
	flag.Parse()
	if err := run(*from); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(from string) error {
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	var files []rings.File
	for _, s := range []pinned.Source{states, land, lakes} {
		if from == "" {
			fmt.Println("downloading", s.Address)
		}
		body, err := s.Read(ctx, from)
		if err != nil {
			return err
		}
		files = append(files, rings.File{Name: s.Name, Sum: s.Sum, Body: body})
	}
	data, lost, err := sources.Make(files[0], files[1], files[2])
	if err != nil {
		return err
	}
	raw, err := borders.Encode(data)
	if err != nil {
		return err
	}
	for _, l := range lost {
		fmt.Println("too small for the grid:", l)
	}
	pairs := sources.Neighbours(data)
	fmt.Printf("%d records of %d states, %d rings, %d of %d pairs of neighbours share a colour, %d bytes\n",
		len(data.Records), len(data.States), len(data.Rings), sources.Clashes(data, pairs), len(pairs), len(raw))
	return os.WriteFile(target, raw, 0o644)
}
