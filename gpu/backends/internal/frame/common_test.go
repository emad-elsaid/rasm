// Tests for the shared cache and helpers.
// SPDX-License-Identifier: GPL-3.0-or-later
package frame

import (
	"math"
	"testing"
	"unsafe"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func TestCacheEvictsOldest(t *testing.T) {
	c := NewCache[int, string](2)
	_, ok := c.Put(1, "a")
	require.False(t, ok)
	c.Put(2, "b")

	ev, ok := c.Put(3, "c")
	require.True(t, ok)
	require.Equal(t, "a", ev)

	_, hit := c.Get(1)
	require.False(t, hit)
	require.Equal(t, 2, c.Len())
}

func TestCacheSkipsDeletedKeys(t *testing.T) {
	c := NewCache[int, string](2)
	c.Put(1, "a")
	c.Put(2, "b")
	c.Delete(1)
	_, ok := c.Put(3, "c")
	require.False(t, ok)
	ev, ok := c.Put(4, "d")
	require.True(t, ok)
	require.Equal(t, "b", ev)
}

func TestCStringStopsAtNUL(t *testing.T) {
	b := []byte("hi\x00junk")
	require.Equal(t, "hi", CString(unsafe.Pointer(&b[0])))
	require.Equal(t, "", CString(nil))
}

func TestMaskRGBA(t *testing.T) {
	require.Equal(t, []byte{7, 7, 7, 7, 9, 9, 9, 9}, MaskRGBA([]byte{7, 9}))
}

func TestPixmapPtrIdentity(t *testing.T) {
	a := &gpu.Pixmap{PX: make([]uint32, 4)}
	b := &gpu.Pixmap{PX: make([]uint32, 4)}
	require.NotEqual(t, PixmapPtr(a), PixmapPtr(b))
	require.Zero(t, PixmapPtr(&gpu.Pixmap{}))
}

func TestCacheReputAfterDelete(t *testing.T) {
	c := NewCache[int, int](2)
	c.Put(1, 1)
	c.Delete(1)

	c.Put(1, 1)
	c.Put(2, 2)
	require.Equal(t, 2, c.Len())

	_, ok := c.Put(3, 3)
	require.True(t, ok)
	_, live := c.Get(2)
	require.True(t, live)
}

func TestImageSourceUVReportsEmptySources(t *testing.T) {
	uv, ok := ImageSourceUV(10, 10, nil)
	require.True(t, ok)
	require.Equal(t, [4]float32{0, 0, 1, 1}, uv)

	for _, src := range [][4]float32{
		{0, 0, 0, 5}, {0, 0, 5, 0}, {20, 0, 5, 5}, {0, 20, 5, 5}, {10, 10, 5, 5},
	} {
		_, ok := ImageSourceUV(10, 10, &src)
		require.False(t, ok, "%v draws nothing on the CPU", src)
	}
	// a negative origin clamps to the edge and keeps its size, as the CPU does
	uv, ok = ImageSourceUV(10, 10, &[4]float32{-9, -9, 4, 4})
	require.True(t, ok)
	require.Equal(t, [4]float32{0, 0, 0.4, 0.4}, uv)
	uv, ok = ImageSourceUV(10, 10, &[4]float32{5, 0, 5, 10})
	require.True(t, ok)
	require.Equal(t, [4]float32{0.5, 0, 1, 1}, uv)
}

func TestMeshIndexRejectsHighBitsBeforeNarrowing(t *testing.T) {
	for _, v := range []uint32{3, 0x80000000, math.MaxUint32} {
		_, ok := meshIndex(v, 3)
		require.False(t, ok, "%#x", v)
	}
	i, ok := meshIndex(2, 3)
	require.True(t, ok)
	require.Equal(t, 2, i)
}

func TestMeshSkipsInvalidTriangles(t *testing.T) {
	var b Builder
	b.Begin(8, 8)
	vtx := []gpu.MeshVertex{{X: 0, Y: 0}, {X: 4, Y: 0}, {X: 0, Y: 4}}
	require.NotPanics(t, func() {
		b.Mesh(vtx, []uint32{0, 1, math.MaxUint32, 0x80000000, 1, 2}, BlankTexture, 0, 0)
	})
	require.Empty(t, b.Draws(), "a mesh of only invalid triangles leaves no empty draw")
	b.Mesh(vtx, []uint32{0, 1, 2}, BlankTexture, 0, 0)
	require.Len(t, b.Draws(), 1)
	require.Equal(t, 3, b.Draws()[0].Count)
}

func TestSetFontKeepsEverySemanticFlag(t *testing.T) {
	var b Builder
	all := gpu.FontBold | gpu.FontItalic | gpu.FontUnderline | gpu.FontHanJA
	b.SetFont("Test", all)
	require.Equal(t, all, b.FontFlags())
	b.SetFont("Test", all|1<<30)
	require.Equal(t, all, b.FontFlags(), "unknown bits are still dropped")
}

func TestGlyphAtlasSizeArithmeticCannotOverflow(t *testing.T) {
	a := NewGlyphAtlas(1 << 40)
	require.Equal(t, MaxAtlasSize, a.Size)
	require.NotPanics(t, func() {
		_, ok := a.Add(GlyphKey{}, nil, math.MaxInt, math.MaxInt)
		require.False(t, ok)
		_, ok = a.Add(GlyphKey{R: 1}, make([]byte, 4), 2, 2)
		require.True(t, ok)
	})
	a.Size = math.MaxInt // a corrupted atlas still fails closed
	_, ok := a.Add(GlyphKey{R: 2}, make([]byte, 4), 2, 2)
	require.False(t, ok)
	_, ok = newAtlasPage(math.MaxInt)
	require.False(t, ok)
}

func TestCacheEvictionAndDeleteDropKeys(t *testing.T) {
	c := NewCache[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)

	ev, ok := c.Put("c", 3)
	require.True(t, ok)
	require.Equal(t, 1, ev)
	require.Equal(t, 2, c.Len())

	c.Delete("b")
	require.Equal(t, 1, c.Len())
	_, ok = c.Get("b")
	require.False(t, ok)

	c.Put("d", 4)
	c.Put("e", 5)
	require.Equal(t, 2, c.Len())
	// the order slice never keeps keys that left the cache
	require.Len(t, c.order, 2)

	for _, k := range c.order[:cap(c.order)][len(c.order):] {
		require.Empty(t, k, "vacated order slots are cleared")
	}
}

func TestCachePutEvictionClearsTheVacatedSlot(t *testing.T) {
	c := NewCache[string, int](2)
	c.order = make([]string, 0, 8) // room to append in place, keeping one backing array
	c.Put("a", 1)
	c.Put("b", 2)
	back := c.order[:cap(c.order)]
	require.Equal(t, "a", back[0])
	c.Put("c", 3)
	require.Equal(t, "", back[0], "the evicted key must not stay reachable through the backing array")
	require.Equal(t, []string{"b", "c"}, c.order)
}
