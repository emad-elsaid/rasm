// SPDX-License-Identifier: GPL-3.0-or-later

package kit_test

import (
	"sync"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestContextScaleIsIsolated(t *testing.T) {
	a := kit.NewContext(column.New(column.Opt{}))
	b := kit.NewContext(column.New(column.Opt{}))
	t.Cleanup(a.Free)
	t.Cleanup(b.Free)

	global := kit.Scale()
	a.SetScale(2)

	require.Equal(t, float32(2), a.Scale())
	require.Equal(t, global, b.Scale())
	require.Equal(t, global, kit.Scale())

	b.SetScale(0.1)
	require.Equal(t, float32(0.5), b.Scale())
	require.Equal(t, float32(2), a.Scale())
}

func TestContextThemeSnapshotIsIsolated(t *testing.T) {
	a := kit.NewContext(column.New(column.Opt{}))
	b := kit.NewContext(column.New(column.Opt{}))
	t.Cleanup(a.Free)
	t.Cleanup(b.Free)

	require.True(t, a.SetTheme("light"))
	require.NotSame(t, a.ThemeSnapshot(), b.ThemeSnapshot())
	require.Same(t, a.Theme, a.ThemeSnapshot())
	require.Equal(t, kit.ActiveTheme(), b.ThemeSnapshot())
}

func TestContextsRenderWithIndependentStyles(t *testing.T) {
	activeTheme, activeScale := kit.ActiveTheme(), kit.Scale()
	aLabel, bLabel := label.New("Context style", label.Opt{}), label.New("Context style", label.Opt{})
	a, b := kit.NewContext(aLabel), kit.NewContext(bLabel)
	t.Cleanup(a.Free)
	t.Cleanup(b.Free)

	require.True(t, a.SetTheme("light"))
	a.SetScale(2)
	require.True(t, b.SetTheme("dark"))
	b.SetScale(1)

	aRaster, bRaster := gpu.NewRaster(180, 50), gpu.NewRaster(180, 50)
	a.Render(aRaster, 180, 50, true)
	b.Render(bRaster, 180, 50, true)

	aWidth, aHeight := kit.Natural(a.Root, a.RD)
	bWidth, bHeight := kit.Natural(b.Root, b.RD)
	require.NotEqual(t, [2]int{aWidth, aHeight}, [2]int{bWidth, bHeight})
	require.NotEqual(t, aRaster.Pixels(), bRaster.Pixels())

	b.SetScale(2)
	bRaster = gpu.NewRaster(180, 50)
	b.Render(bRaster, 180, 50, true)
	require.Equal(t, a.Scale(), b.Scale())
	require.NotEqual(t, aRaster.Pixels(), bRaster.Pixels(), "context themes still render independently at equal scale")
	require.Same(t, activeTheme, kit.ActiveTheme())
	require.Equal(t, activeScale, kit.Scale())
}

func concurrentTree(text string) *kit.Base {
	root := column.New(column.Opt{}).BaseWidget()
	for range 4 {
		root.Add(label.New(text, label.Opt{}))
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
			ctx := kit.NewContext(root)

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
