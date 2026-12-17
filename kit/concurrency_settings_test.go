// Process-wide settings may change while frames render. This is the
// acceptance test for the atomic snapshots: run it with -race.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit_test

import (
	"sync"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

// Race test: asserts nothing, run with -race.
func TestConcurrentSettingsChanges(t *testing.T) {
	kit.SetScale(1)
	kit.SetFont("")
	kit.SetFontSize(11)
	kit.SetTextShadow(true)
	kit.SetTextShadowStyle(1)
	kit.SetAnimations(true)
	t.Cleanup(func() {
		kit.SetScale(1)
		kit.SetFont("")
		kit.SetFontSize(11)
		kit.SetTextShadow(true)
		kit.SetTextShadowStyle(1)
		kit.SetAnimations(true)
	})

	const workers = 3
	stop := make(chan struct{})

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			ctx := kit.NewContext(concurrentTree("Label text"))
			r := gpu.NewRaster(400, 300)

			for {
				select {
				case <-stop:
					return
				default:
					ctx.Render(r, 400, 300, true)
				}
			}
		})
	}

	for i := range 200 {
		name := "dark"
		if i%2 == 0 {
			name = "light"
		}
		_ = kit.SetTheme(name)
		kit.SetScale(float32(0.75 + float64(i%4)*0.25))
		kit.SetFontSize(float32(9 + i%6))
		kit.SetTextShadow(i%3 != 0)
		kit.SetTextShadowStyle(i % 3)
		kit.SetAnimations(i%2 == 0)
	}
	close(stop)
	wg.Wait()
}
