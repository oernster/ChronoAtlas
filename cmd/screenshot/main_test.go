package main

import (
	"strings"
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/screens"

	"chronoatlas"
	"chronoatlas/internal/infrastructure/borders"
	"chronoatlas/internal/ui/shot"
)

// Every screen in both layouts over the real borders, each inspected against
// its mock-up before it was kept (FR-001 to FR-006, FR-011, FR-024).
func TestTheScreensMatchTheirGoldens(t *testing.T) {
	about, err := screens.NewAbout(chronoatlas.Manifest, chronoatlas.Logo)
	if err != nil {
		t.Fatal(err)
	}
	atlas, err := borders.Load()
	if err != nil {
		t.Fatal(err)
	}
	shots, err := shot.Draw(atlas, about, &commonkit.Log{})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range shots {
		t.Run(s.Name, func(t *testing.T) {
			t.Parallel()
			commonkit.Golden(t, strings.TrimSuffix(s.Name, ".png"), s.Image)
		})
	}
}
