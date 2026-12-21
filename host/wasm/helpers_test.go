// SPDX-License-Identifier: GPL-3.0-or-later
// The DOM mapping helpers run off the browser too, so they are tested here.
package wasm

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/stretchr/testify/require"
)

func TestModsFor(t *testing.T) {
	require.Equal(t, 0, modsFor(false, false, false, false))
	require.Equal(t, rasm.Shift, modsFor(true, false, false, false))
	require.Equal(t, rasm.Ctrl, modsFor(false, true, false, false))
	require.Equal(t, rasm.Ctrl, modsFor(false, false, false, true))
	require.Equal(t, rasm.Shift|rasm.Ctrl|rasm.Alt, modsFor(true, true, true, false))
}

func TestKeysymName(t *testing.T) {
	cases := []struct {
		name  string
		code  string
		key   string
		shift bool
		want  string
	}{
		{"enter", "Enter", "Enter", false, "Return"},
		{"numpad enter", "NumpadEnter", "Enter", false, "KP_Enter"},
		{"backspace", "Backspace", "Backspace", false, "BackSpace"},
		{"tab", "Tab", "Tab", false, "Tab"},
		{"shift tab", "Tab", "Tab", true, "ISO_Left_Tab"},
		{"escape", "Escape", "Escape", false, "Escape"},
		{"arrow", "ArrowLeft", "ArrowLeft", false, "Left"},
		{"page up is Prior", "PageUp", "PageUp", false, "Prior"},
		{"page down is Next", "PageDown", "PageDown", false, "Next"},
		{"space", "Space", " ", false, "space"},
		{"shift", "ShiftLeft", "Shift", false, "Shift_L"},
		{"command", "MetaLeft", "Meta", false, "Super_L"},
		{"letter", "KeyA", "a", false, "a"},
		{"shifted letter", "KeyA", "A", true, "A"},
		{"digit", "Digit1", "1", false, "1"},
		{"minus", "Minus", "-", false, "minus"},
		{"shifted minus", "Minus", "_", true, "underscore"},
		{"equal", "Equal", "=", false, "equal"},
		{"numpad digit", "Numpad5", "5", false, "KP_5"},
		{"numpad add", "NumpadAdd", "+", false, "KP_Add"},
		{"function", "F12", "F12", false, "F12"},
		{"dead key", "KeyA", "Dead", false, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, keysymName(c.code, c.key, c.shift))
		})
	}
}

func TestKeyText(t *testing.T) {
	require.Equal(t, "a", keyText("a", 0))
	require.Equal(t, "é", keyText("é", 0))
	require.Equal(t, " ", keyText(" ", 0))
	require.Equal(t, "A", keyText("A", rasm.Shift))
	require.Equal(t, "", keyText("a", rasm.Ctrl))
	require.Equal(t, "é", keyText("é", rasm.Ctrl|rasm.Alt), "AltGr types")
	require.Equal(t, "", keyText("Enter", 0))
	require.Equal(t, "", keyText("Shift", 0))
}

func TestWheelPixels(t *testing.T) {
	require.Equal(t, float32(120), wheelPixels(120, 0, 600))
	require.Equal(t, float32(-3*16), wheelPixels(-3, 1, 600))
	require.Equal(t, float32(2*600), wheelPixels(2, 2, 600))
}

func TestCanvasXY(t *testing.T) {
	x, y := canvasXY(110, 60, 10, 20, 500, 300, 1000, 600)
	require.Equal(t, 200, x)
	require.Equal(t, 80, y)

	x, y = canvasXY(0, 0, 0, 0, 0, 0, 800, 600)
	require.Equal(t, 0, x)
	require.Equal(t, 0, y)

	x, y = canvasXY(-5.4, -5.6, 0, 0, 100, 100, 200, 200)
	require.Equal(t, -11, x)
	require.Equal(t, -11, y)
}

func TestRgbaRect(t *testing.T) {
	t.Run("RGBARect", func(t *testing.T) {
		pix := []uint32{
			0x00123456, 0x00ffffff,
			0x00000000, 0x00ff0000,
		}
		dst := make([]byte, 2*2*4)
		rgbaRect(pix, 2, 0, 0, 2, 2, dst, false)
		require.Equal(t, []byte{0x12, 0x34, 0x56, 0xff, 0xff, 0xff, 0xff, 0xff}, dst[:8])
		require.Equal(t, []byte{0, 0, 0, 0xff, 0xff, 0, 0, 0xff}, dst[8:])
	})

	t.Run("RGBARectAlpha", func(t *testing.T) {
		pix := []uint32{
			0x00000000, 0x80400000,
			0xffffffff, 0xffffffff,
		}
		dst := make([]byte, 2*2*4)
		rgbaRect(pix, 2, 0, 0, 2, 2, dst, true)
		require.Equal(t, []byte{0, 0, 0, 0}, dst[:4], "transparent stays clear")
		require.Equal(t, byte(128), dst[4+3])
		require.Equal(t, byte(128), dst[4], "premultiplied red is unpremultiplied")
		require.Equal(t, []byte{255, 255, 255, 255}, dst[8:12])
	})

	t.Run("RGBARectOffsetAndStride", func(t *testing.T) {
		pix := []uint32{
			0x00ffffff, 0x00ffffff, 0x00ffffff,
			0x00ffffff, 0x00010203, 0x00ffffff,
		}
		dst := make([]byte, 4)
		rgbaRect(pix, 3, 1, 1, 1, 1, dst, false)
		require.Equal(t, []byte{0x01, 0x02, 0x03, 0xff}, dst)
	})
}

func TestImageRowOffsets(t *testing.T) {
	// a 2x2 rect at (1,1) in a 4x3 stride: rows are 4 pixels apart
	require.Equal(t, []int{20, 36}, imageRowOffsets(1, 1, 2, 4))

	// the rect's rows land where the full frame has them, not contiguously
	stride, x, y, w, h := 6, 1, 1, 3, 2

	full := make([]byte, stride*4*4)
	for i := range full {
		full[i] = byte(i % 251)
	}

	dst := append([]byte(nil), full...)

	src := make([]byte, w*h*4)
	for row := range h {
		copy(src[row*w*4:], full[((y+row)*stride+x)*4:((y+row)*stride+x+w)*4])
	}

	for row, off := range imageRowOffsets(x, y, h, stride) {
		copy(dst[off:off+w*4], src[row*w*4:(row+1)*w*4])
	}

	require.Equal(t, full, dst, "the rect copies row by row at its stride offset")
}

func TestCanvasCursor(t *testing.T) {
	seen := map[string]bool{}

	for k := rasm.CursorDefault; k <= rasm.CursorProgress; k++ {
		name := canvasCursor(k)
		require.NotEmpty(t, name)
		require.False(t, seen[name], "cursor %d repeats %q", k, name)

		seen[name] = true
	}

	require.Equal(t, "default", canvasCursor(-1))
	require.Equal(t, "default", canvasCursor(rasm.CursorProgress+1))
}

func TestWheelDevicePixels(t *testing.T) {
	require.Equal(t, float32(20), wheelDevicePixels(10, 0, 500, 2))
	require.Equal(t, float32(32), wheelDevicePixels(1, 1, 500, 2))
	require.Equal(t, float32(500), wheelDevicePixels(1, 2, 500, 2), "page deltas are already device pixels")
}

func TestIsPasteChord(t *testing.T) {
	require.True(t, isPasteChord("v", rasm.Ctrl, false))
	require.True(t, isPasteChord("V", modsFor(false, false, false, true), false), "Command-V")
	require.False(t, isPasteChord("v", 0, false))
	require.False(t, isPasteChord("v", rasm.Ctrl, true))
	require.False(t, isPasteChord("c", rasm.Ctrl, false))
}
