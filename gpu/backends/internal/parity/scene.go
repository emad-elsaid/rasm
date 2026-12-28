// SPDX-License-Identifier: GPL-3.0-or-later

// Package parity supplies shared scenes and pixel measurements for backend tests.
package parity

import (
	"fmt"

	"github.com/emad-elsaid/rasm/gpu"
)

// Width and Height are the parity frame dimensions in pixels.
const (
	Width  = 64
	Height = 64
)

// Scene draws primitives, scaled images and fractional-position text.
func Scene(s gpu.Sink) error {
	s.BeginFrame(Width, Height)
	s.ClearRect(0, 0, Width, Height, [4]float32{0.05, 0.05, 0.05, 1})

	flat := [][2]float32{{6, 6}, {40, 6}, {6, 40}}
	red := [4]float32{1, 0, 0, 1}
	s.Triangles(flat, [][4]float32{red, red, red})

	grad := [][2]float32{{40, 6}, {58, 6}, {58, 24}}
	s.Triangles(grad, [][4]float32{
		{0, 0, 1, 1}, {0, 1, 0, 1}, {1, 0, 1, 1},
	})

	s.Points([][2]float32{{18, 18}}, [][4]float32{{1, 1, 0, 1}}, 6)

	s.Lines([][2]float32{{6, 48}, {58, 48}},
		[][4]float32{{0, 1, 0, 1}, {0, 1, 0, 1}})

	img := &gpu.Pixmap{W: 2, H: 2, PX: []uint32{
		0xFFFF0000, 0xFF00FF00, 0xFF0000FF, 0xFFFFFFFF,
	}}
	s.Image(30, 36, 8, 8, img, nil, 1, gpu.ImageNearest)
	s.Image(40, 38, 8, 8, img, nil, 0.5, gpu.ImageNearest)

	s.Text(6.4, 60.3, "Ag", 9, [4]float32{1, 1, 1, 1})
	s.Font("", int(gpu.TextSnap|gpu.TextLCD))
	s.Text(25, 61, "li", 13, [4]float32{0.85, 0.4, 1, 0.75})
	s.Font("", 0)
	s.Text(40, 60, "a", 9, [4]float32{1, 1, 1, 1})

	return s.EndFrame()
}

// RoundedBoxes exercises fractional coverage, layer order, gradients and scissor changes.
func RoundedBoxes(r *gpu.Raster) error {
	r.SetAlpha(true)
	r.BeginFrame(Width, Height)
	r.Clear(0, 0, Width, Height)
	r.RoundRect(2.25, 1.75, 38.5, 23, 8, [4]float32{0.8, 0.4, 0.1, 0.75})
	r.RoundRect(44, 3, 17, 17, 12, [4]float32{0.4, 0.5, 1, 1})

	box := gpu.WidgetBase{
		Rect: [4]float32{8, 15, 48, 21}, Rad: 8, Radi: 4, Pixelsize: 1.5,
		Corners: gpu.CornerTopLeft | gpu.CornerBottomRight,
		Inner1:  [4]float32{0.3, 0.8, 0.6, 0.7}, Inner2: [4]float32{1, 0.2, 0.2, 0.25},
		Outline: [4]float32{0.2, 0.3, 1, 0.8}, Emboss: [4]float32{1, 1, 1, 0.45},
	}
	r.WidgetBase(&box)
	r.FillRect(1, 31, 12, 12, [4]float32{0.1, 0.4, 0.8, 0.7})
	r.SetClip(5, 39, 58, 24)

	box.Rect = [4]float32{1.25, 40.75, 55, 20}
	box.Corners = gpu.CornerTopRight | gpu.CornerBottomLeft
	box.ShadeHorizontal = true
	r.WidgetBase(&box)

	return r.EndFrame()
}

// Probes returns interior samples outside antialiased edges.
func Probes() []struct {
	Name string
	X, Y int
} {
	return []struct {
		Name string
		X, Y int
	}{
		{"flat triangle", 12, 12},
		{"gradient interior", 56, 8},
		{"background", 2, 62},
		{"image red block", 32, 38},
		{"image green block", 35, 38},
		{"image blue block", 32, 42},
		{"image half alpha", 42, 40},
	}
}

// Triangle returns an eight-pixel white triangle for texture lifetime tests.
func Triangle() ([]gpu.MeshVertex, []uint32) {
	return []gpu.MeshVertex{{Col: 0xffffffff}, {X: 8, Col: 0xffffffff}, {Y: 8, Col: 0xffffffff}}, []uint32{0, 1, 2}
}

// Mesh draws nearest, linear, untextured and scissored meshes.
func Mesh(s gpu.Sink, tex *gpu.Texture) error {
	s.BeginFrame(Width, Height)
	s.ClearRect(0, 0, Width, Height, [4]float32{0.05, 0.1, 0.15, 1})

	v := []gpu.MeshVertex{
		{X: 2, Y: 2, U: 0, V: 0, Col: 0xFFFFFFFF},
		{X: 30, Y: 2, U: 1, V: 0, Col: 0xFFFFFFFF},
		{X: 30, Y: 30, U: 1, V: 1, Col: 0x80FFFFFF},
		{X: 2, Y: 30, U: 0, V: 1, Col: 0x80FFFFFF},
	}
	idx := []uint32{0, 1, 2, 0, 2, 3}

	s.Mesh(v, idx, tex, gpu.MeshNearest, 4, 4)
	s.Mesh(v, idx, tex, 0, 22, 20)
	s.Mesh(v, idx, nil, 0, 40, 32)

	s.Scissor(4, 34, 8, 20)
	s.Mesh(v, idx, tex, gpu.MeshNearest, 4, 34)
	s.Scissor(0, 0, 0, 0)

	return s.EndFrame()
}

// Texture returns a 4x2 texture with varying alpha for Mesh.
func Texture() *gpu.Texture {
	return gpu.NewTexture(4, 2, []byte{
		255, 0, 0, 255, 0, 255, 0, 200, 0, 0, 255, 128, 255, 255, 0, 64,
		0, 255, 255, 255, 255, 0, 255, 160, 80, 160, 255, 96, 255, 128, 0, 32,
	}, 0)
}

// TextAtlas draws fractional-pen runs in three styles.
func TextAtlas(s gpu.Sink) error {
	s.BeginFrame(Width, Height)
	s.ClearRect(0, 0, Width, Height, [4]float32{0.05, 0.05, 0.05, 1})

	white := [4]float32{1, 1, 1, 1}

	s.Font("", 0)
	s.Text(3.4, 14.3, "Agy", 13, white)
	s.Font("", gpu.FontBold)
	s.Text(2.2, 32.7, "WjQ", 14, [4]float32{1, 0.8, 0.2, 0.8})
	s.Font("", gpu.FontItalic)
	s.Text(18.5, 54.2, "fi 2", 11, [4]float32{0.4, 0.9, 1, 1})

	s.Font("", 0)

	return s.EndFrame()
}

// Bold draws a run to exercise glyph ink overlap handling.
func Bold(s gpu.Sink, text string) error {
	s.BeginFrame(Width, Height)
	s.ClearRect(0, 0, Width, Height, [4]float32{0.05, 0.05, 0.05, 1})
	s.Font("", gpu.FontBold)
	s.Text(3.4, 30.3, text, 13, [4]float32{1, 1, 1, 1})
	s.Font("", 0)

	return s.EndFrame()
}

// AtlasChurn varies glyphs and pen positions across small atlas pages.
func AtlasChurn(s gpu.Sink, frame int) error {
	white := [4]float32{1, 1, 1, 1}

	s.BeginFrame(96, 64)
	s.ClearRect(0, 0, 96, 64, [4]float32{0, 0, 0, 1})

	for i := range 8 {
		txt := fmt.Sprintf("%c%c", 'A'+i, 'a'+frame)
		s.Text(float32(2+i*11)+float32(frame%3)*0.3, 30, txt, 13, white)
	}

	return s.EndFrame()
}

// MeshChurn draws the supplied texture after filling a three-slot cache.
func MeshChurn(s gpu.Sink, tex *gpu.Texture) error {
	s.BeginFrame(16, 16)
	s.ClearRect(0, 0, 16, 16, [4]float32{0, 0, 0, 1})

	v := []gpu.MeshVertex{
		{X: 0, Y: 0, U: 0, V: 0, Col: 0xFFFFFFFF},
		{X: 16, Y: 0, U: 1, V: 0, Col: 0xFFFFFFFF},
		{X: 16, Y: 16, U: 1, V: 1, Col: 0xFFFFFFFF},
		{X: 0, Y: 16, U: 0, V: 1, Col: 0xFFFFFFFF},
	}

	for range 5 {
		other := gpu.NewTexture(1, 1, []byte{0, 0, 255, 255}, 0)
		s.Mesh(v, []uint32{0, 1, 2}, other, 0, 0, 0)
		other.Free()
	}

	s.Mesh(v, []uint32{0, 1, 2, 0, 2, 3}, tex, gpu.MeshNearest, 0, 0)

	return s.EndFrame()
}
