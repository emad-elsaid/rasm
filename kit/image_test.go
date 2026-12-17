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
	"testing/fstest"

	"github.com/emad-elsaid/bui-go/gpu/imbuf"
	"github.com/stretchr/testify/require"
)

func writeCachePNG(t *testing.T, w, h int) string {
	t.Helper()

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(16 * x), G: uint8(16 * y), B: 64, A: 255})
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	path := filepath.Join(t.TempDir(), "cache.png")
	require.NoError(t, os.WriteFile(path, buf.Bytes(), 0o644))

	return path
}

type testImageWidget struct {
	Base
	ImageData
}

func newTestImageWidget() *testImageWidget {
	w := &testImageWidget{}
	InitBase(w, &w.ImageData)

	return w
}

func TestNodeImageSetters(t *testing.T) {
	n := newTestImageWidget()
	require.Same(t, n.BaseWidget(), n.ImageData.owner)

	rgba := []byte{
		255, 0, 0, 255,
		0, 255, 0, 255,
		0, 0, 255, 255,
		255, 255, 255, 255,
	}
	n.SetImage(rgba, 2, 2)
	w, h, ok := n.ImageSize()
	require.True(t, ok)
	require.Equal(t, 2, w)
	require.Equal(t, 2, h)
	r := nodeImageRef(n.BaseWidget())
	require.Equal(t, imageRefOwned, r.kind)
	require.Equal(t, uint32(0xFFFF0000), r.owned.Pixels(0)[0])
	key := r.owned.Key

	// same pixels: no new key (immediate-mode setters)
	n.SetImage(rgba, 2, 2)
	require.Equal(t, key, r.owned.Key)
	// changed pixels: rekey in place
	rgba[0] = 0
	n.SetImage(rgba, 2, 2)
	require.NotEqual(t, key, r.owned.Key)

	ib := imbuf.FromARGB([]uint32{0xFF112233}, 1, 1)
	n.SetImBuf(ib)
	r = nodeImageRef(n.BaseWidget())
	require.Equal(t, imageRefBorrowed, r.kind)
	require.Same(t, ib, r.borrowed)
	w, h, ok = n.ImageSize()
	require.True(t, ok)
	require.Equal(t, 1, w)
	require.Equal(t, 1, h)

	n.SetImageSource("/tmp/nope.png", FitCover)
	r = nodeImageRef(n.BaseWidget())
	require.Equal(t, imageRefSource, r.kind)
	require.Equal(t, "/tmp/nope.png", r.source.path)
	require.Equal(t, FitCover, n.ImageFit)

	n.SetImageFrame(-4)
	require.Equal(t, 0, n.ImageFrame)
	n.SetImageFrame(3)
	require.Equal(t, 3, n.ImageFrame)

	n.SetImage(nil, 0, 0)
	require.Nil(t, nodeImageRef(n.BaseWidget()))
}

func TestImageFSRefresh(t *testing.T) {
	files := fstest.MapFS{}
	n := newTestImageWidget()
	n.SetImageSourceFS(files, "picture.png", FitContain)
	_, _, ok := n.ImageSize()
	require.False(t, ok)

	for _, width := range []int{4, 8} {
		var buf bytes.Buffer
		require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, width, 2))))
		files["picture.png"] = &fstest.MapFile{Data: buf.Bytes()}
		w, _, ok := n.ImageSize()
		require.True(t, ok)
		require.Equal(t, width, w)
		ClearImageCache()
	}
}

func TestImageCachePollOrdering(t *testing.T) {
	ImageExit()
	defer ImageExit()
	SetImageBudget(1 << 20)
	SetImageThreads(0)
	SetImageNotify(nil, nil)

	path := writeCachePNG(t, 8, 8)
	target := imbuf.ImageFit{Fit: FitContain, BoxW: 4, BoxH: 4, PosX: 0.5, PosY: 0.5}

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
	require.Equal(t, imbuf.ImagePNG, info.Format)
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

func TestContextFreeForgetsImageWaiters(t *testing.T) {
	ctx := NewContext(newTestStack())
	src := imageSourceGet("nowhere.png")
	require.NotNil(t, src)
	src.waiters = map[*Context]imageWaiter{ctx: {rect: Rect{0, 0, 4, 4}}}
	player := NewVideo("movie.mp4")
	imageNoteVideo(ctx, player, R(0, 0, 4, 4))
	ctx.Free()
	_, ok := src.waiters[ctx]
	require.False(t, ok, "bk_image_forget_context drops the ctx")
	require.NotContains(t, imageCache.videos, player)
}
