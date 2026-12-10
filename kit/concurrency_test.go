// Two contexts must render independently. This is the acceptance test
// for the per-context Renderer: run it under -race.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"sync"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
)

func concurrentTree(text string) *Node {
	root := NewNode("column")
	for i := 0; i < 4; i++ {
		l := NewNode("label")
		SetPropStr(l, "text", text)
		root.Add(l)
	}
	return root
}

func TestConcurrentContexts(t *testing.T) {
	const workers = 4
	var wg sync.WaitGroup
	errs := make(chan string, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			root := concurrentTree("context " + string(rune('A'+i)))
			ctx := NewContext(root)
			r := gpu.NewRaster(320, 200)
			for frame := 0; frame < 8; frame++ {
				ctx.Render(r, 320, 200, frame == 0)
				if n := r.Pixels(); len(n) != 320*200 {
					errs <- "wrong frame size"
					return
				}
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
}

// Frames sharing an animated image source exercise the locked cache and
// the animation tick from several goroutines.
func TestConcurrentImageFrames(t *testing.T) {
	path := writeGIF(t)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			root := NewNode("column")
			img := NewNode("image")
			img.Image = &imageRef{kind: imageRefSource, source: path}
			img.W, img.H = 32, 32
			root.Add(img)
			ctx := NewContext(root)
			defer ctx.Free()
			r := gpu.NewRaster(64, 64)
			for f := 0; f < 10; f++ {
				ctx.Render(r, 64, 64, f == 0)
				ImageTick()
			}
			if r.Pixels()[32*64+32] == 0 {
				t.Error("the image drew nothing")
			}
		}()
	}
	wg.Wait()
}
