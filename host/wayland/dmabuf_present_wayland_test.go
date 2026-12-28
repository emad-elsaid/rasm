//go:build linux && !js && live

// SPDX-License-Identifier: GPL-3.0-or-later

// Live DMA-BUF presentation and fallback tests.

package wayland

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

type zcScene struct {
	win  *Window
	root *rasm.Base
	btns []*button.Button
	n    int
}

func (s *zcScene) change() {
	s.n++
	for i, b := range s.btns {
		b.Caption.SetText(fmt.Sprintf("frame %d.%d", s.n, i))
	}
}

func newZCScene(t testing.TB, w, h int) *zcScene {
	t.Helper()

	return newZCSceneWithProbe(t, w, h, nil)
}

func newZCSceneWithProbe(t testing.TB, w, h int, reject func(uint64) bool) *zcScene {
	t.Helper()
	liveHost(t)
	t.Setenv(selection.RendererEnv, "vulkan")
	t.Setenv("RASM_UI_SCALE", "1")

	root := rasm.Init(&column.Column{})
	s := &zcScene{root: &root.Base}

	for range 3 {
		b := rasm.Init(&button.Button{})
		root.Add(b)

		s.btns = append(s.btns, b)
	}

	s.change()

	win, err := NewWindow("zero-copy test", rasm.NewContext(root), w, h)
	require.NoError(t, err)
	t.Cleanup(win.Free)

	s.win = win
	win.rejectModifier = reject
	win.ctx.OnRenderError = func(err error) { t.Error(err) }
	win.Show()

	start := time.Now()

	if err := win.RenderNow(); err != nil {
		t.Fatalf("no Vulkan presenter: %v", err)
	}

	require.Equal(t, 1, win.Frames())

	if !win.GPUZeroCopy() && !s.dmaOff() {
		require.GreaterOrEqual(t, time.Since(start), dmabufNegotiationTimeout)
		require.NotNil(t, win.dma)
		require.Positive(t, win.dma.pending)
	}

	return s
}

// pumpUntil pumps the loop until cond, failing on a display error or timeout.
func (s *zcScene) pumpUntil(t testing.TB, what string, cond func() bool) {
	t.Helper()

	deadline := time.Now().Add(liveWait)

	for !cond() {
		require.NoError(t, s.win.host.err(), what)
		require.True(t, time.Now().Before(deadline), "timeout: "+what)
		s.win.Pump()
		time.Sleep(time.Millisecond)
	}
}

func (s *zcScene) waitZeroCopy(t testing.TB) {
	t.Helper()
	s.pumpUntil(t, "zero-copy ready", func() bool { return s.win.GPUZeroCopy() || s.dmaOff() })

	if !s.win.GPUZeroCopy() {
		t.Fatalf("zero-copy refused: %s", s.win.GPUInfo())
	}
}

func (s *zcScene) dmaOff() bool {
	s.win.mu.Lock()
	defer s.win.mu.Unlock()

	return s.win.dmaOff
}

// frames renders until n more frames were presented.
func (s *zcScene) frames(t testing.TB, n int) {
	t.Helper()

	target := s.win.Frames() + n
	deadline := time.Now().Add(4 * liveWait)

	for s.win.Frames() < target {
		require.NoError(t, s.win.host.err())
		require.True(t, time.Now().Before(deadline), "frames stalled at %d/%d", s.win.Frames(), target)
		s.change()
		require.NoError(t, s.win.RenderNow())
		s.win.Pump()
		time.Sleep(200 * time.Microsecond)
	}
}

// software renders the scene on the CPU raster for comparison.
func (s *zcScene) software(t testing.TB, w, h int, alpha bool) []uint32 {
	t.Helper()

	r := gpu.NewRaster(w, h)
	r.SetAlpha(alpha)

	_, err := s.win.ctx.Render(r, w, h, true)
	require.NoError(t, err)

	px := append([]uint32(nil), r.Pixels()...)
	if !alpha {
		for i := range px {
			px[i] |= 0xFF000000 // the Vulkan target is opaque
		}
	}

	return px
}

// overBy counts pixels that differ by more than tol on any channel.
func overBy(a, b []uint32, tol int) int {
	bad := 0

	for i := range a {
		for sh := 0; sh < 32; sh += 8 {
			d := int(a[i]>>sh&0xFF) - int(b[i]>>sh&0xFF)
			if d > tol || d < -tol {
				bad++

				break
			}
		}
	}

	return bad
}

func presentedBuffer(t testing.TB, win *Window) int {
	t.Helper()

	if win.GPUZeroCopy() {
		return win.dma.last
	}

	idx := -1
	for i := range win.bufs {
		b := &win.bufs[i]
		if b.valid && !b.missFull && len(b.miss) == 0 {
			require.Equal(t, -1, idx, "only the presented buffer has no missed damage")
			idx = i
		}
	}

	require.NotEqual(t, -1, idx)

	return idx
}

// checkDmabufContent reads the last presented dmabuf image and compares it with the software raster.
func (s *zcScene) checkDmabufContent(t *testing.T, alpha bool) {
	t.Helper()

	win := s.win
	idx := win.dma.last

	be, ok := win.presenter().(*vulkan.Backend)
	require.True(t, ok)

	w, h := win.raster.Width(), win.raster.Height()
	got := make([]uint32, w*h)
	require.NoError(t, be.ReadDmabufImage(idx, got))

	want := s.software(t, w, h, alpha)
	bad := overBy(got, want, 8)
	t.Logf("dmabuf image %d vs software: %d/%d pixels over tolerance", idx, bad, len(got))
	require.Less(t, bad*100, len(got)*3, "presented dmabuf differs from the software raster")
}

func (s *zcScene) measureFrames(t testing.TB, frames int, partial bool) (wall, cpu, render time.Duration) {
	t.Helper()

	cpu0, start := cpuTime(), time.Now()

	deadline := start.Add(20 * liveWait)

	for done := 0; done < frames; {
		if partial {
			s.btns[0].Caption.SetText(fmt.Sprintf("frame %d", done))
		} else {
			s.change()
		}

		before := s.win.Frames()
		t0 := time.Now()

		var err error

		if partial {
			_, err = s.win.host.renderWindow(s.win)
		} else {
			err = s.win.RenderNow()
		}

		if err != nil {
			t.Fatal(err)
		}

		if s.win.Frames() > before {
			now := time.Now()

			render += now.Sub(t0)

			deadline = now.Add(20 * liveWait)
			done++
		} else if time.Now().After(deadline) {
			t.Fatalf("frames stalled at %d/%d", done, frames)
		}

		s.win.Pump()
	}

	return time.Since(start), cpuTime() - cpu0, render
}

func checkRotatingFrames(t testing.TB, mode string) {
	t.Helper()

	const w, h = 320, 240

	s := newMeasuredScene(t, w, h, mode)
	win := s.win

	var colors [3]float32

	win.ctx.Trace = &rasm.Trace{Overlay: func(rd *rasm.Renderer) {
		for j, red := range colors {
			rd.R.FillRect(float32(40*j), 140, 20, 20, [4]float32{red, 0, 0, 1})
		}
	}}

	s.frames(t, 4)

	got := make([]uint32, w*h)

	var seen [dmabufBuffers]bool

	for i := range 9 {
		s.pumpUntil(t, "released image", func() bool {
			if win.dma != nil {
				return win.dma.acquire() >= 0
			}

			return !win.bufs[0].busy || !win.bufs[1].busy
		})

		j := i % len(colors)

		colors[j] = 1 - colors[j]
		win.ctx.Dirty = append(win.ctx.Dirty, rasm.Pixels(40*j, 140, 20, 20))

		before := win.Frames()
		_, err := win.host.renderWindow(win)

		require.NoError(t, err)
		require.Equal(t, before+1, win.Frames())
		require.Equal(t, mode == "zero-copy", win.GPUZeroCopy())
		require.Len(t, win.raster.Damage(), 1)

		idx := presentedBuffer(t, win)
		if seen[idx] {
			require.Less(t, win.raster.Damage()[0][3], h)
		}

		seen[idx] = true
		if win.GPUZeroCopy() {
			back, ok := win.presenter().(*vulkan.Backend)
			require.True(t, ok)
			require.NoError(t, back.ReadDmabufImage(idx, got))
		} else {
			copy(got, pixels(win.bufs[idx].data))
		}

		for k, red := range colors {
			require.Equal(t, 0xff000000|uint32(red)*0xff0000, got[150*w+40*k+10], "frame %d region %d", i, k)
		}
	}
}

func TestWindow_GPUZeroCopy(t *testing.T) {
	t.Run("RotatingPartialFrames/readback", func(t *testing.T) {
		checkRotatingFrames(t, "readback")
	})

	t.Run("WaylandZeroCopyLive", func(t *testing.T) {
		t.Run("RotatingPartialFrames", func(t *testing.T) {
			checkRotatingFrames(t, "zero-copy")
		})

		for _, mode := range []string{"tiled", "linear"} {
			t.Run(mode, func(t *testing.T) {
				linear := mode == "linear"

				s := newZCSceneWithProbe(t, 160, 120, func(mod uint64) bool {
					return linear && mod != drmModLinear
				})
				s.waitZeroCopy(t)

				win := s.win
				if linear {
					require.Contains(t, win.GPUInfo(), "modifier 0x0 ")
				}

				t.Log(win.GPUInfo())
				s.frames(t, 70)
				require.True(t, win.GPUZeroCopy())

				for i := range win.bufs {
					require.Nil(t, win.bufs[i].data, "zero-copy should release startup shared memory")
				}

				require.NoError(t, win.host.err())
				s.pumpUntil(t, "a buffer is released", func() bool { return win.dma.acquire() >= 0 })
				s.frames(t, 1)
				s.checkDmabufContent(t, false)
			})
		}
	})

	t.Run("WaylandZeroCopyAlphaLive", func(t *testing.T) {
		s := newZCScene(t, 120, 90)
		s.win.WM("transparent", 1, 0)
		s.waitZeroCopy(t)
		s.frames(t, 5)
		require.True(t, s.win.GPUZeroCopy())
		require.True(t, s.win.raster.Alpha())
		s.checkDmabufContent(t, true)
	})

	t.Run("WaylandZeroCopyFallbacksLive", func(t *testing.T) {
		readback := func(t *testing.T, s *zcScene) {
			s.pumpUntil(t, "readback decision", func() bool { return s.dmaOff() })
			s.frames(t, 5)
			require.False(t, s.win.GPUZeroCopy())
			require.True(t, s.win.GPU(), "the Vulkan presenter stays")

			win := s.win
			idx := presentedBuffer(t, win)

			w, h := win.raster.Width(), win.raster.Height()
			bad := overBy(pixels(win.bufs[idx].data), s.software(t, w, h, false), 8)
			require.Less(t, bad*100, w*h*3)
		}
		t.Run("probe fails for every modifier", func(t *testing.T) {
			s := newZCSceneWithProbe(t, 96, 64, func(uint64) bool { return true })
			readback(t, s)
			require.NoError(t, s.win.host.err())
			require.Contains(t, s.win.GPUInfo(), errProbeFailed.Error())
		})
		t.Run("first modifier fails then the next is used", func(t *testing.T) {
			var (
				first uint64
				once  sync.Once
			)

			s := newZCSceneWithProbe(t, 96, 64, func(m uint64) bool {
				once.Do(func() { first = m })

				return m == first
			})
			s.pumpUntil(t, "decision", func() bool { return s.win.GPUZeroCopy() || s.dmaOff() })

			require.Truef(t, s.win.GPUZeroCopy(), "only one modifier here: %s", s.win.GPUInfo())
			require.NotContains(t, s.win.GPUInfo(), fmt.Sprintf("modifier %#x ", first))
			s.frames(t, 5)
		})
		t.Run("RASM_WAYLAND_DMABUF=0", func(t *testing.T) {
			t.Setenv(dmabufEnv, "0")
			readback(t, newZCScene(t, 96, 64))
		})
		t.Run("software unaffected", func(t *testing.T) {
			liveHost(t)
			t.Setenv(selection.RendererEnv, "software")

			win, err := NewWindow("sw", rasm.NewContext(rasm.Init(&column.Column{})), 64, 64)
			require.NoError(t, err)

			defer win.Free()

			win.Show()
			require.NoError(t, win.RenderNow())
			require.False(t, win.GPU())
			require.False(t, win.GPUZeroCopy())
			require.Equal(t, "software", win.GPUInfo())
		})

		demote := func(t *testing.T, wrap func(dmabufSource) dmabufSource) {
			s := newZCScene(t, 96, 64)
			s.waitZeroCopy(t)
			s.frames(t, 3)

			win := s.win
			s.pumpUntil(t, "available dmabuf", func() bool { return win.dma.acquire() >= 0 })

			src, ok := win.presenter().(dmabufSource)
			require.True(t, ok)
			win.mu.Lock()

			win.backend = wrap(src)
			win.mu.Unlock()

			require.ErrorContains(t, win.RenderNow(), "simulated")
			s.frames(t, 5)
			require.False(t, win.GPUZeroCopy())
			require.True(t, win.GPU(), "frames now go through readback")
			require.NoError(t, win.host.err())
		}
		t.Run("Vulkan use error demotes", func(t *testing.T) {
			demote(t, func(d dmabufSource) dmabufSource { return &failUse{dmabufSource: d} })
		})
		t.Run("Vulkan frame error demotes", func(t *testing.T) {
			demote(t, func(d dmabufSource) dmabufSource { return &failErr{dmabufSource: d} })
		})
	})

	t.Run("WaylandZeroCopyResizeLoopLive", func(t *testing.T) {
		s := newZCScene(t, 120, 90)
		s.waitZeroCopy(t)

		win := s.win
		step := func(i int) {
			win.SetSize(120+(i%7)*8, 90+(i%5)*6)
			s.pumpUntil(t, "resized zero-copy ready", func() bool {
				require.NoError(t, win.RenderNow())

				return win.GPUZeroCopy() && win.dma != nil && win.dma.ready && win.dma.w == win.raster.Width()
			})
			s.frames(t, 2)
		}
		step(1)

		warm := fdCount(t)

		for i := 2; i < 32; i++ {
			step(i)
		}

		require.NoError(t, win.host.err())
		require.Equal(t, warm, fdCount(t), "fds are stable across 30 resizes")
		s.checkDmabufContent(t, false)
	})

	t.Run("WaylandZeroCopyScaleChangeLive", func(t *testing.T) {
		s := newZCScene(t, 100, 80)
		s.waitZeroCopy(t)

		win := s.win
		warm := 0

		for i := range 12 {
			win.applyScale(1 + i%2)
			s.pumpUntil(t, "scaled zero-copy ready", func() bool {
				require.NoError(t, win.RenderNow())

				return win.GPUZeroCopy() && win.dma != nil && win.dma.ready && win.dma.w == win.raster.Width()
			})
			s.frames(t, 2)

			if i == 1 {
				warm = fdCount(t)
			}
		}

		require.NoError(t, win.host.err())
		require.Equal(t, warm, fdCount(t))
	})

	t.Run("WaylandZeroCopyCloseCleansUpLive", func(t *testing.T) {
		cycle := func() int {
			s := newZCScene(t, 80, 60)
			s.waitZeroCopy(t)
			s.frames(t, 4)
			s.win.Free()
			require.NoError(t, s.win.host.err())

			return fdCount(t)
		}
		cycle()

		base := cycle()
		for range 3 {
			require.Equal(t, base, cycle(), "fds are stable across open/close")
		}
	})
}

type failUse struct{ dmabufSource }

func (failUse) UseDmabufImage(i int) error {
	if i >= 0 {
		return errors.New("simulated use failure")
	}

	return nil
}

type failErr struct{ dmabufSource }

func (failErr) Err() error {
	return errors.New("simulated frame failure")
}

func fdCount(t *testing.T) int {
	t.Helper()

	ents, err := os.ReadDir("/proc/self/fd")
	require.NoError(t, err)

	return len(ents)
}
