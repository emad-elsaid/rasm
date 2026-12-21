//go:build linux

// X11 host mapping tests; live ones need DISPLAY.
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"encoding/binary"
	"os"
	"sync"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/jezek/xgb/xproto"
	"github.com/stretchr/testify/require"
)

func TestApplySizeHints(t *testing.T) {
	const (
		flags = 0
		minW  = 5
		minH  = 6
		maxW  = 7
		maxH  = 8
	)

	t.Run("minsize", func(t *testing.T) {
		h := make([]int32, 18)
		applySizeHints("minsize", 120, 90, 2, 64, 64, h)
		require.Equal(t, int32(sizeHintPMinSize), h[flags])
		require.Equal(t, int32(240), h[minW])
		require.Equal(t, int32(180), h[minH])
		require.Zero(t, h[maxW])
	})

	t.Run("maxsize", func(t *testing.T) {
		h := make([]int32, 18)
		applySizeHints("maxsize", 200, 150, 1, 64, 64, h)
		require.Equal(t, int32(sizeHintPMaxSize), h[flags])
		require.Equal(t, int32(200), h[maxW])
		require.Equal(t, int32(150), h[maxH])
		require.Zero(t, h[minW])
	})

	t.Run("resizable both", func(t *testing.T) {
		h := make([]int32, 18)
		applySizeHints("resizable", 1, 1, 1, 64, 64, h)
		require.Zero(t, h[flags])
	})

	t.Run("resizable height only", func(t *testing.T) {
		h := make([]int32, 18)
		applySizeHints("resizable", 1, 0, 1, 80, 90, h)
		require.Equal(t, int32(sizeHintPMinSize|sizeHintPMaxSize), h[flags])
		require.Equal(t, int32(1), h[minW])
		require.Equal(t, int32(1<<15), h[maxW])
		require.Equal(t, int32(90), h[minH])
		require.Equal(t, int32(90), h[maxH])
	})

	t.Run("fixed", func(t *testing.T) {
		h := make([]int32, 18)
		applySizeHints("resizable", 0, 0, 1, 80, 90, h)
		require.Equal(t, int32(80), h[minW])
		require.Equal(t, int32(80), h[maxW])
		require.Equal(t, int32(90), h[minH])
		require.Equal(t, int32(90), h[maxH])
	})
}

func TestWmState(t *testing.T) {
	require.Equal(t, 0, wmState(-1))
	require.Equal(t, 0, wmState(0))
	require.Equal(t, 1, wmState(1))
	require.Equal(t, 2, wmState(2.9))
	require.Equal(t, 3, wmState(3))
	require.Equal(t, 3, wmState(9))
}

func TestOpacityValue(t *testing.T) {
	v, ok := opacityValue(0.5)
	require.True(t, ok)
	require.Equal(t, uint32(0x80000000), v)

	v, ok = opacityValue(0)
	require.True(t, ok)
	require.Zero(t, v)

	v, ok = opacityValue(-2)
	require.True(t, ok)
	require.Zero(t, v)

	_, ok = opacityValue(1)
	require.False(t, ok)

	_, ok = opacityValue(3)
	require.False(t, ok)
}

func TestMotifHintBytes(t *testing.T) {
	shown := motifHintBytes(true)
	require.Len(t, shown, 16)
	require.Equal(t, uint32(1<<1), binary.LittleEndian.Uint32(shown[0:]))
	require.Equal(t, uint32(1), binary.LittleEndian.Uint32(shown[8:]))

	hidden := motifHintBytes(false)
	require.Zero(t, binary.LittleEndian.Uint32(hidden[8:]))
}

func TestWindow_WMGet(t *testing.T) {
	t.Run("X11WMGetNoWindow", func(t *testing.T) {
		saveHost(t)
		hostMu.Lock()

		hostScreenW, hostScreenH, hostScale = 1920, 1080, 1.25
		hostMu.Unlock()

		var nilWin *Window

		w, h, ok := nilWin.WMGet("screen")
		require.True(t, ok)
		require.Equal(t, float64(1920), w)
		require.Equal(t, float64(1080), h)

		s, _, ok := nilWin.WMGet("scale")
		require.True(t, ok)
		require.Equal(t, 1.25, s)

		_, _, ok = nilWin.WMGet("pointer")
		require.False(t, ok)
	})

	if !coretest.Live {
		return
	}

	t.Run("X11WMLive", func(t *testing.T) {
		if os.Getenv("DISPLAY") == "" || !Supported() {
			t.Fatal("no X11 display")
		}

		t.Setenv("RASM_UI_SCALE", "1")

		ctx := rasm.NewContext(column.New(column.Opt{}))
		win, err := NewWindow("wm test", ctx, 64, 64)
		require.NoError(t, err)
		require.NotNil(t, win)

		defer win.Free()

		t.Run("pos", func(t *testing.T) {
			win.WM("pos", 40, 30)

			geo, err := xproto.GetGeometry(win.conn, xproto.Drawable(win.Handle())).Reply()
			require.NoError(t, err)

			// A running manager may own placement; outside one the move must stick.
			if geo.X != 40 || geo.Y != 30 {
				require.True(t, hasWindowManager(win.conn, win.screen.Root),
					"pos ignored without a window manager")
			}
		})

		t.Run("size hints", func(t *testing.T) {
			win.WM("minsize", 120, 90)

			h := getPropertyU32(t, win.conn, xproto.Window(win.Handle()), xproto.AtomWmNormalHints)
			require.Len(t, h, 18)
			require.NotZero(t, h[0]&sizeHintPMinSize)
			require.Equal(t, uint32(120), h[5])
			require.Equal(t, uint32(90), h[6])

			win.WM("maxsize", 200, 150)

			h = getPropertyU32(t, win.conn, xproto.Window(win.Handle()), xproto.AtomWmNormalHints)
			require.NotZero(t, h[0]&sizeHintPMaxSize)
			require.Equal(t, uint32(200), h[7])
			require.Equal(t, uint32(150), h[8])

			win.WM("resizable", 0, 1)

			h = getPropertyU32(t, win.conn, xproto.Window(win.Handle()), xproto.AtomWmNormalHints)
			require.Equal(t, uint32(64), h[5])
			require.Equal(t, uint32(64), h[7])
			require.Equal(t, uint32(1), h[6])
			require.Equal(t, uint32(1<<15), h[8])
		})

		t.Run("override", func(t *testing.T) {
			win.WM("override", 1, 0)

			m := getPropertyU32(t, win.conn, xproto.Window(win.Handle()), win.atoms.motifHints)
			require.Len(t, m, 4)
			require.Equal(t, uint32(1<<1), m[0])
			require.Zero(t, m[2])
			win.WM("override", 0, 0)

			m = getPropertyU32(t, win.conn, xproto.Window(win.Handle()), win.atoms.motifHints)
			require.Equal(t, uint32(1), m[2])
		})

		t.Run("alpha", func(t *testing.T) {
			win.WM("alpha", 0.5, 0)

			o := getPropertyU32(t, win.conn, xproto.Window(win.Handle()), win.atoms.netWmOpacity)
			require.Len(t, o, 1)
			require.Equal(t, uint32(0x80000000), o[0])
			win.WM("alpha", 1, 0)

			reply, err := xproto.GetProperty(win.conn, false, xproto.Window(win.Handle()),
				win.atoms.netWmOpacity, xproto.AtomAny, 0, 4).Reply()
			require.NoError(t, err)
			require.Empty(t, reply.Value)
		})

		t.Run("topmost pre-map", func(t *testing.T) {
			win.WM("topmost", 1, 0)

			states := getPropertyU32(t, win.conn, xproto.Window(win.Handle()), win.atoms.netWmState)
			require.Contains(t, states, uint32(win.atoms.stateAbove))
		})

		t.Run("state get", func(t *testing.T) {
			data := make([]byte, 8)
			binary.LittleEndian.PutUint32(data[0:], uint32(win.atoms.stateMaxHorz))
			binary.LittleEndian.PutUint32(data[4:], uint32(win.atoms.stateMaxVert))
			xproto.ChangeProperty(win.conn, xproto.PropModeReplace, xproto.Window(win.Handle()),
				win.atoms.netWmState, xproto.AtomAtom, 32, 2, data)

			state, _, ok := win.WMGet("state")
			require.True(t, ok)
			require.Equal(t, float64(3), state)
		})

		t.Run("queries", func(t *testing.T) {
			w, h, ok := win.WMGet("screen")
			require.True(t, ok)
			require.Greater(t, w, float64(0))
			require.Greater(t, h, float64(0))

			scale, _, ok := win.WMGet("scale")
			require.True(t, ok)
			require.Equal(t, float64(1), scale)

			_, _, ok = win.WMGet("pointer")
			require.True(t, ok)

			_, _, ok = win.WMGet("pos")
			require.True(t, ok)

			_, _, ok = win.WMGet("nonsense")
			require.False(t, ok)

			win.WM("lift", 0, 0)
			win.WM("lower", 0, 0)
			win.WM("focus", 0, 0)
			require.True(t, win.IsOpen())
		})

		t.Run("transparent", func(t *testing.T) {
			if _, ok := findARGBVisual(win.screen); !ok {
				t.Fatal("no 32-bit ARGB visual")
			}

			win.Show()
			waitViewable(t, win)

			before := win.Handle()
			win.WM("transparent", 1, 0)
			require.NotEqual(t, before, win.Handle())
			waitViewable(t, win)

			win.mu.Lock()

			depth := win.depth
			win.mu.Unlock()
			require.Equal(t, 32, depth)
			require.True(t, win.Raster().Alpha())
			// The 32-bit PutImage path presents a mapped ARGB window.
			win.Show()
			require.NoError(t, win.RenderNow())
			require.True(t, win.IsOpen())
			require.Greater(t, win.Frames(), 0)

			win.WM("transparent", 0, 0)
			win.mu.Lock()

			depth = win.depth
			win.mu.Unlock()
			require.Equal(t, 24, depth)
			require.False(t, win.Raster().Alpha())
		})
	})

	t.Run("WMGetWithoutWindowLive", func(t *testing.T) {
		if os.Getenv("DISPLAY") == "" || !Supported() {
			t.Fatal("no X11 display")
		}

		hostMu.Lock()

		oldW, oldH, oldS := hostScreenW, hostScreenH, hostScale

		hostScreenW, hostScreenH = 0, 0
		hostDisplayOnce = sync.Once{}
		hostMu.Unlock()

		defer func() {
			hostMu.Lock()

			hostScreenW, hostScreenH, hostScale = oldW, oldH, oldS
			hostMu.Unlock()
		}()

		w, h, ok := (*Window)(nil).WMGet("screen")
		require.True(t, ok)
		require.Greater(t, w, float64(0))
		require.Greater(t, h, float64(0))
	})
}
