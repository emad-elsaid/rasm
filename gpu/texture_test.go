// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"bytes"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewTextureWithBudget(t *testing.T) {
	require.Nil(t, NewTextureWithBudget(3, 3, nil, 0, 32))
	require.NotNil(t, NewTextureWithBudget(8, 1, nil, 0, 32))
	require.NotNil(t, NewTexture(3, 3, nil, 0))
}

func TestNewTexture(t *testing.T) {
	t.Run("independent pixels and generations", func(t *testing.T) {
		pixels := []byte{1, 2, 3, 4}
		a := NewTexture(1, 1, pixels, 0)
		b := NewTexture(1, 1, pixels, 0)

		pixels[0] = 9
		require.True(t, a.Update(0, 0, 1, 1, pixels, 0))
		a.Free()

		_, _, data, gen, ok := b.Data()
		require.True(t, ok)
		require.Equal(t, []byte{1, 2, 3, 4}, data)
		require.Equal(t, uint32(1), gen)
	})

	t.Run("TextureLifecycle", func(t *testing.T) {
		white := bytes.Repeat([]byte{255, 0, 0, 255}, 4*4)

		id := NewTexture(4, 4, white, 0)
		require.NotNil(t, id)

		w, h, ok := id.Size()
		require.True(t, ok)
		require.Equal(t, 4, w)
		require.Equal(t, 4, h)

		id.Free()

		_, _, ok = id.Size()
		require.False(t, ok)

		next := NewTexture(4, 4, white, 0)
		require.NotSame(t, next, id)
		require.False(t, id.Update(0, 0, 4, 4, white, 0))
		next.Free()
	})

	t.Run("TextureByteBudget", func(t *testing.T) {
		for _, size := range [][2]int{{16385, 1}, {1, 32768}} {
			w, h := size[0], size[1]
			id := NewTexture(w, h, nil, 0)
			require.NotNil(t, id)

			pixel := []byte{1, 2, 3, 4}
			require.True(t, id.Update(w-1, h-1, 1, 1, pixel, 0))

			_, _, data, _, ok := id.Data()
			require.True(t, ok)
			require.Equal(t, pixel, data[len(data)-4:])
			id.Free()
		}

		require.Zero(t, NewTexture(math.MaxInt, math.MaxInt, nil, 0))
		require.Zero(t, NewTexture(16385, 16384, nil, 0))
		require.Equal(t, 1<<30, TextureBytes(32768, 8192))
	})

	t.Run("TextureExtremeGeometryNoPanic", func(t *testing.T) {
		// the old product overflowed int; the source is too short, not a panic
		require.NotPanics(t, func() {
			NewTexture(2, 2, make([]byte, 4), math.MaxInt)
		})

		id := NewTexture(2, 2, nil, 0)

		require.NotPanics(t, func() {
			id.Update(0, 0, 1, 2, make([]byte, 8), math.MaxInt)
		})
		// one visible column of a huge block: the source is too short
		require.True(t, id.Update(-1000, -1000, 1001, 1001, make([]byte, 4), 4))

		// a single row does not read pitch at all
		one := NewTexture(1, 1, []byte{1, 2, 3, 4}, 100)
		require.Equal(t, []byte{1, 2, 3, 4}, one.rgba)
		one.Free()
		id.Free()
	})
}

func TestTexture_Update(t *testing.T) {
	t.Run("TextureUpdateClips", func(t *testing.T) {
		id := NewTexture(4, 4, nil, 0) // transparent
		require.NotNil(t, id)

		// a 2x2 block at (-1,-1): only (0,0) of the texture is written
		quad := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
		require.True(t, id.Update(-1, -1, 2, 2, quad, 8))
		require.Equal(t, []byte{13, 14, 15, 16}, id.rgba[0:4]) // source moved by both x and y
		require.Equal(t, make([]byte, 4), id.rgba[4:8])

		// fully outside: a no-op that still succeeds
		require.True(t, id.Update(10, 10, 2, 2, quad, 8))
		require.False(t, (*Texture)(nil).Update(0, 0, 1, 1, quad, 8))
		id.Free()
	})

	t.Run("TextureUpdateGeneration", func(t *testing.T) {
		id := NewTexture(4, 4, nil, 0)
		gen := id.gen

		require.True(t, id.Update(0, 0, 1, 1, []byte{9, 9, 9, 9}, 4))
		require.Equal(t, gen+1, id.gen)
		require.Equal(t, []byte{9, 9, 9, 9}, id.rgba[:4])
		// x and y differ: the vertical bound must use y, not x
		require.True(t, id.Update(1, 2, 1, 1, []byte{9, 9, 9, 9}, 4))
		require.Equal(t, []byte{9, 9, 9, 9}, id.rgba[36:40])
		// clipped at the bottom edge
		require.True(t, id.Update(3, 3, 4, 4, []byte{9, 9, 9, 9}, 16))
		require.Equal(t, []byte{9, 9, 9, 9}, id.rgba[60:])
		id.Free()
	})

	t.Run("TextureUpdateSurvivesHugeGeometry", func(t *testing.T) {
		id := NewTexture(2, 2, nil, 0)
		px := make([]byte, 16)

		require.NotPanics(t, func() {
			require.True(t, id.Update(math.MaxInt, 0, 1, 1, px, 0))
			require.True(t, id.Update(0, 0, math.MaxInt, math.MaxInt, px, 0))
			require.True(t, id.Update(math.MinInt, math.MinInt, math.MaxInt, math.MaxInt, px, 4))
		})

		_, _, _, gen, _ := id.Data()
		require.Equal(t, uint32(1), gen, "a rejected copy does not advance the generation")
		require.True(t, id.Update(1, 1, 1, 1, px, 0))

		_, _, _, gen, _ = id.Data()
		require.Equal(t, uint32(2), gen)
	})
}

func TestTexture_Data(t *testing.T) {
	src := []byte{
		255, 0, 0, 128, 0, 255, 0, 255,
		0, 0, 255, 64, 255, 255, 255, 0,
	}
	id := NewTexture(2, 2, src, 0)
	require.NotNil(t, id)

	w, h, data, gen, ok := id.Data()
	require.True(t, ok)
	require.Equal(t, 2, w)
	require.Equal(t, 2, h)
	require.Equal(t, src, data)

	up := []byte{9, 8, 7, 6}
	require.True(t, id.Update(1, 1, 1, 1, up, 0))

	_, _, data, gen2, ok := id.Data()
	require.True(t, ok)
	require.Greater(t, gen2, gen)
	require.Equal(t, up, data[(1*2+1)*4:(1*2+1)*4+4])

	_, _, _, _, ok = (*Texture)(nil).Data()
	require.False(t, ok)

	_, _, _, _, ok = new(Texture).Data()
	require.False(t, ok)
}
