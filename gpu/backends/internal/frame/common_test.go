// Tests for the shared cache and helpers.
// SPDX-License-Identifier: GPL-3.0-or-later
package frame

import (
	"testing"
	"unsafe"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func TestCString(t *testing.T) {
	b := []byte("hi\x00junk")
	require.Equal(t, "hi", CString(unsafe.Pointer(&b[0])))
	require.Equal(t, "", CString(nil))
}

func TestMaskRGBA(t *testing.T) {
	require.Equal(t, []byte{7, 7, 7, 7, 9, 9, 9, 9}, MaskRGBA([]byte{7, 9}))
}

func TestPixmapPtr(t *testing.T) {
	a := &gpu.Pixmap{PX: make([]uint32, 4)}
	b := &gpu.Pixmap{PX: make([]uint32, 4)}
	require.NotEqual(t, PixmapPtr(a), PixmapPtr(b))
	require.Zero(t, PixmapPtr(&gpu.Pixmap{}))
}
