// Tests for the shared cache and helpers.
// SPDX-License-Identifier: GPL-3.0-or-later
package frame

import (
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
