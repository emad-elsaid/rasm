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
	root := NewColumn().BaseWidget()
	for range 4 {
		l := NewLabel().BaseWidget()
		SetPropStr(l, "text", text)
		root.Add(l)
	}

	return root
}

func TestConcurrentContexts(t *testing.T) {
	const workers = 4
	var wg sync.WaitGroup

	errs := make(chan string, workers)
	for i := range workers {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			root := concurrentTree("context " + string(rune('A'+i)))
			ctx := NewContext(root)

			r := gpu.NewRaster(320, 200)
			for frame := range 8 {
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
