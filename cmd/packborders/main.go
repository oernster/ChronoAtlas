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
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"chronoatlas/internal/infrastructure/borders"
	"chronoatlas/internal/infrastructure/sources"
)

const (
	target = "internal/infrastructure/borders/borders.bin"
	// patience is how long the largest source, 177 MB, may take.
	patience = 10 * time.Minute
	// largest is more than any source holds.
	largest = 1 << 28

	coasts = "https://raw.githubusercontent.com/nvkelso/natural-earth-vector/v5.1.2/geojson/"
)

// The sources: Cliopatria 0.2.2 and Natural Earth 5.1.2's land and lakes
// at 1:50 million.
var (
	states = source{"cliopatria.geojson", "https://raw.githubusercontent.com/Seshat-Global-History-Databank/cliopatria/04b4e06bb4cce4f4834a057efbd23d4453619256/cliopatria.geojson.zip",
		"b099e8dd5efb1e7572b3ad59f5b69e2229fcd1688a46aaaefcb45cd99eb6d8d9"}
	land = source{"land50.geojson", coasts + "ne_50m_land.geojson",
		"e874b27a51d146452be360cafb3cc50c86001074a67d534113e6534682f9826b"}
	lakes = source{"lakes50.geojson", coasts + "ne_50m_lakes.geojson",
		"d350b75978b26fe839b797c2c529b2fb8f47fb3983c03f4964e36d5df9378a52"}
)

// source is a file's name, where it is published and its SHA-256. One
// published in a zip archive is taken out of it.
type source struct{ name, address, sum string }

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
	var files []sources.File
	for _, s := range []source{states, land, lakes} {
		body, err := s.read(ctx, from)
		if err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
		files = append(files, sources.File{Name: s.name, Sum: s.sum, Body: body})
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

func (s source) read(ctx context.Context, from string) ([]byte, error) {
	if from != "" {
		return os.ReadFile(filepath.Join(from, s.name))
	}
	fmt.Println("downloading", s.address)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.address, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, largest))
	if err != nil || !strings.HasSuffix(s.address, ".zip") {
		return body, err
	}
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, err
	}
	f, err := archive.Open(s.name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, largest))
}
