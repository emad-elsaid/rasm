//go:build live

// SPDX-License-Identifier: GPL-3.0-or-later

package win32

import (
	"errors"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func TestWindow_RunFor(t *testing.T) {
	t.Setenv("RASM_GPU", "software")

	input := textfield.New("", "", textfield.Opt{})
	ctx := rasm.NewContext(input)

	defer ctx.Free()

	prev := ctx.Host
	w, err := NewWindow("Win32 test", ctx, 300, 140)
	require.NoError(t, err)

	defer w.Free()

	checkInitialFrame(t, w, ctx)

	var (
		frames int
		thread uint32
	)

	w.SetCallbacks(rasm.WindowCallbacks{
		OnClose: func(any, rasm.HostWindow) bool { return false },
		OnFrame: func(any, rasm.HostWindow) {
			frames++

			thread = windows.GetCurrentThreadId()

			w.Quit()
		},
	})

	_, _, _ = w.class.user.NewProc("SendMessageW").Call(w.hwnd, 0x10, 0, 0)
	require.True(t, w.IsOpen())

	stopped := w.After(0, func() { t.Error("stopped timer fired") })
	stopped.Stop()

	go w.After(20*time.Millisecond, func() { w.RequestFrame(true) })

	require.NoError(t, w.RunFor(time.Second))
	require.Equal(t, 1, frames)
	require.Equal(t, windows.GetCurrentThreadId(), thread)

	failure := errors.New("paint failed")

	ctx.OnRenderError = func(err error) { t.Errorf("unexpected recovery: %v", err) }

	w.Raster().AttachSink(&gpu.FuncSink{EndFrameFunc: func() error { return failure }})
	w.After(0, func() {
		w.SetSize(370, 180)

		_, _, _ = w.class.user.NewProc("SendMessageW").Call(w.hwnd, 0xf, 0, 0)
	})
	require.ErrorIs(t, w.RunFor(time.Second), failure)

	w.Raster().DetachSink()
	w.Free()
	require.False(t, w.IsOpen())
	require.Equal(t, prev, ctx.Host)
}

func checkInitialFrame(t *testing.T, w *Window, ctx *rasm.Context) {
	t.Helper()
	w.Show()
	require.NoError(t, w.RunFor(80*time.Millisecond))
	require.Positive(t, w.Frames())
	require.Same(t, w, ctx.Host)
	require.InDelta(t, ctx.Scale(), float32(w.dpi)/96, 0)

	w.Resize(340, 160)
	w.Pump()
	require.Equal(t, 340, w.Raster().Width())
	require.Equal(t, 160, w.Raster().Height())
}

func TestWindow_Input(t *testing.T) {
	input := textfield.New("", "", textfield.Opt{})
	ctx := rasm.NewContext(input)

	defer ctx.Free()

	w, err := NewWindow("Win32 input", ctx, 300, 140)
	require.NoError(t, err)

	defer w.Free()

	w.Show()
	w.Pump()

	send := w.class.user.NewProc("SendMessageW")
	pos := uintptr(20 | 70<<16)

	_, _, _ = send.Call(w.hwnd, 0x201, 1, pos)
	_, _, _ = send.Call(w.hwnd, 0x2a3, 0, 0)

	require.Equal(t, 20, ctx.PointerX)

	_, _, _ = send.Call(w.hwnd, 0x202, 0, pos)

	require.Same(t, &input.Base, ctx.Focus)
	require.Nil(t, ctx.Grab)

	_, _, _ = w.class.post.Call(w.hwnd, 0x100, 'X', 0x2d0001)
	_, _, _ = w.class.post.Call(w.hwnd, 0x101, 'X', 0xc02d0001)
	w.Pump()
	require.NotNil(t, input.Edit)
	require.Equal(t, "x", input.Edit.Text)
	require.Empty(t, ctx.HeldKey())

	_, _, _ = send.Call(w.hwnd, 0x102, 0xd83d, 1)
	_, _, _ = send.Call(w.hwnd, 0x102, 0xde80, 1)

	require.Equal(t, "x🚀", input.Edit.Text)

	_, _, _ = send.Call(w.hwnd, 0x102, '!', 0x20001)
	_, _, _ = send.Call(w.hwnd, 0x101, '1', 0xc0020001)

	require.Empty(t, ctx.HeldKey())
}

func TestWindow_Key(t *testing.T) {
	ctx := rasm.NewContext(textfield.New("", "", textfield.Opt{}))
	defer ctx.Free()

	w, err := NewWindow("Shortcut repeat", ctx, 240, 120)
	require.NoError(t, err)

	defer w.Free()

	w.Show()
	w.Pump()

	send := w.class.user.NewProc("SendMessageW")

	_, _, _ = send.Call(w.hwnd, 0x102, '!', 0x20001)

	var (
		state    [256]byte
		get, set func(*[256]byte) int32
	)

	purego.RegisterFunc(&get, w.class.user.NewProc("GetKeyboardState").Addr())
	purego.RegisterFunc(&set, w.class.user.NewProc("SetKeyboardState").Addr())
	require.NotZero(t, get(&state))

	restore := state
	defer set(&restore)

	state[0x11] = 0x80
	require.NotZero(t, set(&state))

	_, _, _ = send.Call(w.hwnd, 0x100, '1', 0x40020001)

	require.Equal(t, "1", ctx.HeldKey())

	_, _, _ = send.Call(w.hwnd, 0x101, '1', 0xc0020001)

	require.Empty(t, ctx.HeldKey())
}

func TestWindow_Present(t *testing.T) {
	t.Setenv("RASM_GPU", "software")

	ctx := rasm.NewContext(textfield.New("", "", textfield.Opt{}))

	defer ctx.Free()

	w, err := NewWindow("GDI pixels", ctx, 240, 120)
	require.NoError(t, err)

	defer w.Free()

	w.Show()
	w.Pump()

	r := w.Raster()

	r.Pixels()[10*r.Width()+12] = 0xff123456
	require.NoError(t, w.Present(nil, r))

	dc, _, _ := w.class.getDC.Call(w.hwnd)

	defer func() { _, _, _ = w.class.releaseDC.Call(w.hwnd, dc) }()

	color, _, _ := windows.NewLazySystemDLL("gdi32.dll").NewProc("GetPixel").Call(dc, 12, 10)
	require.Equal(t, uintptr(0x563412), color)
}

func TestWindow_Free(t *testing.T) {
	first := rasm.NewContext(textfield.New("", "", textfield.Opt{}))
	defer first.Free()

	second := rasm.NewContext(textfield.New("", "", textfield.Opt{}))

	defer second.Free()

	rt := NewRuntime()
	a, err := rt.NewWindow("First", first, 240, 120)
	require.NoError(t, err)

	defer a.Free()

	b, err := rt.NewWindow("Second", second, 240, 120)
	require.NoError(t, err)

	defer b.Free()

	a.Show()
	b.Show()
	require.Equal(t, 2, a.Pump())
	require.Positive(t, b.Frames())

	done := make(chan int)

	go func() {
		a.Free()

		done <- a.Pump()
	}()

	require.Zero(t, <-done)
	require.True(t, a.IsOpen())
	a.Free()
	require.Equal(t, 1, b.Pump())

	before := b.Frames()
	require.NoError(t, b.RenderNow())
	require.Greater(t, b.Frames(), before)
	b.Free()

	require.Nil(t, rt.thread)
}
