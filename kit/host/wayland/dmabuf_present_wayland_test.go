//go:build linux && !js

// Zero-copy presentation tests: negotiation, async create events, fallbacks
// and live dmabuf frames. Live tests skip without Wayland, Vulkan or dmabuf.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/backends/vulkan"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
)

const modXTiled = 0x100000000000001

func dmaFmts(mods ...uint64) []dmabufFormat {
	return []dmabufFormat{{Fourcc: drmFormatARGB8888, Modifiers: mods}}
}

func vkFmts(mods ...uint64) []vulkan.DmabufFormat {
	return []vulkan.DmabufFormat{{Fourcc: drmFormatARGB8888, Modifiers: mods}}
}

func TestDmabufNegotiate(t *testing.T) {
	const igpu, dgpu = 0xe280, 0x2280
	feedback := func(main uint64, tr ...dmabufTranche) dmabufOffer {
		return dmabufOffer{Main: main, HasMain: true, Tranches: tr}
	}

	tests := []struct {
		name  string
		offer dmabufOffer
		vk    []vulkan.DmabufFormat
		devs  []uint64
		mods  []uint64
		match string
		err   error
	}{
		{
			"tiled before linear in tranche order",
			feedback(igpu, dmabufTranche{Device: igpu, Formats: dmaFmts(drmModLinear, modXTiled, 7)}),
			vkFmts(modXTiled, drmModLinear, 9),
			[]uint64{igpu},
			[]uint64{modXTiled, drmModLinear},
			"main", nil,
		},
		{
			"two tranches keep order",
			feedback(
				igpu,
				dmabufTranche{Device: igpu, Formats: dmaFmts(7)},
				dmabufTranche{Device: igpu, Formats: dmaFmts(modXTiled)},
			),
			vkFmts(modXTiled, 7),
			[]uint64{igpu},
			[]uint64{7, modXTiled},
			"main",
			nil,
		},
		{
			"linear only",
			feedback(igpu, dmabufTranche{Device: igpu, Formats: dmaFmts(drmModLinear)}),
			vkFmts(drmModLinear, modXTiled),
			[]uint64{igpu},
			[]uint64{drmModLinear},
			"main", nil,
		},
		{
			"empty intersection",
			feedback(igpu, dmabufTranche{Device: igpu, Formats: dmaFmts(5)}),
			vkFmts(modXTiled),
			[]uint64{igpu},
			nil, "", errNoCommonMod,
		},
		{
			"invalid modifier is not usable",
			dmabufOffer{Tranches: []dmabufTranche{{Formats: dmaFmts(drmModInvalid)}}},
			vkFmts(drmModInvalid, modXTiled), nil, nil, "", errNoCommonMod,
		},

		{
			"hybrid: only a tranche on the Vulkan device",
			feedback(igpu,
				dmabufTranche{Device: igpu, Formats: dmaFmts(modXTiled)},
				dmabufTranche{Device: dgpu, Formats: dmaFmts(modXTiled, 3)}),
			vkFmts(3, modXTiled),
			[]uint64{dgpu},
			[]uint64{modXTiled, 3},
			"tranche", nil,
		},
		{
			"hybrid mismatch without a matching tranche",
			feedback(igpu, dmabufTranche{Device: igpu, Formats: dmaFmts(modXTiled)}),
			vkFmts(modXTiled),
			[]uint64{dgpu},
			nil, "", errDeviceMismatch,
		},
		{
			"primary node matches too",
			feedback(igpu, dmabufTranche{Device: igpu, Formats: dmaFmts(modXTiled)}),
			vkFmts(modXTiled),
			[]uint64{0xe200, igpu},
			[]uint64{modXTiled},
			"main", nil,
		},
		{
			"no feedback and unknown Vulkan devices",
			dmabufOffer{Tranches: []dmabufTranche{{Formats: dmaFmts(modXTiled)}}},
			vkFmts(modXTiled), nil,
			[]uint64{modXTiled},
			"unknown", nil,
		},

		{
			"compositor has no ARGB8888",
			feedback(
				igpu,
				dmabufTranche{
					Device:  igpu,
					Formats: []dmabufFormat{{Fourcc: drmFormatXRGB8888, Modifiers: []uint64{modXTiled}}},
				},
			),
			vkFmts(modXTiled),
			[]uint64{igpu},
			nil,
			"",
			errNoCompDmabuf,
		},
		{
			"Vulkan has no ARGB8888", feedback(igpu, dmabufTranche{Device: igpu, Formats: dmaFmts(modXTiled)}),
			[]vulkan.DmabufFormat{{Fourcc: drmFormatXRGB8888, Modifiers: []uint64{modXTiled}}},
			[]uint64{igpu},
			nil, "", errNoVkDmabuf,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mods, match, err := dmabufNegotiate(tc.offer, tc.vk, tc.devs)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)

				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.mods, mods)
			require.Equal(t, tc.match, match)
		})
	}

	t.Run("linear-only hook", func(t *testing.T) {
		dmabufLinearOnly = true
		defer func() { dmabufLinearOnly = false }()
		o := feedback(igpu, dmabufTranche{Device: igpu, Formats: dmaFmts(modXTiled, drmModLinear)})
		mods, _, err := dmabufNegotiate(o, vkFmts(modXTiled, drmModLinear), []uint64{igpu})
		require.NoError(t, err)
		require.Equal(t, []uint64{drmModLinear}, mods)
		_, _, err = dmabufNegotiate(o, vkFmts(modXTiled), []uint64{igpu})
		require.ErrorIs(t, err, errNoCommonMod)
	})
}

func TestDmabufSet_Acquire(t *testing.T) {
	a, b, c := &wl.Buffer{}, &wl.Buffer{}, &wl.Buffer{}
	s := &dmabufSet{bufs: []*wl.Buffer{a, b, c}, busy: make([]bool, 3), last: -1}
	win := &Window{dma: s}
	h := &hostState{syncMode: true}
	var order []int

	for range 3 {
		i := s.acquire()
		order = append(order, i)
		s.busy[i], s.last = true, i
	}
	require.Equal(t, []int{0, 1, 2}, order)
	require.Equal(t, -1, s.acquire())
	h.bufferRelease(win, b)
	require.Equal(t, []bool{true, false, true}, s.busy)
	require.Equal(t, 1, s.acquire())
}

// dmaFake is a presenter with dmabuf methods that fail on demand.
type dmaFake struct {
	fakeSource
	err error
}

func (f *dmaFake) DrmDevices() (uint64, uint64, bool) {
	return 0, 0, false
}

func (f *dmaFake) DmabufFormats() []vulkan.DmabufFormat {
	return vkFmts(drmModLinear)
}

func (f *dmaFake) FreeDmabufImages() {}

func (f *dmaFake) UseDmabufImage(int) error {
	return f.err
}

func (f *dmaFake) Err() error {
	return f.err
}

func (f *dmaFake) NewDmabufImages(int, int, int, uint32, []uint64) ([]vulkan.DmabufImage, error) {
	return nil, errors.New("no images")
}

func TestHostState_DmaEnsure(t *testing.T) {
	t.Run("DmaEnsureWithoutGlobalReadsBack", func(t *testing.T) {
		win := &Window{host: &hostState{}, vkBack: &dmaFake{}}
		require.Nil(t, win.host.dmaEnsure(win, 8, 8))
		require.True(t, win.dmaOff)
		require.False(t, win.GPUZeroCopy())
		require.Contains(t, win.dmaInfo, errNoDmabufGlobal.Error())
		require.Contains(t, win.GPUInfo(), "readback")
	})

	t.Run("DmaEnsureEnvDisables", func(t *testing.T) {
		t.Setenv(dmabufEnv, "0")
		win := &Window{host: &hostState{dmabuf: &dmabufGlobal{}}, vkBack: &dmaFake{}}
		require.Nil(t, win.host.dmaEnsure(win, 8, 8))
		require.Contains(t, win.dmaInfo, errDmabufDisabled.Error())
	})
}

func TestHostState_DmaDemote(t *testing.T) {
	boom := errors.New("device lost")
	win := &Window{host: &hostState{}, vkBack: &dmaFake{}, zeroCopy: true}
	win.host.dmaDemote(win, boom)
	require.False(t, win.GPUZeroCopy())
	require.ErrorIs(t, win.GPUErr(), boom)
	require.True(t, win.dmaOff)
	require.True(t, win.renderPending)
}

// -- live --

var dmaSkipReasons = []error{errNoCompDmabuf, errNoVkDmabuf, errNoDmabufGlobal, errDeviceMismatch}

type zcScene struct {
	win  *Window
	root *kit.Base
	btns []*button.Button
	n    int
}

func (s *zcScene) change() {
	s.n++
	for i, b := range s.btns {
		b.Text = fmt.Sprintf("frame %d.%d", s.n, i)
		b.Invalidate()
	}
}

func newZCScene(t *testing.T, w, h int) *zcScene {
	t.Helper()
	liveHost(t)
	t.Setenv(gpuEnv, "vulkan")
	t.Setenv("BUI_UI_SCALE", "1")
	root := column.New(column.Opt{}).BaseWidget()
	s := &zcScene{root: root}

	for range 3 {
		b := button.New("", button.Opt{})
		root.Add(b)
		s.btns = append(s.btns, b)
	}
	s.change()
	win, err := NewWindow("zero-copy test", kit.NewContext(root), w, h)
	require.NoError(t, err)
	t.Cleanup(win.Free)
	s.win = win
	win.Show()
	win.RenderNow()
	if err := win.GPUErr(); err != nil {
		t.Skipf("no Vulkan presenter: %v", err)
	}

	return s
}

// pumpUntil pumps the loop until cond, failing on a display error or timeout.
func (s *zcScene) pumpUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(liveWait)

	for !cond() {
		require.NoError(t, s.win.host.err(), what)
		require.True(t, time.Now().Before(deadline), "timeout: "+what)
		s.win.Pump()
		time.Sleep(time.Millisecond)
	}
}

// waitZeroCopy waits for the first zero-copy frame, skipping when the machine cannot.
func (s *zcScene) waitZeroCopy(t *testing.T) {
	t.Helper()
	s.pumpUntil(t, "zero-copy ready", func() bool { return s.win.GPUZeroCopy() || s.dmaOff() })
	if s.win.GPUZeroCopy() {
		return
	}

	info := s.win.GPUInfo()
	for _, e := range dmaSkipReasons {
		if strings.Contains(info, e.Error()) {
			t.Skipf("no zero-copy here: %s", info)
		}
	}
	t.Fatalf("zero-copy refused: %s", info)
}

func (s *zcScene) dmaOff() bool {
	s.win.mu.Lock()
	defer s.win.mu.Unlock()

	return s.win.dmaOff
}

// frames renders until n more frames were presented.
func (s *zcScene) frames(t *testing.T, n int) {
	t.Helper()
	target := s.win.Frames() + n
	deadline := time.Now().Add(4 * liveWait)

	for s.win.Frames() < target {
		require.NoError(t, s.win.host.err())
		require.True(t, time.Now().Before(deadline), "frames stalled at %d/%d", s.win.Frames(), target)
		s.change()
		s.win.RenderNow()
		s.win.Pump()
		time.Sleep(200 * time.Microsecond)
	}
}

// software renders the scene on the CPU raster for comparison.
func (s *zcScene) software(w, h int, alpha bool) []uint32 {
	r := gpu.NewRaster(w, h)
	r.SetAlpha(alpha)
	s.win.ctx.Render(r, w, h, true)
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

// checkDmabufContent reads the last presented dmabuf image and compares it with the software raster.
func (s *zcScene) checkDmabufContent(t *testing.T, alpha bool) {
	t.Helper()
	win := s.win
	win.mu.Lock()
	idx := win.lastBuf
	win.mu.Unlock()

	be, ok := win.vulkan().(*vulkan.Backend)
	require.True(t, ok)
	w, h := win.raster.Width(), win.raster.Height()
	got := make([]uint32, w*h)
	require.NoError(t, be.ReadDmabufImage(idx, got))

	want := s.software(w, h, alpha)
	bad := overBy(got, want, 8)
	t.Logf("dmabuf image %d vs software: %d/%d pixels over tolerance", idx, bad, len(got))
	require.Less(t, bad*100, len(got)*3, "presented dmabuf differs from the software raster")
}

func testZeroCopyLive(t *testing.T, linear bool) {
	dmabufLinearOnly = linear
	t.Cleanup(func() { dmabufLinearOnly = false })
	s := newZCScene(t, 160, 120)
	s.waitZeroCopy(t)
	win := s.win
	if linear {
		require.Contains(t, win.GPUInfo(), "modifier 0x0 ")
	}
	t.Log(win.GPUInfo())
	s.frames(t, 70)
	require.True(t, win.GPUZeroCopy())
	require.NoError(t, win.GPUErr())
	require.NoError(t, win.host.err())
	s.pumpUntil(t, "a buffer is released", func() bool { return win.dma.acquire() >= 0 })
	s.frames(t, 1)
	s.checkDmabufContent(t, false)
}

func TestWindow_GPUZeroCopy(t *testing.T) {
	t.Run("WaylandZeroCopyLive", testWaylandZeroCopyLive)
	t.Run("WaylandZeroCopyAlphaLive", testWaylandZeroCopyAlphaLive)
	t.Run("WaylandZeroCopyFallbacksLive", testWaylandZeroCopyFallbacksLive)
	t.Run("WaylandZeroCopyResizeLoopLive", testWaylandZeroCopyResizeLoopLive)
	t.Run("WaylandZeroCopyScaleChangeLive", testWaylandZeroCopyScaleChangeLive)
	t.Run("WaylandZeroCopyCloseCleansUpLive", testWaylandZeroCopyCloseCleansUpLive)
	t.Run("WaylandZeroCopyPerformanceLive", testWaylandZeroCopyPerformanceLive)
}

func testWaylandZeroCopyLive(t *testing.T) {
	t.Run("tiled", func(t *testing.T) { testZeroCopyLive(t, false) })
	t.Run("linear", func(t *testing.T) { testZeroCopyLive(t, true) })
}

func testWaylandZeroCopyAlphaLive(t *testing.T) {
	s := newZCScene(t, 120, 90)
	s.win.WM("transparent", 1, 0)
	s.waitZeroCopy(t)
	s.frames(t, 5)
	require.True(t, s.win.GPUZeroCopy())
	require.True(t, s.win.raster.Alpha())
	s.checkDmabufContent(t, true)
}

func testWaylandZeroCopyFallbacksLive(t *testing.T) {
	readback := func(t *testing.T, s *zcScene) {
		t.Helper()
		s.pumpUntil(t, "readback decision", func() bool { return s.dmaOff() })
		s.frames(t, 5)
		require.False(t, s.win.GPUZeroCopy())
		require.True(t, s.win.GPU(), "the Vulkan presenter stays")

		win := s.win
		win.mu.Lock()
		idx := win.lastBuf
		win.mu.Unlock()
		require.True(t, win.bufs[idx].valid)

		w, h := win.raster.Width(), win.raster.Height()
		bad := overBy(pixels(win.bufs[idx].data), s.software(w, h, false), 8)
		require.Less(t, bad*100, w*h*3)
	}
	t.Run("probe fails for every modifier", func(t *testing.T) {
		dmabufProbeFail = func(uint64) bool { return true }
		t.Cleanup(func() { dmabufProbeFail = nil })
		s := newZCScene(t, 96, 64)
		readback(t, s)
		require.NoError(t, s.win.GPUErr())
		require.NoError(t, s.win.host.err())
		require.Contains(t, s.win.GPUInfo(), errProbeFailed.Error())
	})
	t.Run("first modifier fails then the next is used", func(t *testing.T) {
		var first uint64
		dmabufProbeFail = func(m uint64) bool {
			if first == 0 {
				first = m
			}

			return m == first
		}
		t.Cleanup(func() { dmabufProbeFail = nil })
		s := newZCScene(t, 96, 64)
		s.pumpUntil(t, "decision", func() bool { return s.win.GPUZeroCopy() || s.dmaOff() })
		if !s.win.GPUZeroCopy() {
			t.Skipf("only one modifier here: %s", s.win.GPUInfo())
		}
		require.NotContains(t, s.win.GPUInfo(), fmt.Sprintf("modifier %#x ", first))
		s.frames(t, 5)
	})
	t.Run("BUI_WAYLAND_DMABUF=0", func(t *testing.T) {
		t.Setenv(dmabufEnv, "0")
		readback(t, newZCScene(t, 96, 64))
	})
	t.Run("software unaffected", func(t *testing.T) {
		liveHost(t)
		t.Setenv(gpuEnv, "software")
		win, err := NewWindow("sw", kit.NewContext(column.New(column.Opt{})), 64, 64)
		require.NoError(t, err)
		defer win.Free()

		win.Show()
		win.RenderNow()
		require.False(t, win.GPU())
		require.False(t, win.GPUZeroCopy())
		require.Equal(t, "software", win.GPUInfo())
	})
	demote := func(t *testing.T, wrap func(dmabufSource) dmabufSource) {
		s := newZCScene(t, 96, 64)
		s.waitZeroCopy(t)
		s.frames(t, 3)

		win := s.win
		win.mu.Lock()
		win.vkBack = wrap(win.vkBack.(dmabufSource))
		win.mu.Unlock()

		s.frames(t, 5)
		require.False(t, win.GPUZeroCopy())
		require.Error(t, win.GPUErr())
		require.True(t, win.GPU(), "frames now go through readback")
		require.NoError(t, win.host.err())
	}
	t.Run("Vulkan use error demotes", func(t *testing.T) {
		demote(t, func(d dmabufSource) dmabufSource { return &failUse{dmabufSource: d} })
	})
	t.Run("Vulkan frame error demotes", func(t *testing.T) {
		demote(t, func(d dmabufSource) dmabufSource { return &failErr{dmabufSource: d} })
	})
}

func testWaylandZeroCopyResizeLoopLive(t *testing.T) {
	s := newZCScene(t, 120, 90)
	s.waitZeroCopy(t)
	win := s.win
	step := func(i int) {
		win.SetSize(120+(i%7)*8, 90+(i%5)*6)
		s.pumpUntil(t, "resized zero-copy ready", func() bool {
			win.RenderNow()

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
	require.NoError(t, win.GPUErr())
	require.Equal(t, warm, fdCount(t), "fds are stable across 30 resizes")
	s.checkDmabufContent(t, false)
}

func testWaylandZeroCopyScaleChangeLive(t *testing.T) {
	s := newZCScene(t, 100, 80)
	s.waitZeroCopy(t)
	win := s.win
	warm := 0

	for i := range 12 {
		win.applyScale(1 + i%2)
		s.pumpUntil(t, "scaled zero-copy ready", func() bool {
			win.RenderNow()

			return win.GPUZeroCopy() && win.dma != nil && win.dma.ready && win.dma.w == win.raster.Width()
		})
		s.frames(t, 2)
		if i == 1 {
			warm = fdCount(t)
		}
	}
	require.NoError(t, win.host.err())
	require.Equal(t, warm, fdCount(t))
}

func testWaylandZeroCopyCloseCleansUpLive(t *testing.T) {
	cycle := func() int {
		s := newZCScene(t, 80, 60)
		s.waitZeroCopy(t)
		s.frames(t, 4)
		s.win.Free()

		return fdCount(t)
	}
	cycle()

	base := cycle()
	for range 3 {
		require.Equal(t, base, cycle(), "fds are stable across open/close")
	}
	require.NoError(t, g.err())
}

func testWaylandZeroCopyPerformanceLive(t *testing.T) {
	if os.Getenv("BUI_PERF") == "" {
		t.Skip("set BUI_PERF=1 to run the live performance loop")
	}
	const frames = 200

	for _, size := range [][2]int{{1920, 1080}, {3840, 2160}} {
		for _, mode := range []string{"zero-copy", "readback"} {
			t.Run(fmt.Sprintf("%dx%d/%s", size[0], size[1], mode), func(t *testing.T) {
				if mode == "readback" {
					t.Setenv(dmabufEnv, "0")
				}
				s := newZCScene(t, size[0], size[1])
				if mode == "zero-copy" {
					s.waitZeroCopy(t)
				} else {
					s.pumpUntil(t, "readback decision", s.dmaOff)
				}
				s.frames(t, 10)
				w, h := s.win.raster.Width(), s.win.raster.Height()
				cpu0, start := cpuTime(), time.Now()
				var render time.Duration
				done := 0

				deadline := time.Now().Add(20 * liveWait)
				for done < frames {
					require.True(t, time.Now().Before(deadline), "frames stalled at %d/%d", done, frames)
					s.change()
					before := s.win.Frames()
					t0 := time.Now()
					s.win.RenderNow()
					if s.win.Frames() > before {
						render += time.Since(t0)
						done++
					}
					s.win.Pump()
				}
				wall, cpu := time.Since(start), cpuTime()-cpu0
				t.Logf("%s %dx%d (window %dx%d): %.1f frames/s, process CPU %.2f ms/frame, RenderNow %.2f ms/frame",
					mode, size[0], size[1], w, h, float64(frames)/wall.Seconds(),
					float64(cpu.Microseconds())/1000/frames, float64(render.Microseconds())/1000/frames)
				require.Equal(t, mode == "zero-copy", s.win.GPUZeroCopy())
			})
		}
	}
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

// -- measurement --

func cpuTime() time.Duration {
	var ru syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ru)

	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func TestHostState_PresentDmabuf(t *testing.T) {
	t.Run("PresentDmabufAfterTeardownSkips", func(t *testing.T) {
		win := &Window{host: &hostState{}}
		require.NotPanics(t, func() { win.host.presentDmabuf(win, &dmabufSet{}, 0) })
	})

	t.Run("DmabufPresentCloseStress", func(t *testing.T) {
		win := &Window{host: &hostState{}, vkBack: &dmaFake{}}
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()

			for range 1000 {
				win.host.presentDmabuf(win, &dmabufSet{}, 0)
			}
		}()
		go func() {
			defer wg.Done()

			for range 1000 {
				win.mu.Lock()
				win.vkBack = nil
				win.mu.Unlock()
				win.mu.Lock()
				win.vkBack = &dmaFake{}
				win.mu.Unlock()
			}
		}()
		wg.Wait()
	})
}
