// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRaster_StreamText(t *testing.T) {
	const W, H = 80, 40

	src := NewRaster(W, H)
	dst := NewRaster(W, H)
	ss := NewSoftwareBackend(dst)

	ss.NoText = true
	src.AttachSink(ss.Sink())

	src.BeginFrame(W, H)

	ok := src.DrawText(4, 20, "sink", 14, [4]float32{1, 1, 1, 1})
	require.NoError(t, src.EndFrame())
	src.DetachSink()

	require.True(t, ok)
	require.Equal(t, 1, ss.Stats().Texts)

	for _, v := range dst.Pixels() { // no glyphs built in: nothing drawn
		require.Zero(t, v)
	}
}

func TestRaster_StreamMesh(t *testing.T) {
	var events []string

	cur := [4]int{}
	r := NewRaster(64, 64)
	r.AttachSink(&FuncSink{
		ScissorFunc: func(x, y, w, h int) {
			cur = [4]int{x, y, w, h}
			events = append(events, fmt.Sprintf("scissor:%d,%d,%d,%d", x, y, w, h))
		},
		TrianglesFunc: func(co [][2]float32, col [][4]float32) {
			events = append(events, "tris")
			if cur != [4]int{10, 10, 20, 20} {
				events = append(events, fmt.Sprintf("WRONG:%v", cur))
			}
		},
	})

	r.BeginFrame(64, 64)
	r.SetClip(0, 0, 64, 64)

	mv := []MeshVertex{
		{0, 0, 0, 0, 0xFFFFFFFF},
		{40, 0, 0, 0, 0xFFFFFFFF},
		{40, 40, 0, 0, 0xFFFFFFFF},
		{0, 40, 0, 0, 0xFFFFFFFF},
	}
	mi := []uint16{0, 1, 2, 0, 2, 3}
	clip := [4]float32{10, 10, 30, 30}
	r.Mesh(mv, mi, nil, 0, &clip, 0, 0)
	require.NoError(t, r.EndFrame())
	r.DetachSink()

	require.Equal(t, []string{
		"scissor:0,0,0,0", // SetClip full frame
		"scissor:10,10,20,20",
		"tris",
		"scissor:0,0,0,0", // restored raster clip
	}, events)
}

func TestRaster_StreamImage(t *testing.T) {
	var tris int

	r := NewRaster(32, 32)
	r.AttachSink(&FuncSink{TrianglesFunc: func(co [][2]float32, col [][4]float32) { tris++ }})
	r.BeginFrame(32, 32)
	r.DrawImage(4, 4, 16, 16, &Pixmap{W: 2, H: 2, Format: PixmapARGB, PX: nil}, nil, 1, 0)
	r.DrawImage(4, 4, 16, 16, &Pixmap{
		W: 2, H: 2, Format: PixmapARGB,
		PX: []uint32{0x00112233, 0x00445566, 0x00778899, 0x00AABBCC},
	}, nil, 1, 0)
	require.NoError(t, r.EndFrame())
	r.DetachSink()
	require.Zero(t, tris, "a transparent or pixel-less image must emit nothing")
}
