//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Headless parity against the software raster; skips with the loader
// diagnostic when no Vulkan device is present. The size test pins the
// struct ABI that the purego calls depend on.

package vulkan

import (
	"testing"
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
	"github.com/stretchr/testify/require"
)

func TestBackend_EnsureStaging(t *testing.T) {
	b := headlessBackend(t, Config{})
	defer b.Close()

	require.NoError(t, b.ensureStaging(64))

	create := b.api.createBuffer

	b.api.createBuffer = func(uint64, *bufferCreateInfo, unsafe.Pointer, *uint64) int32 {
		return -2
	}

	defer func() { b.api.createBuffer = create }()

	require.Error(t, b.ensureStaging(128))
	require.Error(t, b.ensureStaging(32))

	b.api.createBuffer = create
	require.NoError(t, b.ensureStaging(32))
	require.NotNil(t, b.staging.ptr)
}

func TestBackend_CopyDmabuf(t *testing.T) {
	b := headlessBackend(t, Config{})
	defer b.Close()

	b.dma.targets = []*dmabufTarget{{w: 1, h: 1}}

	var idle, destroyed bool

	a := b.api
	wait, destroy := a.deviceWaitIdle, a.destroyBuffer

	a.cmdPipelineBarrier = func(uint64, uint32, uint32, uint32, uint32, unsafe.Pointer,
		uint32, unsafe.Pointer, uint32, *imageMemoryBarrier) {
	}
	a.cmdCopyImageToBuffer2 = func(uint64, *copyImageToBufferInfo2) {}
	a.waitForFences = func(uint64, uint32, *uint64, uint32, uint64) int32 { return 2 }
	a.deviceWaitIdle = func(dev uint64) int32 {
		idle = true

		return wait(dev)
	}
	a.destroyBuffer = func(dev, buf uint64, alloc unsafe.Pointer) {
		require.True(t, idle)

		destroyed = true

		destroy(dev, buf, alloc)
	}

	require.Error(t, b.ReadDmabufImage(0, make([]uint32, 1)))
	require.Error(t, b.Err())
	require.False(t, idle)
	require.False(t, destroyed)

	b.Close()
	require.True(t, destroyed)
}

func TestBackend_UploadVertices(t *testing.T) {
	t.Run("FailedTrimKeepsMappingUntilIdle", func(t *testing.T) {
		b := headlessBackend(t, Config{})
		defer b.Close()

		require.NoError(t, b.uploadVertices(make([]byte, 1<<20)))

		original := b.vbo.ptr
		attempts := 0
		create := b.api.createBuffer

		b.api.createBuffer = func(uint64, *bufferCreateInfo, unsafe.Pointer, *uint64) int32 {
			attempts++

			return -2
		}

		defer func() { b.api.createBuffer = create }()

		for range 2 {
			require.NoError(t, b.uploadVertices([]byte{42}))
			require.Equal(t, original, b.vbo.ptr)
			require.Equal(t, *(*byte)(b.vbo.ptr), byte(42))
		}

		require.Equal(t, 1, attempts)
		require.NoError(t, b.uploadVertices(nil))
		require.Zero(t, b.vbo.size)
		require.Nil(t, b.vbo.ptr)
	})

	t.Run("ReclaimBurst", func(t *testing.T) {
		const floor = 8192

		b := headlessBackend(t, Config{VertexBytes: floor})

		defer b.Close()

		co := make([][2]float32, 30000)
		col := make([][4]float32, len(co))

		s := b.Sink()
		for i, n := range []int{len(co), 0, 0, len(co), 3, 3, 3, 0, 0, 0} {
			s.BeginFrame(16, 16)
			s.Triangles(co[:n], col[:n])
			require.NoError(t, s.EndFrame())
			require.NoError(t, b.Err())
			require.GreaterOrEqual(t, b.vbo.size, floor)

			if i < 6 {
				require.GreaterOrEqual(t, b.vbo.size, len(co)*frame.VertexBytes)
			} else {
				require.Less(t, b.vbo.size, len(co)*frame.VertexBytes)
			}
		}
	})

	back, err := New()
	if err != nil {
		t.Skipf("no headless Vulkan device: %v", err)
	}
	defer back.Close()

	s := back.Sink()
	s.BeginFrame(16, 16)
	s.ClearRect(0, 0, 16, 16, [4]float32{1, 0, 0, 1})
	require.NoError(t, s.EndFrame())
	require.NoError(t, back.Err())
	require.Zero(t, back.vbo)

	for _, count := range []int{3, 6, 3000} {
		s.BeginFrame(16, 16)
		s.Triangles(make([][2]float32, count), make([][4]float32, count))

		previous := back.vbo.ptr

		require.NoError(t, s.EndFrame())
		require.NoError(t, back.Err())
		require.NotNil(t, back.vbo.ptr)
		require.GreaterOrEqual(t, back.vbo.size, len(back.batch.Data()))

		if count == 6 {
			require.Equal(t, previous, back.vbo.ptr)
		}
	}
}

// TestBackend_Resize renders frames of different sizes through one backend:
// the target, readback buffer and command buffer are recreated and reused.
func TestBackend_Resize(t *testing.T) {
	back, err := New()
	if err != nil {
		t.Skipf("no headless Vulkan device: %v", err)
	}
	defer back.Close()

	for _, size := range [][2]int{{16, 16}, {64, 32}, {17, 9}} {
		w, h := size[0], size[1]
		s := back.Sink()

		s.BeginFrame(w, h)
		s.ClearRect(0, 0, w, h, [4]float32{0, 0, 1, 1})
		s.Triangles([][2]float32{{0, 0}, {float32(w), 0}, {0, float32(h)}},
			[][4]float32{{1, 0, 0, 1}, {1, 0, 0, 1}, {1, 0, 0, 1}})
		require.NoError(t, s.EndFrame())

		fw, fh := back.FrameSize()
		require.Equal(t, w, fw)
		require.Equal(t, h, fh)

		px := make([]uint32, w*h)
		require.NoError(t, back.ReadFrame(px))
		require.Equal(t, uint32(0x0000FF), px[(h-1)*w+w-1]&0xFFFFFF, "blue background at %dx%d", w, h)
		require.Equal(t, uint32(0xFF0000), px[(h/4)*w+w/4]&0xFFFFFF, "red triangle at %dx%d", w, h)
	}

	require.ErrorContains(t, back.resize(back.maxTexDim+1, 1), "unsupported target size")
}
