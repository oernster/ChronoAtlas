package plot

import (
	"image"
	"runtime"
	"sync"
)

// Together shares n pieces of work out between the processor's cores, calling
// do once for each. It waits for them all. A panic in one is passed on to
// the caller, whose guard can say so, rather than ending the app.
func Together(n int, do func(i int)) {
	workers := min(n, runtime.GOMAXPROCS(0))
	var (
		all    sync.WaitGroup
		once   sync.Once
		failed any
	)
	for w := range workers {
		all.Go(func() {
			defer func() {
				if p := recover(); p != nil {
					once.Do(func() { failed = p })
				}
			}()
			for i := w; i < n; i += workers {
				do(i)
			}
		})
	}
	all.Wait()
	if failed != nil {
		panic(failed)
	}
}

// Bands are strips of box for Together to draw into, one a core.
func Bands(img *image.RGBA, box image.Rectangle) []*Band {
	n := runtime.GOMAXPROCS(0)
	out := make([]*Band, n)
	for i := range out {
		out[i] = NewBand(img, image.Rect(box.Min.X, box.Min.Y+box.Dy()*i/n, box.Max.X, box.Min.Y+box.Dy()*(i+1)/n))
	}
	return out
}
