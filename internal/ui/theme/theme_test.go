package theme

import (
	"fmt"
	"image/color"
	"slices"
	"testing"

	"chronoatlas/internal/domain"
)

// NFR-COLOUR-001: states are filled with the seven pure hues, each once; what
// else the atlas draws is black, white, a grey or a hue.
func TestOnlyPureHuesAndGreys(t *testing.T) {
	t.Parallel()
	pure := []string{"ff0000", "ff8000", "ffff00", "00ff00", "00ffff", "0000ff", "8000ff"}
	name := func(c color.RGBA) string { return fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B) }
	var got []string
	for i := range domain.Hues {
		got = append(got, name(Hue(i)))
	}
	if !slices.Equal(got, pure) {
		t.Errorf("states are filled with %v", got)
	}
	for _, c := range []color.RGBA{White, Black, Marker, Land, Coast, Idle} {
		if grey := c.R == c.G && c.G == c.B; !grey && !slices.Contains(pure, name(c)) {
			t.Errorf("%s is neither a grey nor a pure hue", name(c))
		}
	}
}
