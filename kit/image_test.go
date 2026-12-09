// Tests for the node image setters, the synchronous source cache and
// the image class. No network or testdata files.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func writeCachePNG(t *testing.T, w, h int) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(16 * x), G: uint8(16 * y), B: 64, A: 255})
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	path := filepath.Join(t.TempDir(), "cache.png")
	require.NoError(t, os.WriteFile(path, buf.Bytes(), 0o644))
	return path
}

func TestNodeImageSetters(t *testing.T) {
	n := NewNode("label")
	require.NotNil(t, n)

	rgba := []byte{
		255, 0, 0, 255,
		0, 255, 0, 255,
		0, 0, 255, 255,
		255, 255, 255, 255,
	}
	SetNodeImage(n, rgba, 2, 2)
	w, h, ok := NodeImageSize(n)
	require.True(t, ok)
	require.Equal(t, 2, w)
	require.Equal(t, 2, h)
	r := nodeImageRef(n)
	require.Equal(t, imageRefOwned, r.kind)
	require.Equal(t, uint32(0xFFFF0000), r.owned.Pixels(0)[0])
	key := r.owned.Key

	// same pixels: no new key (immediate-mode setters)
	SetNodeImage(n, rgba, 2, 2)
	require.Equal(t, key, r.owned.Key)
	// changed pixels: rekey in place
	rgba[0] = 0
	SetNodeImage(n, rgba, 2, 2)
	require.NotEqual(t, key, r.owned.Key)

	ib := gpu.FromARGB([]uint32{0xFF112233}, 1, 1)
	SetNodeImBuf(n, ib)
	r = nodeImageRef(n)
	require.Equal(t, imageRefBorrowed, r.kind)
	require.Same(t, ib, r.borrowed)
	w, h, ok = NodeImageSize(n)
	require.True(t, ok)
	require.Equal(t, 1, w)
	require.Equal(t, 1, h)

	SetNodeImageSource(n, "/tmp/nope.png", FitCover)
	r = nodeImageRef(n)
	require.Equal(t, imageRefSource, r.kind)
	require.Equal(t, "/tmp/nope.png", r.source)
	require.Equal(t, FitCover, n.ImageFit)

	SetNodeImageFrame(n, -4)
	require.Equal(t, 0, n.ImageFrame)
	SetNodeImageFrame(n, 3)
	require.Equal(t, 3, n.ImageFrame)

	SetNodeImage(n, nil, 0, 0)
	require.Nil(t, nodeImageRef(n))
}

func TestImageClassMeasure(t *testing.T) {
	SetNodeImBuf(NewNode("image"), gpu.FromRGBA(make([]byte, 4*3*4), 4, 3, 0))
	n := NewNode("image")
	SetNodeImBuf(n, gpu.FromRGBA(make([]byte, 4*3*4), 4, 3, 0))
	w, h := n.Class.Measure(testRD, n)
	require.Equal(t, 4, w)
	require.Equal(t, 3, h)
}

func TestImageCachePollOrdering(t *testing.T) {
	ImageExit()
	defer ImageExit()
	SetImageBudget(1 << 20)
	SetImageThreads(0)
	SetImageNotify(nil, nil)

	path := writeCachePNG(t, 8, 8)
	target := gpu.ImageFit{Fit: FitContain, BoxW: 4, BoxH: 4, PosX: 0.5, PosY: 0.5}

	require.Nil(t, ImageCacheGet(path, target), "the first lookup only queues")
	st := ImageStats()
	require.Equal(t, 1, st.Pending)
	require.Equal(t, 1, st.Entries)
	require.Equal(t, 0, st.Decoded)

	require.Equal(t, 1, ImagePoll())
	st = ImageStats()
	require.Equal(t, 0, st.Pending)
	require.Equal(t, 1, st.Decoded)
	require.Greater(t, st.Bytes, int64(0))

	ib := ImageCacheGet(path, target)
	require.NotNil(t, ib)
	require.Equal(t, 4, ib.X)
	require.Equal(t, 4, ib.Y)
	require.Equal(t, 0, ImagePoll())

	info, ok := ImageInfo(path)
	require.True(t, ok)
	require.Equal(t, gpu.ImagePNG, info.Format)
	require.Equal(t, 8, info.Width)
	require.Equal(t, 8, info.Height)

	ClearImageCache()
	st = ImageStats()
	require.Equal(t, 0, st.Entries)
	require.Zero(t, st.Bytes)
}

func TestImageCachePrefetchAndEvict(t *testing.T) {
	ImageExit()
	defer ImageExit()
	path := writeCachePNG(t, 8, 8)
	SetImageBudget(1)
	ImagePrefetch(path, 4, 4, FitFill)
	require.Equal(t, 1, ImageStats().Pending)
	require.Equal(t, 1, ImagePoll())
	require.Equal(t, 1, ImageStats().Entries)

	// the entry is still inside the last generation window
	ImageFrameBegin()
	require.Equal(t, 1, ImageStats().Entries)
	// now it may go
	ImageFrameBegin()
	st := ImageStats()
	require.Equal(t, 0, st.Entries)
	require.Equal(t, 1, st.Evicted)
}

func TestImageNodeDrawsSource(t *testing.T) {
	ImageExit()
	defer ImageExit()
	SetImageBudget(1 << 20)
	path := writeCachePNG(t, 2, 2)
	n := NewNode("image")
	require.NotNil(t, n)
	SetNodeImageSource(n, path, FitFill)
	n.X, n.Y, n.W, n.H = 0, 0, 2, 2
	r := drawRig(2, 2)
	n.Class.Draw(testRD, n)
	// the synchronous fallback decoded during the draw
	px := pixel(r, 0, 0)
	require.Equal(t, uint32(0xFF000040), px&0x00FFFFFF|0xFF000000)
	require.Equal(t, 1, ImageStats().Decoded)
}

func TestImageCacheNotify(t *testing.T) {
	ImageExit()
	defer ImageExit()
	SetImageBudget(1 << 20)
	path := writeCachePNG(t, 2, 2)
	calls := 0
	SetImageNotify(func(any) {
		calls++
		require.Equal(t, 1, ImagePoll())
	}, nil)
	ImagePrefetch(path, 2, 2, FitFill)
	require.Equal(t, 1, calls)
	require.Equal(t, 1, ImageStats().Decoded)
	SetImageNotify(nil, nil)
}
