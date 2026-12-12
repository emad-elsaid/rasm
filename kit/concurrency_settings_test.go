// Process-wide settings may change while frames render. This is the
// acceptance test for the atomic snapshots: run it with -race.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"sync"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
)

// Race test: asserts nothing, run with -race.
func TestConcurrentSettingsChanges(t *testing.T) {
	SetScale(1)
	SetFont("")
	SetFontSize(11)
	SetTextShadow(true)
	SetTextShadowStyle(1)
	SetAnimations(true)
	t.Cleanup(func() {
		SetScale(1)
		SetFont("")
		SetFontSize(11)
		SetTextShadow(true)
		SetTextShadowStyle(1)
		SetAnimations(true)
	})

	const workers = 3
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := NewContext(concurrentTree("Label text"))
			r := gpu.NewRaster(400, 300)
			for {
				select {
				case <-stop:
					return
				default:
					ctx.Render(r, 400, 300, true)
				}
			}
		}()
	}

	for i := 0; i < 200; i++ {
		name := "dark"
		if i%2 == 0 {
			name = "light"
		}
		_ = SetTheme(name)
		SetScale(float32(0.75 + float64(i%4)*0.25))
		SetFontSize(float32(9 + i%6))
		SetTextShadow(i%3 != 0)
		SetTextShadowStyle(i % 3)
		SetAnimations(i%2 == 0)
	}
	close(stop)
	wg.Wait()
}
