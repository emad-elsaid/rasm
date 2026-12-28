// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
	gifcodec "github.com/emad-elsaid/rasm/gpu/imbuf/gif"
	"github.com/emad-elsaid/rasm/gpu/imbuf/svg"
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
	require.NoError(t, os.WriteFile(path, buf.Bytes(), 0o600))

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

func TestNewImageCache(t *testing.T) {
	path := writeGIF(t)
	animated := NewImageCache(gifcodec.Decoder())
	still := NewImageCache()

	info, ok := animated.Info(path)
	require.True(t, ok)
	require.Greater(t, info.Frames, 1)
	require.NotNil(t, testAnimFrame(animated, nil, path, nil))

	info, ok = still.Info(path)
	require.True(t, ok)
	require.Equal(t, 1, info.Frames)
	require.Nil(t, testAnimFrame(still, nil, path, nil))
}

func TestContext_ImageCache(t *testing.T) {
	t.Run("IndependentRequests", func(t *testing.T) {
		parent, child := NewContext(nil), NewContext(nil)
		a := parent.ImageCache()
		child.InheritResources(parent)

		b := child.ImageCache()
		require.Same(t, a, parent.ImageCache())
		require.NotSame(t, a, b)

		path := writeCachePNG(t, 4, 4)

		a.SetBudget(0)
		a.SetNotify(func() { require.Equal(t, 1, a.Poll()) })

		require.Nil(t, b.Get(path, imgFit()))
		require.Nil(t, a.Get(path, imgFit()))
		require.Equal(t, 1, b.Stats().Pending)
		require.Equal(t, 1, b.Poll())

		first := a.Get(path, imgFit())
		require.NotNil(t, first)

		second := b.Get(path, imgFit())
		require.NotNil(t, second)
		require.NotSame(t, first, second)

		a.FrameBegin()
		a.FrameBegin()
		require.Equal(t, 1, a.Stats().Evicted)
		parent.Free()
		require.Zero(t, a.Stats().Decoded)
		require.Same(t, second, b.Get(path, imgFit()))
		child.Free()
		require.Zero(t, b.Stats().Entries)
	})

	t.Run("WidgetSourceRefresh", func(t *testing.T) {
		files := fstest.MapFS{}
		path := "picture.png"
		a, b := newTestImageWidget(), newTestImageWidget()

		for _, n := range []*testImageWidget{a, b} {
			ctx := NewContext(n)
			t.Cleanup(ctx.Free)
			n.SetImageSourceFS(files, path, FitContain)
		}

		for _, width := range []int{4, 8} {
			var buf bytes.Buffer

			require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, width, 2))))

			files[path] = &fstest.MapFile{Data: buf.Bytes()}

			a.Ctx().ImageCache().Clear()

			for n, want := range map[*testImageWidget]int{a: width, b: 4} {
				w, _, ok := n.ImageSize()
				require.True(t, ok)
				require.Equal(t, want, w)

				ib, _, _ := n.ref.drawFrame(n.Ctx(), imgFit(), false, false)
				require.NotNil(t, ib)
				require.Equal(t, want, ib.SrcX)
			}
		}

		require.Equal(t, 2, a.Ctx().ImageCache().Stats().Decoded)
		require.Equal(t, 1, b.Ctx().ImageCache().Stats().Decoded)
	})

	t.Run("AnimationWaiters", func(t *testing.T) {
		path := writeGIF(t)
		a, b := NewContext(nil), NewContext(nil)

		defer a.Free()
		defer b.Free()

		for _, ctx := range []*Context{a, b} {
			ctx.SetImageCache(NewImageCache(gifcodec.Decoder()))

			ctx.FullDirty = false

			_, ok := ctx.ImageCache().Info(path)
			require.True(t, ok)
			require.NotNil(t, testAnimFrame(ctx.ImageCache(), ctx, path, nil))
			imageNoteWaiter(ctx, path, Pixels(0, 0, 4, 4), gpu.PixmapKey{})

			ctx.ImageCache().source(path).animDue = time.Now().Add(-time.Second)
		}

		require.True(t, tickImages(a))
		a.flushImageDamage()
		b.flushImageDamage()
		require.NotEmpty(t, a.Dirty)
		require.Empty(t, b.Dirty)
		require.True(t, b.ImageCache().Tick())
		b.flushImageDamage()
		require.NotEmpty(t, b.Dirty)
	})

	t.Run("SharedTimedImage", func(t *testing.T) {
		a, b := NewContext(nil), NewContext(nil)
		defer a.Free()
		defer b.Free()

		v := &TimedImage{}
		rect := Pixels(0, 0, 4, 4)

		for _, ctx := range []*Context{a, b} {
			ctx.FullDirty = false
			imageNoteTimed(ctx, v, rect)
		}

		a.ImageCache().Exit()
		v.SetFallbackFS(nil, "poster.png")
		a.flushImageDamage()
		b.flushImageDamage()
		require.Empty(t, a.Dirty)
		require.Contains(t, b.Dirty, rect)
	})
}

func TestContext_SetImageCache(t *testing.T) {
	ctx := NewContext(nil)
	defer ctx.Free()

	private := ctx.ImageCache()
	path := writeGIF(t)
	private.Get(path, imgFit())
	require.Positive(t, private.Stats().Pending)

	c := NewImageCache(gifcodec.Decoder())
	ctx.SetImageCache(c)
	require.Zero(t, private.Stats().Pending)

	_, ok := c.Info(path)
	require.True(t, ok)
	require.NotNil(t, testAnimFrame(c, ctx, path, nil))

	rect := Pixels(0, 0, 4, 4)
	imageNoteWaiter(ctx, path, rect, gpu.PixmapKey{})

	v := &TimedImage{}
	imageNoteTimed(ctx, v, rect)
	ctx.SetImageCache(c)
	require.NotZero(t, imageNextDue(ctx))

	ctx.SetImageCache(nil)
	require.NotSame(t, c, ctx.ImageCache())
	require.NotSame(t, private, ctx.ImageCache())
	require.Empty(t, c.source(path).waiters)
	require.NotContains(t, c.timed, v)
	require.NotContains(t, v.caches, c)

	ctx.FullDirty = false
	c.source(path).animDue = time.Now().Add(-time.Second)
	require.False(t, c.Tick())

	v.SetFallbackFS(nil, "other.png")
	ctx.flushImageDamage()
	require.Empty(t, ctx.Dirty)
}

func TestImageCache_Info(t *testing.T) {
	for _, full := range []bool{false, true} {
		t.Run("single frame with full fit "+strconv.FormatBool(full), func(t *testing.T) {
			cache := NewImageCache(gifcodec.Decoder())
			path := writeGIF(t)
			fit := imgFit()

			if full {
				cache.Get(path, fit)
				require.Equal(t, 1, cache.Poll())
			}

			fit.Frame = 1
			cache.Get(path, fit)
			require.Equal(t, 1, cache.Poll())
			require.Equal(t, 1, cache.Get(path, fit).Frames)
			require.NoError(t, os.Remove(path))

			info, ok := cache.Info(path)
			require.True(t, ok)
			require.Equal(t, 2, info.Frames)
		})
	}

	t.Run("pinned draws preserve idle headers", func(t *testing.T) {
		cache := NewImageCache(gifcodec.Decoder())
		ctx := &Context{images: cache}
		data, err := os.ReadFile(writeGIF(t))
		require.NoError(t, err)

		for i := range idleSourceLimit {
			cache.probe(strconv.Itoa(i), data)
		}

		rect := Pixels(0, 0, 4, 4)
		pass := imagePassBegin(ctx, rect)
		frame := testAnimFrame(cache, ctx, "animation", data)
		require.NotNil(t, frame)
		imageNoteWaiter(ctx, "animation", rect, frame.Key)
		imageNoteWaiter(ctx, "still", rect, gpu.PixmapKey{})
		pass.endPass()

		require.Equal(t, idleSourceLimit+2, cache.Stats().Sources)

		_, ok := cache.Info("0")
		require.True(t, ok)
	})

	t.Run("retry after creation", func(t *testing.T) {
		cache := NewImageCache()
		path := filepath.Join(t.TempDir(), "missing.png")
		_, ok := cache.Info(path)
		require.False(t, ok)
		require.Nil(t, cache.Get(path, imgFit()))
		require.Equal(t, 1, cache.Poll())

		require.NoError(t, os.Rename(writeCachePNG(t, 4, 4), path))

		info, ok := cache.Info(path)
		require.True(t, ok)
		require.Equal(t, 4, info.Width)
		require.Nil(t, cache.Get(path, imgFit()))
		require.Equal(t, 1, cache.Poll())
		require.NotNil(t, cache.Get(path, imgFit()))
	})

	t.Run("dead paths", func(t *testing.T) {
		cache := NewImageCache()
		for i := range 50000 {
			cache.Info("missing/" + strconv.Itoa(i))
		}

		require.Zero(t, cache.Stats().Sources)
	})

	t.Run("concurrent successful probes", func(t *testing.T) {
		cache := NewImageCache()
		data, err := os.ReadFile(writeCachePNG(t, 4, 4))
		require.NoError(t, err)

		var wg sync.WaitGroup

		for range 4 {
			wg.Go(func() {
				for i := range idleSourceLimit * 2 {
					info, ok := cache.probe(strconv.Itoa(i), data)
					if !ok || info.Width != 4 {
						t.Errorf("unexpected probe %v, %v", info, ok)

						return
					}
				}
			})
		}

		wg.Wait()
		require.Equal(t, idleSourceLimit, cache.Stats().Sources)
		require.Zero(t, cache.Stats().Bytes)
	})

	for _, reset := range []string{"Clear", "Exit"} {
		t.Run(reset+" during probe", func(t *testing.T) {
			started, release := make(chan struct{}), make(chan struct{})
			d := gifcodec.Decoder()
			probe := d.Probe

			d.Probe = func(data []byte) (imbuf.ImageInfo, bool) {
				close(started)
				<-release

				return probe(data)
			}

			cache := NewImageCache(d)
			path := writeGIF(t)

			var wg sync.WaitGroup

			wg.Go(func() { cache.Info(path) })
			<-started

			if reset == "Clear" {
				cache.Clear()
			} else {
				cache.Exit()
			}

			close(release)
			wg.Wait()
			require.Zero(t, cache.Stats().Sources)
		})
	}
}

func testAnimFrame(c *ImageCache, ctx *Context, src string, data []byte) *imbuf.ImBuf {
	return c.animFrameAt(ctx, src, data, c.currentEpoch())
}

func imageNoteWaiter(ctx *Context, source string, rect image.Rectangle, key gpu.PixmapKey) {
	imageSubscription{source: source, epoch: ctx.ImageCache().currentEpoch()}.register(ctx, rect, key)
}

func TestImageCache_Clear(t *testing.T) {
	t.Run("refresh before lookup rejects old bytes", func(t *testing.T) {
		cache := NewImageCache()
		data, err := os.ReadFile(writeCachePNG(t, 8, 8))
		require.NoError(t, err)

		file := newImageFile(fstest.MapFS{"picture": {Data: data}}, "picture")
		epoch := cache.currentEpoch()
		key, _ := file.resolve(epoch)

		cache.Clear()

		_, _, ok := cache.lookupWhole(&imageSubscription{source: key, want: imgFit(), epoch: epoch})
		require.False(t, ok)
		require.Zero(t, cache.Stats().Pending)
	})

	t.Run("zoom sizing restarts after refresh", func(t *testing.T) {
		files := fstest.MapFS{"picture": {Data: []byte(`<svg width="4" height="4"></svg>`)}}
		d := svg.Decoder()

		var cache *ImageCache

		change := sync.OnceFunc(func() {
			files["picture"] = &fstest.MapFile{Data: []byte(`<svg width="1024" height="1"></svg>`)}

			cache.Clear()
		})

		d.Animated = func([]byte) bool {
			change()

			return false
		}
		cache = NewImageCache(d)

		ref := imageRef{kind: imageRefSource, source: newImageFile(files, "picture")}
		target := imbuf.ImageFit{Fit: FitCover, BoxW: 4, BoxH: 4}
		frame, _, _ := ref.drawFrame(&Context{images: cache}, target, true, true)
		require.NotNil(t, frame)
		require.Equal(t, 1024, frame.SrcX)
		require.Equal(t, 2048, frame.X)
	})

	for _, mode := range []string{"known fit", "two clears", "failed replacement"} {
		t.Run(mode, func(t *testing.T) {
			cache := NewImageCache()
			path := writeCachePNG(t, 8, 8)

			if mode != "two clears" {
				_, ok := cache.Info(path)
				require.True(t, ok)
			}

			cache.Prefetch(path, imgFit())
			cache.Clear()
			require.NoError(t, os.Rename(writeCachePNG(t, 16, 16), path))

			info, ok := cache.Info(path)
			require.True(t, ok)
			require.Equal(t, 16, info.Width)

			want := 16

			if mode == "failed replacement" {
				require.NoError(t, os.Remove(path))

				want = 8
			}

			cache.Prefetch(path, imgFit())
			cache.Prefetch(path, imgFit())

			if mode == "two clears" {
				cache.Clear()
			}

			require.Equal(t, 2, cache.Poll())

			frame := cache.peekWhole(path, imgFit())
			require.NotNil(t, frame)
			require.Equal(t, want, frame.SrcX)
			require.Equal(t, 1, cache.Stats().Entries)
			require.Equal(t, int64(frame.Size), cache.Stats().Bytes)
			require.Zero(t, cache.Stats().Pending)

			if mode == "failed replacement" {
				require.NoError(t, os.Rename(writeCachePNG(t, 16, 16), path))

				retained, _ := cache.Scaled(path, imgFit())
				require.Same(t, frame, retained)
				require.Equal(t, 1, cache.Poll())

				replacement, _ := cache.Scaled(path, imgFit())
				require.NotNil(t, replacement)
				require.Equal(t, 16, replacement.SrcX)
			}
		})
	}

	t.Run("replacement wins the same resolved fit", func(t *testing.T) {
		cache := NewImageCache()
		path := writeCachePNG(t, 8, 8)
		cache.Prefetch(path, imgFit())
		cache.Clear()
		require.NoError(t, os.Rename(writeCachePNG(t, 16, 16), path))

		_, ok := cache.Info(path)
		require.True(t, ok)
		cache.Prefetch(path, imgFit())
		require.Equal(t, 2, cache.Poll())

		data, err := os.ReadFile(path)
		require.NoError(t, err)
		require.NoError(t, os.Remove(path))

		for i := range idleSourceLimit {
			cache.probe(strconv.Itoa(i), data)
		}

		info, ok := cache.Info(path)
		require.True(t, ok)
		require.Equal(t, 16, info.Width)

		frame, _ := cache.Scaled(path, imgFit())
		require.NotNil(t, frame)
		require.Equal(t, 16, frame.SrcX)
		require.Equal(t, 1, cache.Stats().Entries)
	})

	t.Run("clear before animation waiter registration", func(t *testing.T) {
		cache := NewImageCache(gifcodec.Decoder())
		ctx := &Context{images: cache}
		rect := Pixels(0, 0, 4, 4)
		ref := imageRef{kind: imageRefSource, source: newImageFile(nil, writeGIF(t))}
		pass := imagePassBegin(ctx, rect)
		frame, sub, _ := ref.drawFrame(ctx, imgFit(), true, false)
		require.NotNil(t, frame)
		cache.Clear()
		sub.register(ctx, rect, frame.Key)

		pass.endPass()
		require.Equal(t, []image.Rectangle{rect}, ctx.pending)
		require.Zero(t, cache.Stats().Sources)
	})

	t.Run("animation loader and waiter resolve replacement bytes", func(t *testing.T) {
		old, err := os.ReadFile(writeGIF(t))
		require.NoError(t, err)

		next, err := gif.DecodeAll(bytes.NewReader(old))
		require.NoError(t, err)

		next.Image[0], next.Image[1] = next.Image[1], next.Image[0]

		var replacement bytes.Buffer

		require.NoError(t, gif.EncodeAll(&replacement, next))

		files := fstest.MapFS{"picture": {Data: old}}
		ref := imageRef{kind: imageRefSource, source: newImageFile(files, "picture")}
		started, release := make(chan struct{}), make(chan struct{})
		d := gifcodec.Decoder()
		decode := d.Decode

		block := sync.OnceFunc(func() {
			close(started)
			<-release
		})

		d.Decode = func(data []byte, plan imbuf.ImagePlan) (*imbuf.ImBuf, error) {
			block()

			return decode(data, plan)
		}

		cache := NewImageCache(d)
		key, _ := ref.source.resolve(cache.currentEpoch())
		frames := make(chan *imbuf.ImBuf, 2)
		draw := func() {
			frame, _, _ := ref.drawFrame(&Context{images: cache}, imgFit(), true, false)
			frames <- frame
		}

		go draw()

		<-started

		go draw()

		require.Eventually(t, func() bool {
			cache.mu.Lock()
			defer cache.mu.Unlock()

			return cache.sources[key].holds > 0
		}, time.Second, time.Millisecond)

		files["picture"] = &fstest.MapFile{Data: replacement.Bytes()}

		cache.Clear()
		close(release)

		frame := <-frames
		require.NotNil(t, frame)
		require.Equal(t, uint32(0xff0000ff), frame.Rect[0])
		require.Same(t, frame, <-frames)
	})

	t.Run("different box after replacement defers sizing", func(t *testing.T) {
		cache := NewImageCache()
		ctx := &Context{images: cache}
		path := writeCachePNG(t, 8, 8)
		_, ok := cache.Info(path)
		require.True(t, ok)
		cache.Prefetch(path, imgFit())
		cache.Clear()
		require.NoError(t, os.Rename(writeCachePNG(t, 10, 5), path))

		ref := imageRef{kind: imageRefSource, source: newImageFile(nil, path)}
		frame, _, _ := ref.drawFrame(ctx, imbuf.FitWithin(8, 8), false, false)
		require.NotNil(t, frame)
		require.Equal(t, image.Pt(10, 5), image.Pt(frame.SrcX, frame.SrcY))
		require.Equal(t, image.Pt(8, 4), image.Pt(frame.X, frame.Y))
		require.Equal(t, 2, cache.Stats().Decoded)
	})

	t.Run("cold prefetch retains its resolved fit", func(t *testing.T) {
		cache := NewImageCache()
		path := writeCachePNG(t, 8, 8)
		cache.Prefetch(path, imgFit())
		cache.Clear()
		require.Equal(t, 1, cache.Poll())

		frame, ok := cache.Scaled(path, imgFit())
		require.True(t, ok)
		require.NotNil(t, frame)
		require.Equal(t, 8, frame.SrcX)
		require.Zero(t, cache.Stats().Pending)
		require.Equal(t, 1, cache.Stats().Decoded)

		require.NoError(t, os.Rename(writeCachePNG(t, 10, 5), path))

		info, ok := cache.Info(path)
		require.True(t, ok)
		require.Equal(t, 10, info.Width)
	})

	t.Run("new ordinary fit replaces cleared dimensions", func(t *testing.T) {
		cache := NewImageCache()
		path := writeCachePNG(t, 8, 8)
		_, ok := cache.Info(path)
		require.True(t, ok)
		cache.Prefetch(path, imgFit())
		cache.Clear()
		require.NoError(t, os.Rename(writeCachePNG(t, 10, 5), path))

		cache.Get(path, imbuf.FitWithin(7, 7))
		require.Equal(t, 2, cache.Poll())
		require.NoError(t, os.Remove(path))

		info, ok := cache.Info(path)
		require.True(t, ok)
		require.Equal(t, image.Pt(10, 5), image.Pt(info.Width, info.Height))
	})

	t.Run("late old decode cannot replace current dimensions", func(t *testing.T) {
		path := writeGIF(t)
		started, release := make(chan struct{}), make(chan struct{})
		d := gifcodec.Decoder()
		decode := d.Decode

		d.Decode = func(data []byte, plan imbuf.ImagePlan) (*imbuf.ImBuf, error) {
			close(started)
			<-release

			return decode(data, plan)
		}

		cache := NewImageCache(d)
		done := make(chan struct{})

		go func() {
			cache.Prefetch(path, imgFit())
			close(done)
		}()

		<-started
		cache.Clear()

		data, err := os.ReadFile(writeCachePNG(t, 10, 5))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, data, 0o600))
		cache.Info(path)
		cache.Prefetch(path, imgFit())
		require.Equal(t, 1, cache.Poll())

		close(release)
		<-done
		require.Equal(t, 1, cache.Poll())

		for i := range idleSourceLimit {
			cache.probe(strconv.Itoa(i), data)
		}

		frame, ok := cache.Scaled(path, imgFit())
		require.True(t, ok)
		require.NotNil(t, frame)
		require.Equal(t, 10, frame.SrcX)
	})

	t.Run("replacement before pending publication", func(t *testing.T) {
		cache := NewImageCache()
		path := writeCachePNG(t, 8, 8)
		_, ok := cache.Info(path)
		require.True(t, ok)
		cache.Prefetch(path, imgFit())
		require.NoError(t, os.Rename(writeCachePNG(t, 10, 5), path))
		cache.Clear()
		cache.Prefetch(path, imgFit())
		require.Equal(t, 1, cache.Stats().Pending)

		info, ok := cache.Info(path)
		require.True(t, ok)
		require.Equal(t, image.Pt(10, 5), image.Pt(info.Width, info.Height))
	})

	c := NewImageCache(gifcodec.Decoder())
	ctx := NewContext(nil)

	defer ctx.Free()

	ctx.SetImageCache(c)

	_, drawErr := ctx.Render(gpu.NewRaster(4, 4), 4, 4, true)
	require.NoError(t, drawErr)

	path := writeGIF(t)
	info, ok := c.Info(path)
	require.True(t, ok)
	require.Equal(t, 4, info.Width)
	require.NotNil(t, testAnimFrame(c, ctx, path, nil))
	imageNoteWaiter(ctx, path, Pixels(0, 0, 4, 4), gpu.PixmapKey{})

	require.False(t, ctx.NeedsRender())

	data, err := os.ReadFile(writeCachePNG(t, 9, 5))
	require.NoError(t, err)

	root, err := os.OpenRoot(filepath.Dir(path))
	require.NoError(t, err)

	defer func() { require.NoError(t, root.Close()) }()

	require.NoError(t, root.WriteFile(filepath.Base(path), data, 0o600))
	c.Clear()
	require.True(t, ctx.NeedsRender())

	info, ok = c.Info(path)
	require.True(t, ok)
	require.Equal(t, [2]int{9, 5}, [2]int{info.Width, info.Height})
	require.Nil(t, testAnimFrame(c, ctx, path, nil))
}

func TestImagePassBegin(t *testing.T) {
	t.Run("covered pixels survive another window frame", func(t *testing.T) {
		cache := NewImageCache()
		cache.SetBudget(0)

		ctx := &Context{images: cache}
		path := writeCachePNG(t, 8, 8)
		rect := Pixels(0, 0, 4, 4)

		cache.Prefetch(path, imgFit())
		require.Equal(t, 1, cache.Poll())

		frame, _ := cache.Scaled(path, imgFit())
		require.NotNil(t, frame)
		imageNoteWaiter(ctx, path, rect, frame.Key)
		require.NoError(t, os.Remove(path))

		pass := imagePassBegin(ctx, rect)

		cache.FrameBegin()
		cache.FrameBegin()

		hit, _ := cache.Scaled(path, imgFit())

		pass.endPass()
		require.Same(t, frame, hit)
		cache.FrameBegin()
		cache.FrameBegin()
		require.Zero(t, cache.Stats().Entries)
	})

	t.Run("idle playback leaves room for fit metadata", func(t *testing.T) {
		cache := NewImageCache(gifcodec.Decoder())
		path := writeCachePNG(t, 8, 8)
		cache.Prefetch(path, imgFit())
		require.Equal(t, 1, cache.Poll())

		gifPath := writeGIF(t)
		require.NotNil(t, testAnimFrame(cache, nil, gifPath, nil))
		cache.SetBudget(cache.Stats().Bytes)
		cache.FrameBegin()
		cache.FrameBegin()
		require.Equal(t, 1, cache.Stats().Entries)
		require.Nil(t, cache.source(gifPath))
	})

	t.Run("idle animations share the byte budget", func(t *testing.T) {
		cache := NewImageCache(gifcodec.Decoder())
		ctx := &Context{images: cache}
		rect := Pixels(0, 0, 4, 4)
		data, err := os.ReadFile(writeGIF(t))
		require.NoError(t, err)

		cache.SetBudget(512)

		for _, path := range []string{"first", "second", "third"} {
			pass := imagePassBegin(ctx, rect)
			frame := testAnimFrame(cache, ctx, path, data)
			require.NotNil(t, frame)
			imageNoteWaiter(ctx, path, rect, frame.Key)
			pass.endPass()
		}

		require.Nil(t, cache.source("first"))
		require.NotNil(t, cache.source("second").anim)
		require.Positive(t, cache.Stats().Bytes)
		require.LessOrEqual(t, cache.Stats().Bytes, cache.Stats().Budget)

		pass := imagePassBegin(ctx, rect)

		cache.SetBudget(0)
		require.NotNil(t, cache.source("third").anim)
		pass.endPass()
		require.Zero(t, cache.Stats().Bytes)

		for _, s := range cache.sources {
			require.Nil(t, s.anim)
			require.Nil(t, s.animFrame)
		}
	})

	t.Run("missing draws preserve idle headers", func(t *testing.T) {
		cache := NewImageCache(gifcodec.Decoder())
		ctx := &Context{images: cache}
		path := writeGIF(t)
		_, ok := cache.Info(path)
		require.True(t, ok)
		require.NoError(t, os.Remove(path))

		rect := Pixels(0, 0, 4, 4)
		pass := imagePassBegin(ctx, rect)

		for i := range idleSourceLimit {
			ref := imageRef{kind: imageRefSource, source: newImageFile(nil, path+strconv.Itoa(i))}
			ref.drawFrame(ctx, imgFit(), true, false)
		}

		pass.endPass()

		_, ok = cache.Info(path)
		require.True(t, ok)
		require.Equal(t, 1, cache.Stats().Sources)
	})

	t.Run("overlapping windows release their own playback", func(t *testing.T) {
		cache := NewImageCache(gifcodec.Decoder())
		a, b := &Context{images: cache}, &Context{images: cache}
		rect := Pixels(0, 0, 4, 4)
		data, err := os.ReadFile(writeGIF(t))
		require.NoError(t, err)

		first := testAnimFrame(cache, a, "first", data)
		require.NotNil(t, first)
		imageNoteWaiter(a, "first", rect, first.Key)
		imageNoteWaiter(b, "first", rect, first.Key)

		pass := imagePassBegin(a, rect)
		defer pass.endPass()

		imagePassBegin(a, rect).endPass()
		imagePassBegin(b, rect).endPass()

		for i := range idleSourceLimit * 2 {
			path := strconv.Itoa(i)
			frame := testAnimFrame(cache, b, path, data)
			require.NotNil(t, frame)
			imageNoteWaiter(b, path, rect, frame.Key)
			imagePassBegin(b, rect).endPass()
		}

		require.Equal(t, idleSourceLimit+1, cache.Stats().Sources)
		require.Same(t, first, testAnimFrame(cache, a, "first", data))
	})

	t.Run("playback survives source pressure between passes and windows", func(t *testing.T) {
		cache := NewImageCache(gifcodec.Decoder())
		a, b := &Context{images: cache}, &Context{images: cache}
		rect := Pixels(0, 0, 4, 4)
		path := writeGIF(t)
		frame := testAnimFrame(cache, a, path, nil)
		require.NotNil(t, frame)

		imageNoteWaiter(a, path, rect, frame.Key)
		imageNoteWaiter(b, path, rect, frame.Key)
		cache.Get(path, imgFit())
		cache.SetBudget(0)

		data, err := os.ReadFile(writeCachePNG(t, 4, 4))
		require.NoError(t, err)

		for _, ctx := range []*Context{a, b} {
			pass := imagePassBegin(ctx, rect)

			for i := range idleSourceLimit + 1 {
				cache.probe(strconv.Itoa(i), data)
			}

			if ctx == b {
				require.Same(t, frame, testAnimFrame(cache, b, path, nil))
				imageNoteWaiter(b, path, rect, frame.Key)
			}

			pass.endPass()
			require.Zero(t, imageNextDue(a))
			require.NotZero(t, imageNextDue(b))
			require.Equal(t, idleSourceLimit+1, cache.Stats().Sources)
			cache.FrameBegin()
		}

		require.Equal(t, 1, cache.Poll())

		still := cache.Get(path, imgFit())
		require.NotNil(t, still)
		imageNoteWaiter(b, path, Pixels(4, 0, 4, 4), still.Key)
		cache.FrameBegin()
		cache.FrameBegin()
		require.Same(t, still, cache.Get(path, imgFit()))

		cache.source(path).animDue = time.Now().Add(-time.Second)
		require.True(t, cache.Tick())
		require.Empty(t, a.pending)
		require.NotEmpty(t, b.pending)
		b.SetImageCache(nil)
		require.Equal(t, idleSourceLimit, cache.Stats().Sources)
	})

	t.Run("Partly visible timed image", func(t *testing.T) {
		ctx := NewContext(nil)
		defer ctx.Free()

		c := NewImageCache()
		ctx.SetImageCache(c)

		ctx.FullDirty = false

		v := &TimedImage{}
		rd := NewRenderer()
		rd.BeginFrame(gpu.NewRaster(10, 10), 10, 10)

		defer rd.EndFrame()

		rd.imageRefDraw(ctx, &imageRef{kind: imageRefTimed, timed: v}, FitFill, 0, [4]float32{-5, 0, 10, 10}, 1)
		require.Contains(t, c.timed, v)
		imagePassBegin(ctx, Pixels(0, 0, 5, 10)).endPass()
		require.NotContains(t, c.timed, v)
	})

	c := NewImageCache(gifcodec.Decoder())
	a, b := NewContext(nil), NewContext(nil)

	defer a.Free()
	defer b.Free()

	a.SetImageCache(c)
	b.SetImageCache(c)

	a.FullDirty = false

	path := writeGIF(t)
	_, ok := c.Info(path)
	require.True(t, ok)
	require.NotNil(t, testAnimFrame(c, a, path, nil))

	left, right := Pixels(0, 0, 4, 4), Pixels(8, 0, 4, 4)
	imageNoteWaiter(a, path, left, gpu.PixmapKey{})
	imageNoteWaiter(a, path, right, gpu.PixmapKey{})
	imageNoteWaiter(b, path, right, gpu.PixmapKey{})

	for range 2 {
		_, drawErr := b.Render(gpu.NewRaster(12, 4), 12, 4, true)
		require.NoError(t, drawErr)
	}

	require.Zero(t, imageNextDue(b))
	require.NotZero(t, imageNextDue(a))
	imagePassBegin(a, right).endPass()
	require.NotZero(t, imageNextDue(a))
	imagePassBegin(a, left).endPass()
	require.Zero(t, imageNextDue(a))
}

func TestNodeImageRef(t *testing.T) {
	n := newTestImageWidget()
	require.Same(t, n.BaseWidget(), n.ImageData.owner)

	rgba := []byte{
		255, 0, 0, 255, 0, 255, 0, 255,
		0, 0, 255, 255, 255, 255, 255, 255,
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

	n.SetImage(rgba, 2, 2)

	reused := key == r.owned.Key
	require.True(t, reused)

	rgba[0] = 0
	n.SetImage(rgba, 2, 2)

	rekeyed := key != r.owned.Key
	require.True(t, rekeyed)

	ib := imbuf.FromARGB([]uint32{0xFF112233}, 1, 1)
	n.SetImBuf(ib)

	r = nodeImageRef(n.BaseWidget())
	require.Equal(t, imageRefBorrowed, r.kind)
	require.Same(t, ib, r.borrowed)

	w, h, ok = n.ImageSize()
	require.True(t, ok)
	require.Equal(t, 1, w)
	require.Equal(t, 1, h)

	n.SetImageSourceFS(nil, "/tmp/nope.png", FitCover)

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

type imageOpen func(string) (fs.File, error)

func (open imageOpen) Open(name string) (fs.File, error) {
	return open(name)
}

func TestImageData_ImageSize(t *testing.T) {
	t.Run("retry truncated filesystem snapshot", func(t *testing.T) {
		data, err := os.ReadFile(writeCachePNG(t, 9, 5))
		require.NoError(t, err)

		files := fstest.MapFS{"picture": {Data: data[:8]}}
		n := newTestImageWidget()
		ctx := NewContext(n)

		defer ctx.Free()

		n.SetImageSourceFS(files, "picture", FitContain)

		_, _, ok := n.ImageSize()
		require.False(t, ok)

		files["picture"] = &fstest.MapFile{Data: data}

		w, _, ok := n.ImageSize()
		require.True(t, ok)
		require.Equal(t, 9, w)
	})

	old, err := os.ReadFile(writeGIF(t))
	require.NoError(t, err)

	next, err := os.ReadFile(writeCachePNG(t, 12, 6))
	require.NoError(t, err)

	for _, reset := range []struct {
		name  string
		run   func(*ImageCache)
		width int
	}{
		{"clear", (*ImageCache).Clear, 12},
		{"exit", (*ImageCache).Exit, 0},
	} {
		for _, mode := range []string{"size", "fallback", "zoom", "animation"} {
			t.Run(reset.name+"/"+mode, func(t *testing.T) {
				n := newTestImageWidget()

				ctx := NewContext(n)
				defer ctx.Free()

				cache := NewImageCache(gifcodec.Decoder())
				ctx.SetImageCache(cache)

				files := fstest.MapFS{"picture": {Data: old}}
				change := sync.OnceFunc(func() {
					files["picture"] = &fstest.MapFile{Data: next}

					reset.run(cache)
				})
				fsys := imageOpen(func(name string) (fs.File, error) {
					f, err := files.Open(name)

					change()

					return f, err
				})
				n.SetImageSourceFS(fsys, "picture", FitContain)

				switch mode {
				case "animation":
					frame, _, _ := n.ref.drawFrame(ctx, imgFit(), true, false)
					if reset.width == 0 {
						require.Nil(t, frame)
					} else {
						require.NotNil(t, frame)
						require.Equal(t, 12, frame.SrcX)
					}
				case "zoom":
					target := imbuf.ImageFit{Fit: FitCover, BoxW: 4, BoxH: 4}
					n.ref.drawFrame(ctx, target, true, true)
				default:
					if mode == "fallback" {
						v := &TimedImage{}
						v.SetFallbackFS(fsys, "picture")
						n.SetTimedImage(v, FitContain)
					}

					w, _, ok := n.ImageSize()
					require.Equal(t, reset.width > 0, ok)
					require.Equal(t, reset.width, w)
				}

				if reset.width == 0 {
					require.Zero(t, cache.Stats().Sources)
					require.Zero(t, cache.Stats().Entries)
				} else {
					key, _ := newImageFile(files, "picture").resolve(cache.currentEpoch())
					require.Len(t, cache.sources, 1)
					require.Contains(t, cache.sources, key)
				}
			})
		}
	}
}

func TestImageData_SetImageSourceFS(t *testing.T) {
	for _, mode := range []string{"draw only", "timed fallback"} {
		t.Run(mode+" retries incomplete bytes", func(t *testing.T) {
			data, err := os.ReadFile(writeCachePNG(t, 9, 5))
			require.NoError(t, err)

			files := fstest.MapFS{"picture": {Data: data[:8]}}
			ctx := &Context{images: NewImageCache()}
			ref := imageRef{kind: imageRefSource, source: newImageFile(files, "picture")}

			if mode == "timed fallback" {
				ref = imageRef{kind: imageRefTimed, timed: &TimedImage{fallback: ref.source}}
				files["picture"] = &fstest.MapFile{Data: data[:33]}
			}

			frame, _, _ := ref.drawFrame(ctx, imgFit(), true, false)
			require.Nil(t, frame)

			files["picture"] = &fstest.MapFile{Data: data}
			frame, _, _ = ref.drawFrame(ctx, imgFit(), true, false)
			require.NotNil(t, frame)
			require.Equal(t, 9, frame.SrcX)

			delete(files, "picture")

			frame, _, _ = ref.drawFrame(ctx, imbuf.FitWithin(9, 5), true, false)
			require.NotNil(t, frame)
			require.Equal(t, 9, frame.X)
		})
	}

	t.Run("ImageFSRefresh", func(t *testing.T) {
		files := fstest.MapFS{}
		n := newTestImageWidget()

		ctx := NewContext(n)
		defer ctx.Free()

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
			ctx.ImageCache().Clear()
		}
	})

	t.Run("AnimatedImageFS", func(t *testing.T) {
		path := writeGIF(t)
		n := newTestImageWidget()

		ctx := NewContext(n)
		defer ctx.Free()

		ctx.SetImageCache(NewImageCache(gifcodec.Decoder()))
		n.SetImageSourceFS(os.DirFS(filepath.Dir(path)), "anim.gif", FitContain)

		w, h, ok := n.ImageSize()
		require.True(t, ok)
		require.Equal(t, [2]int{4, 4}, [2]int{w, h})

		cache := ctx.ImageCache()
		key, data := nodeImageRef(n.BaseWidget()).source.resolve(cache.currentEpoch())
		require.NotNil(t, testAnimFrame(cache, ctx, key, data))
	})
}

func TestImageCache_Scaled(t *testing.T) {
	t.Run("callback publishes intrinsic size with resolved fit", func(t *testing.T) {
		cache := NewImageCache()
		info := imbuf.ImageInfo{Format: imbuf.ImagePNG, Width: 8, Height: 8, Frames: 1}
		whole, ok := imbuf.WholeFit(info, imgFit())
		require.True(t, ok)

		frame := imbuf.NewImBuf(4, 4, 1)

		frame.FType, frame.SrcX, frame.SrcY = info.Format, info.Width, info.Height
		cache.decode = func(string, imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
			return frame, whole
		}

		cache.Prefetch("callback", imgFit())
		require.Equal(t, 1, cache.Poll())

		got, ok := cache.Info("callback")
		require.True(t, ok)
		require.Equal(t, info, got)

		hit, ok := cache.Scaled("callback", imgFit())
		require.True(t, ok)
		require.Same(t, frame, hit)
		require.Zero(t, cache.Stats().Pending)
	})

	for _, header := range []string{"idle", "resident"} {
		t.Run("pending after eviction of "+header+" header", func(t *testing.T) {
			cache := NewImageCache()
			cache.SetBudget(0)

			path := writeCachePNG(t, 8, 8)
			if header == "idle" {
				_, ok := cache.Info(path)
				require.True(t, ok)
			} else {
				cache.Prefetch(path, imbuf.FitWithin(8, 8))
				require.Equal(t, 1, cache.Poll())
			}

			cache.Scaled(path, imgFit())

			data, err := os.ReadFile(path)
			require.NoError(t, err)

			for i := range idleSourceLimit {
				cache.probe(strconv.Itoa(i), data)
			}

			cache.FrameBegin()
			cache.FrameBegin()
			cache.Scaled(path, imgFit())
			require.Equal(t, 1, cache.Stats().Pending)
			require.Equal(t, 1, cache.Poll())
		})
	}

	t.Run("pixel metadata follows the last resident fit", func(t *testing.T) {
		cache := NewImageCache()
		cache.SetBudget(0)

		path := writeCachePNG(t, 8, 8)
		cache.Prefetch(path, imgFit())
		require.Equal(t, 1, cache.Poll())
		cache.FrameBegin()

		want := imbuf.FitWithin(8, 8)
		cache.Prefetch(path, want)
		require.Equal(t, 1, cache.Poll())
		cache.FrameBegin()
		require.Equal(t, 1, cache.Stats().Entries)

		frame, ok := cache.Scaled(path, want)
		require.True(t, ok)
		require.NotNil(t, frame)
		cache.FrameBegin()
		cache.FrameBegin()
		require.Zero(t, cache.Stats().Entries)

		whole, ok := cache.Whole(path, want)
		require.True(t, ok)
		require.Equal(t, want.Fit+imbuf.FitWhole, whole.Fit)
	})

	for _, read := range []string{"draw", "scaled"} {
		t.Run(read+" after batch evicts header", func(t *testing.T) {
			cache := NewImageCache()
			ctx := &Context{images: cache}
			path := writeCachePNG(t, 8, 8)
			data, err := os.ReadFile(path)
			require.NoError(t, err)
			cache.Prefetch(path, imgFit())

			for i := range idleSourceLimit {
				cache.cached(strconv.Itoa(i), data, imgFit())
			}

			var frame *imbuf.ImBuf

			if read == "draw" {
				ref := imageRef{kind: imageRefSource, source: newImageFile(nil, path)}

				frame, _, _ = ref.drawFrame(ctx, imgFit(), false, false)
			} else {
				require.Equal(t, idleSourceLimit+1, cache.Poll())

				frame, _ = cache.Scaled(path, imgFit())
			}

			require.NotNil(t, frame)
			require.Equal(t, 4, frame.X)
			require.Zero(t, cache.Poll())
			require.Equal(t, idleSourceLimit+1, cache.Stats().Entries)
			require.Equal(t, idleSourceLimit+1, cache.Stats().Decoded)
		})
	}
}

func TestImageCache_PeekWholeLocked(t *testing.T) {
	for _, tc := range []struct {
		name          string
		resolvedFirst bool
		failFirst     bool
	}{
		{"deferred fails then resolved succeeds", false, true},
		{"resolved fails then deferred succeeds", true, true},
		{"deferred succeeds then resolved fails", false, false},
		{"resolved succeeds then deferred fails", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := NewImageCache()
			ctx := &Context{images: cache}
			path := writeCachePNG(t, 4, 4)
			data, err := os.ReadFile(path)
			require.NoError(t, err)

			lookup := imageSubscription{source: path, want: imgFit(), epoch: cache.currentEpoch()}
			_, first, ok := cache.lookupWhole(&lookup)
			require.True(t, ok)

			ref := imageRef{kind: imageRefSource, source: newImageFile(nil, path)}
			frame, sub, _ := ref.drawFrame(ctx, imgFit(), false, false)
			require.Nil(t, frame)

			_, ok = cache.Info(path)
			require.True(t, ok)

			_, second, ok := cache.lookupWhole(&lookup)
			require.True(t, ok)
			require.Equal(t, 2, cache.Stats().Pending)

			rect := Pixels(0, 0, 4, 4)
			sub.register(ctx, rect, gpu.PixmapKey{})
			require.Empty(t, ctx.pending)

			if tc.resolvedFirst {
				first, second = second, first
			}

			a, b := data, []byte("invalid")
			if tc.failFirst {
				a, b = b, a
			}

			require.Equal(t, !tc.failFirst, cache.run(first, a))
			require.Equal(t, 1, cache.Poll())

			if tc.failFirst {
				require.Empty(t, ctx.pending)
			} else {
				require.Equal(t, []image.Rectangle{rect}, ctx.pending)
			}

			require.Equal(t, tc.failFirst, cache.run(second, b))
			require.Equal(t, 1, cache.Poll())
			require.Equal(t, []image.Rectangle{rect}, ctx.pending)
		})
	}
}

func TestImageSubscription_Register(t *testing.T) {
	t.Run("resize after joining retained fit", func(t *testing.T) {
		cache := NewImageCache()
		ctx := &Context{images: cache}
		path := writeCachePNG(t, 8, 8)
		_, ok := cache.Info(path)
		require.True(t, ok)

		rect := Pixels(0, 0, 4, 4)
		ref := imageRef{kind: imageRefSource, source: newImageFile(nil, path)}

		cache.decode = func(_ string, target imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
			cache.Clear()
			require.NoError(t, os.Rename(writeCachePNG(t, 10, 5), path))

			frame, sub, _ := ref.drawFrame(ctx, imgFit(), false, false)
			require.Nil(t, frame)

			_, ok := cache.Info(path)
			require.True(t, ok)
			sub.register(ctx, rect, gpu.PixmapKey{})

			return imbuf.NewImBuf(4, 4, 1), target
		}

		cache.Prefetch(path, imgFit())
		cache.Poll()
		require.Equal(t, []image.Rectangle{rect}, ctx.pending)
	})

	for _, mode := range []string{"deferred success", "deferred failure", "probe before registration"} {
		t.Run(mode, func(t *testing.T) {
			cache := NewImageCache()
			ctx := &Context{images: cache}
			rect := Pixels(0, 0, 4, 4)
			path := writeCachePNG(t, 4, 4)
			ref := imageRef{kind: imageRefSource, source: newImageFile(nil, path)}

			cache.decode = func(_ string, target imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
				frame, sub, _ := ref.drawFrame(ctx, imgFit(), false, false)
				require.Nil(t, frame)

				if mode == "probe before registration" {
					_, ok := cache.Info(path)
					require.True(t, ok)
				}

				sub.register(ctx, rect, gpu.PixmapKey{})

				if mode == "deferred failure" {
					return nil, target
				}

				fit, ok := imbuf.WholeFit(imbuf.ImageInfo{Width: 4, Height: 4}, imgFit())
				require.True(t, ok)

				return imbuf.NewImBuf(4, 4, 1), fit
			}

			cache.Prefetch(path, imgFit())
			require.Empty(t, ctx.pending)
			require.Equal(t, 1, cache.Poll())

			if mode == "deferred failure" {
				require.Empty(t, ctx.pending)
				require.Zero(t, cache.Stats().Sources)
			} else {
				require.Equal(t, []image.Rectangle{rect}, ctx.pending)
			}
		})
	}
}

func TestImageFile_DrawWhole(t *testing.T) {
	t.Run("exit and republish before readback", func(t *testing.T) {
		cache := NewImageCache()
		ctx := &Context{images: cache}
		path := writeCachePNG(t, 8, 8)
		ref := imageRef{kind: imageRefSource, source: newImageFile(nil, path)}

		cache.SetNotify(func() {
			cache.SetNotify(nil)
			cache.Exit()
			cache.Prefetch(path, imgFit())
			require.Equal(t, 1, cache.Poll())
		})

		frame, _, _ := ref.drawFrame(ctx, imgFit(), false, false)
		require.Nil(t, frame)
		require.NotNil(t, cache.peekWhole(path, imgFit()))
	})

	t.Run("poll changes retained fit", func(t *testing.T) {
		cache := NewImageCache()
		ctx := &Context{images: cache}
		path := writeCachePNG(t, 8, 8)
		_, ok := cache.Info(path)
		require.True(t, ok)
		cache.Prefetch(path, imgFit())
		cache.Clear()
		require.NoError(t, os.Rename(writeCachePNG(t, 10, 5), path))
		cache.Get(path, imbuf.FitWithin(7, 7))

		ref := imageRef{kind: imageRefSource, source: newImageFile(nil, path)}
		frame, _, _ := ref.drawFrame(ctx, imgFit(), false, false)
		require.NotNil(t, frame)
		require.Equal(t, image.Pt(4, 2), image.Pt(frame.X, frame.Y))
		require.Equal(t, 3, cache.Stats().Decoded)
	})

	for _, mode := range []string{"unfinished replacement", "covered replacement"} {
		t.Run(mode, func(t *testing.T) {
			started, release := make(chan struct{}), make(chan struct{})
			d := svg.Decoder()
			decode := d.Decode

			d.Decode = func(data []byte, plan imbuf.ImagePlan) (*imbuf.ImBuf, error) {
				if plan.IW == 16 {
					close(started)
					<-release
				}

				return decode(data, plan)
			}

			n := newTestImageWidget()
			ctx := NewContext(n)

			defer ctx.Free()

			cache := NewImageCache(d)
			cache.SetBudget(0)
			ctx.SetImageCache(cache)

			path := filepath.Join(t.TempDir(), "picture.svg")
			require.NoError(t, os.WriteFile(path, []byte(`<svg width="8" height="8"/>`), 0o600))
			n.SetImageSourceFS(nil, path, FitContain)

			_, ok := cache.Info(path)
			require.True(t, ok)

			if mode == "unfinished replacement" {
				require.NoError(t, os.Remove(path))
			}

			fit := imgFit()

			fit.Frame = 1
			cache.Prefetch(path, fit)
			cache.Clear()
			require.NoError(t, os.WriteFile(path, []byte(`<svg width="16" height="16"/>`), 0o600))

			_, ok = cache.Info(path)
			require.True(t, ok)

			done := make(chan struct{})

			go func() {
				cache.Prefetch(path, fit)
				close(done)
			}()

			<-started

			rect := Pixels(0, 0, 4, 4)
			rd := testFrame(gpu.NewRaster(4, 4))

			cache.Poll()
			rd.DrawNodeImageFit(n.BaseWidget(), FitContain, 1, [4]float32{0, 0, 4, 4}, 1)

			var pass *imagePass

			if mode == "covered replacement" {
				pass = imagePassBegin(ctx, rect)
			}

			close(release)
			<-done
			require.Empty(t, ctx.pending)
			require.Equal(t, 1, cache.Poll())

			if pass == nil {
				require.Equal(t, []image.Rectangle{rect}, ctx.pending)
			}

			cache.FrameBegin()
			cache.FrameBegin()

			frame := cache.peekWhole(path, fit)
			require.NotNil(t, frame)
			require.Equal(t, 16, frame.SrcX)

			if pass != nil {
				pass.endPass()
				cache.FrameBegin()
				cache.FrameBegin()
				require.Zero(t, cache.Stats().Entries)
			}
		})
	}
}

func TestImageCache_Poll(t *testing.T) {
	t.Run("replacement repaints and protects visible fit", func(t *testing.T) {
		cache := NewImageCache()
		cache.SetBudget(0)

		ctx := &Context{images: cache}
		path := writeCachePNG(t, 8, 8)
		cache.Prefetch(path, imgFit())
		cache.Clear()
		require.NoError(t, os.Rename(writeCachePNG(t, 16, 16), path))

		_, ok := cache.Info(path)
		require.True(t, ok)

		rect := Pixels(0, 0, 4, 4)
		ref := imageRef{kind: imageRefSource, source: newImageFile(nil, path)}

		var (
			late imageSubscription
			key  gpu.PixmapKey
		)

		cache.decode = func(_ string, target imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
			require.Equal(t, 1, cache.Poll())

			old, sub, _ := ref.drawFrame(ctx, imgFit(), false, false)
			require.NotNil(t, old)
			require.Equal(t, 8, old.SrcX)
			sub.register(ctx, rect, old.Key)

			late, key = sub, old.Key

			frame := imbuf.NewImBuf(4, 4, 1)

			frame.SrcX, frame.SrcY = 16, 16

			return frame, target
		}

		cache.Prefetch(path, imgFit())
		require.Empty(t, ctx.pending)
		require.Equal(t, 1, cache.Poll())
		require.Equal(t, []image.Rectangle{rect}, ctx.pending)
		cache.FrameBegin()
		cache.FrameBegin()

		frame := cache.peekWhole(path, imgFit())
		require.NotNil(t, frame)
		require.Equal(t, 16, frame.SrcX)

		other := &Context{images: cache}
		late.register(other, rect, key)
		require.Equal(t, []image.Rectangle{rect}, other.pending)
	})

	t.Run("explicit GIF frame probes once", func(t *testing.T) {
		d := gifcodec.Decoder()
		probe := d.Probe
		calls := 0

		d.Probe = func(data []byte) (imbuf.ImageInfo, bool) {
			calls++

			return probe(data)
		}

		cache := NewImageCache(d)
		path := writeGIF(t)
		fit := imgFit()

		fit.Frame = 2
		cache.Get(path, fit)
		require.Equal(t, 1, cache.Poll())

		info, ok := cache.Info(path)
		require.True(t, ok)
		require.Equal(t, 2, info.Frames)
		require.Equal(t, 1, calls)

		frame := cache.Get(path, fit)
		require.NotNil(t, frame)
		require.Equal(t, 1, frame.Frames)
		require.Equal(t, uint32(0xff0000ff), frame.Rect[0])
	})

	t.Run("resolved request keeps the first published pixels", func(t *testing.T) {
		cache := NewImageCache()
		path := writeCachePNG(t, 8, 8)
		cache.Prefetch(path, imgFit())

		_, ok := cache.Info(path)
		require.True(t, ok)

		var first *imbuf.ImBuf

		cache.decode = func(_ string, target imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
			require.Equal(t, 1, cache.Poll())

			first = cache.peekWhole(path, imgFit())
			require.NotNil(t, first)

			return imbuf.NewImBuf(4, 4, 1), target
		}

		cache.Prefetch(path, imgFit())
		require.Equal(t, 1, cache.Poll())
		require.Same(t, first, cache.peekWhole(path, imgFit()))
		require.Equal(t, 1, cache.Stats().Entries)
		require.Equal(t, int64(first.Size), cache.Stats().Bytes)
	})

	t.Run("deferred success survives resolved failure", func(t *testing.T) {
		cache := NewImageCache()
		path := writeCachePNG(t, 8, 8)
		cache.Prefetch(path, imgFit())

		_, ok := cache.Info(path)
		require.True(t, ok)
		require.NoError(t, os.Remove(path))

		cache.Prefetch(path, imgFit())
		require.Equal(t, 2, cache.Poll())

		frame, ok := cache.Scaled(path, imgFit())
		require.True(t, ok)
		require.NotNil(t, frame)
		require.Equal(t, 1, cache.Stats().Entries)
		require.Zero(t, cache.Stats().Pending)
	})

	t.Run("callback preserves the source frame count", func(t *testing.T) {
		cache := NewImageCache(gifcodec.Decoder())
		path := writeGIF(t)
		fit := imgFit()
		cache.Get(path, fit)
		require.Equal(t, 1, cache.Poll())
		require.NoError(t, os.Remove(path))

		cache.decode = func(_ string, target imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
			return imbuf.NewImBuf(4, 4, 1), target
		}

		fit.Frame = 1
		cache.Get(path, fit)
		require.Equal(t, 1, cache.Poll())

		info, ok := cache.Info(path)
		require.True(t, ok)
		require.Equal(t, 2, info.Frames)
	})

	t.Run("publication and readback refresh recency", func(t *testing.T) {
		cache := NewImageCache()
		cache.SetBudget(0)

		path := writeCachePNG(t, 8, 8)
		other := writeCachePNG(t, 8, 8)

		cache.Prefetch(other, imgFit())
		require.Equal(t, 1, cache.Poll())

		cache.Prefetch(path, imgFit())
		cache.Prefetch(other, imgFit())
		cache.FrameBegin()
		require.Equal(t, 1, cache.Poll())
		require.NotNil(t, cache.peekWhole(path, imgFit()))
		cache.FrameBegin()
		require.Equal(t, 1, cache.Stats().Entries)

		require.NotNil(t, cache.peekWhole(path, imgFit()))
		cache.FrameBegin()
		require.Equal(t, 1, cache.Stats().Entries)
		require.NotNil(t, cache.peekWhole(path, imgFit()))
	})

	t.Run("ImageCachePollOrdering", func(t *testing.T) {
		cache := NewImageCache()

		cache.SetBudget(1 << 20)

		path := writeCachePNG(t, 8, 8)
		target := imbuf.ImageFit{Fit: FitContain, BoxW: 4, BoxH: 4, PosX: 0.5, PosY: 0.5}

		require.Nil(t, cache.Get(path, target), "the first lookup only queues")

		st := cache.Stats()
		require.Equal(t, 1, st.Pending)
		require.Equal(t, 1, st.Entries)
		require.Equal(t, 0, st.Decoded)

		require.Equal(t, 1, cache.Poll())

		st = cache.Stats()
		require.Equal(t, 0, st.Pending)
		require.Equal(t, 1, st.Decoded)
		require.Positive(t, st.Bytes)

		ib := cache.Get(path, target)
		require.NotNil(t, ib)
		require.Equal(t, 4, ib.X)
		require.Equal(t, 4, ib.Y)
		require.Equal(t, 0, cache.Poll())

		info, ok := cache.Info(path)
		require.True(t, ok)
		require.Equal(t, imbuf.ImagePNG, info.Format)
		require.Equal(t, 8, info.Width)
		require.Equal(t, 8, info.Height)

		cache.Clear()

		st = cache.Stats()
		require.Equal(t, 0, st.Entries)
		require.Zero(t, st.Bytes)
	})

	t.Run("ImageStress", func(t *testing.T) {
		cache := NewImageCache()

		var n atomic.Int32

		cache.decode = func(src string, f imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
			k := n.Add(1)
			if k%3 == 0 {
				time.Sleep(time.Duration(k%5) * 100 * time.Microsecond)
			}

			if k%4 == 0 {
				return nil, f
			}

			return &imbuf.ImBuf{Size: 16}, f
		}

		keys := []string{"a", "b", "c", "d", "e"}

		var wg sync.WaitGroup

		for g := range 12 {
			wg.Go(func() {
				ctx := &Context{images: cache}

				for i := range 300 {
					k := keys[(g+i)%len(keys)]
					switch (g + i) % 7 {
					case 0:
						cache.Clear()
					case 1:
						ctx.SetImageCache(nil)
						ctx.SetImageCache(cache)
					case 2:
						cache.Tick()
						cache.FrameBegin()
					case 3:
						cache.Poll()
					case 4:
						imageNoteWaiter(ctx, k, image.Rect(0, 0, 1, 0), gpu.PixmapKey{})
					default:
						cache.Get(k, imgFit())
					}
				}
			})
		}

		wg.Wait()

		for range 3 {
			cache.Poll()
		}

		require.Equal(t, 0, cache.Stats().Pending)
		require.Zero(t, cache.Poll())
		cache.Clear()
		require.Zero(t, cache.Stats().Entries)
	})
}

func TestImageCache_Prefetch(t *testing.T) {
	cache := NewImageCache()

	path := writeCachePNG(t, 8, 8)

	cache.SetBudget(1)
	cache.Prefetch(path, imbuf.ImageFit{Fit: FitFill, BoxW: 4, BoxH: 4, PosX: 0.5, PosY: 0.5})
	require.Equal(t, 1, cache.Stats().Pending)
	require.Equal(t, 1, cache.Poll())
	require.Equal(t, 1, cache.Stats().Entries)

	// the entry is still inside the last generation window
	cache.FrameBegin()
	require.Equal(t, 1, cache.Stats().Entries)
	// now it may go
	cache.FrameBegin()

	st := cache.Stats()
	require.Equal(t, 0, st.Entries)
	require.Equal(t, 1, st.Evicted)
}

func TestImageCache_SetNotify(t *testing.T) {
	cache := NewImageCache()

	cache.SetBudget(1 << 20)

	path := writeCachePNG(t, 2, 2)
	calls := 0

	cache.SetNotify(func() {
		calls++

		require.Equal(t, 1, cache.Poll())
	})
	cache.Prefetch(path, imbuf.ImageFit{Fit: FitFill, BoxW: 2, BoxH: 2, PosX: 0.5, PosY: 0.5})
	require.Equal(t, 1, calls)
	require.Equal(t, 1, cache.Stats().Decoded)
}

func imgFit() imbuf.ImageFit {
	return imbuf.ImageFit{Fit: 1, BoxW: 4, BoxH: 4, PosX: 0.5, PosY: 0.5}
}

func TestImageCache_Get(t *testing.T) {
	t.Run("ImageSlowDecodeDoesNotBlockOtherKeys", func(t *testing.T) {
		cache := NewImageCache()

		release, started := make(chan struct{}), make(chan struct{})

		cache.decode = func(src string, f imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
			if src == "a" {
				close(started)
				<-release
			}

			return &imbuf.ImBuf{Size: 1}, f
		}

		go cache.Get("a", imgFit())

		<-started

		done := make(chan struct{})

		go func() {
			cache.Get("b", imgFit())
			cache.Stats()
			cache.FrameBegin()
			close(done)
		}()

		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("key b blocked by a slow decode of key a")
		}

		close(release)
	})

	t.Run("ImageSingleFlight", func(t *testing.T) {
		cache := NewImageCache()

		var calls atomic.Int32

		release := make(chan struct{})

		cache.decode = func(_ string, f imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
			calls.Add(1)
			<-release

			return &imbuf.ImBuf{Size: 1}, f
		}

		var wg sync.WaitGroup

		for range 16 {
			wg.Go(func() { cache.Get("a", imgFit()) })
		}

		require.Eventually(t, func() bool { return calls.Load() == 1 }, 5*time.Second, time.Millisecond)
		require.Equal(t, 1, cache.Stats().Pending)
		close(release)
		wg.Wait()
		require.Equal(t, int32(1), calls.Load())
		require.Equal(t, 1, cache.Poll())

		first := cache.Get("a", imgFit())
		require.NotNil(t, first)

		for range 4 {
			require.Same(t, first, cache.Get("a", imgFit()))
		}

		require.Equal(t, int32(1), calls.Load())
		require.Equal(t, 1, cache.Stats().Decoded)
	})
}

func TestImageCache_Exit(t *testing.T) {
	t.Run("blocked animation cannot restart after exit", func(t *testing.T) {
		path := writeGIF(t)
		started, release := make(chan struct{}), make(chan struct{})
		d := gifcodec.Decoder()
		decode := d.Decode

		var calls atomic.Int32

		d.Decode = func(data []byte, plan imbuf.ImagePlan) (*imbuf.ImBuf, error) {
			if calls.Add(1) == 1 {
				close(started)
				<-release
			}

			return decode(data, plan)
		}

		cache := NewImageCache(d)
		ctx := &Context{images: cache}
		ref := imageRef{kind: imageRefSource, source: newImageFile(nil, path)}
		done := make(chan *imbuf.ImBuf)

		go func() {
			frame, _, _ := ref.drawFrame(ctx, imgFit(), true, false)
			done <- frame
		}()

		<-started
		cache.Exit()
		close(release)

		frame := <-done

		require.Equal(t, int32(1), calls.Load())
		require.Nil(t, frame)
		require.Zero(t, cache.Stats().Sources)
		require.Zero(t, cache.Stats().Entries)
	})

	for _, name := range []string{"exit", "forget"} {
		t.Run(name, func(t *testing.T) {
			cache := NewImageCache()

			release, started := make(chan struct{}), make(chan struct{})

			cache.decode = func(_ string, f imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
				close(started)
				<-release

				return &imbuf.ImBuf{Size: 8}, f
			}

			ctx := &Context{images: cache}
			imageNoteWaiter(ctx, "a", image.Rect(0, 0, 1, 0), gpu.PixmapKey{})

			done := make(chan struct{})

			go func() {
				cache.Get("a", imgFit())
				close(done)
			}()

			<-started

			if name == "exit" {
				cache.Exit()
			} else {
				ctx.SetImageCache(nil)
				cache.Clear()
				cache.FrameBegin()
				cache.FrameBegin()
			}

			close(release)
			<-done
			cache.mu.Lock()

			for _, s := range cache.sources {
				require.Empty(t, s.waiters)
			}

			cache.mu.Unlock()

			if name == "exit" {
				require.Equal(t, 0, cache.Poll())

				st := cache.Stats()
				require.Zero(t, st.Entries)
				require.Zero(t, st.Pending)
				require.Zero(t, st.Bytes)

				return
			}

			require.Equal(t, 1, cache.Poll())
			require.Equal(t, 1, cache.Stats().Entries)
		})
	}
}

func writeGIF(t *testing.T) string {
	t.Helper()

	pal := color.Palette{color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}}
	frame := func(c color.Color) *image.Paletted {
		img := image.NewPaletted(image.Rect(0, 0, 4, 4), pal)
		for i := range img.Pix {
			if c == pal[0] {
				img.Pix[i] = 0
			} else {
				img.Pix[i] = 1
			}
		}

		return img
	}
	g := &gif.GIF{
		Image: []*image.Paletted{frame(pal[0]), frame(pal[1])},
		Delay: []int{5, 5},
	}
	path := filepath.Join(t.TempDir(), "anim.gif")
	f, err := os.Create(filepath.Clean(path))
	require.NoError(t, err)
	require.NoError(t, gif.EncodeAll(f, g))
	require.NoError(t, f.Close())

	return path
}

func TestImageNoteTimed(t *testing.T) {
	v := &TimedImage{}
	ctx := NewContext(nil)

	defer ctx.Free()

	_, drawErr := ctx.Render(gpu.NewRaster(220, 120), 220, 120, true)
	require.NoError(t, drawErr)

	rect, other := Pixels(10, 10, 192, 96), Pixels(10, 110, 100, 10)
	imageNoteTimed(ctx, v, rect)
	imageNoteTimed(ctx, v, other)

	v.Deadline = time.Now()
	v.Advance = func(time.Time) {
		v.Deadline = time.Time{}
		v.Invalidate()
	}

	require.NotZero(t, imageNextDue(ctx))

	pass := imagePassBegin(ctx, rect)
	imageNoteTimed(ctx, v, rect)
	pass.endPass()
	ctx.frameTimer()
	ctx.flushImageDamage()
	require.Contains(t, ctx.Dirty, rect)
	require.Contains(t, ctx.Dirty, other)
	require.Zero(t, v.Deadline)
	require.Zero(t, imageNextDue(ctx))

	_, drawErr = ctx.Render(gpu.NewRaster(220, 120), 220, 120, true)

	require.NoError(t, drawErr)
	v.Invalidate()
	ctx.flushImageDamage()
	require.Empty(t, ctx.Dirty, "the player is no longer visible")
}

func TestImageCache_Tick(t *testing.T) {
	t.Run("retry unavailable animation", func(t *testing.T) {
		cache := NewImageCache(gifcodec.Decoder())
		ctx := &Context{images: cache}
		path := writeGIF(t)
		_, ok := cache.Info(path)
		require.True(t, ok)
		require.NoError(t, os.Rename(path, path+".away"))

		ref := imageRef{kind: imageRefSource, source: newImageFile(nil, path)}
		rect := Pixels(0, 0, 4, 4)
		frame, _, _ := ref.drawFrame(ctx, imgFit(), true, false)
		require.Nil(t, frame)
		require.NoError(t, os.Rename(path+".away", path))

		frame, _, _ = ref.drawFrame(ctx, imgFit(), true, false)
		require.NotNil(t, frame)
		imageNoteWaiter(ctx, path, rect, frame.Key)
		require.NotZero(t, imageNextDue(ctx))
	})

	t.Run("intrinsic playback after header eviction", func(t *testing.T) {
		cache := NewImageCache(gifcodec.Decoder())
		ctx := &Context{images: cache}
		path := writeGIF(t)
		info, ok := cache.Info(path)
		require.True(t, ok)

		data, err := os.ReadFile(path)
		require.NoError(t, err)

		for i := range idleSourceLimit {
			cache.probe(strconv.Itoa(i), data)
		}

		ref := imageRef{kind: imageRefSource, source: newImageFile(nil, path)}
		frame, _, _ := ref.drawFrame(ctx, imgFit(), true, false)
		require.NotNil(t, frame)
		require.Equal(t, image.Pt(info.Width, info.Height), image.Pt(frame.X, frame.Y))
	})

	t.Run("shared GIF with different motion preferences", func(t *testing.T) {
		a, b := NewContext(nil), NewContext(nil)
		defer a.Free()
		defer b.Free()

		cache := NewImageCache(gifcodec.Decoder())
		a.SetImageCache(cache)
		b.SetImageCache(cache)
		b.SetAnimations(false)

		path := writeGIF(t)
		ref := imageRef{kind: imageRefSource, source: newImageFile(nil, path)}
		bounds := Pixels(0, 0, 4, 4)
		first, _, _ := ref.drawFrame(a, imgFit(), true, false)
		require.NotNil(t, first)

		pixel := first.Rect[0]

		imageNoteWaiter(a, path, bounds, gpu.PixmapKey{})
		imageNoteWaiter(b, path, bounds, gpu.PixmapKey{})

		cache.source(path).animDue = time.Now().Add(-time.Second)
		require.True(t, cache.Tick())

		still, _, _ := ref.drawFrame(b, imgFit(), true, false)
		require.NotNil(t, still)
		require.Equal(t, pixel, still.Rect[0])
		require.Empty(t, b.pending)
		b.SetAnimations(true)
		require.NotZero(t, b.timerDue)
	})

	t.Run("first callback cancels the other", func(t *testing.T) {
		ctx := NewContext(nil)
		defer ctx.Free()

		a, b := &TimedImage{Deadline: time.Now()}, &TimedImage{Deadline: time.Now()}
		calls := 0

		for _, src := range []*TimedImage{a, b} {
			src.Advance = func(time.Time) {
				calls++

				a.Advance, b.Advance = nil, nil
			}
			imageNoteTimed(ctx, src, Pixels(0, 0, 10, 10))
		}

		require.True(t, ctx.ImageCache().Tick())
		require.Equal(t, 1, calls)
	})

	t.Run("ImageTickRespectsReducedMotionForTimedImage", func(t *testing.T) {
		ctx := NewContext(nil)
		defer ctx.Free()

		cache := ctx.ImageCache()
		player := &TimedImage{}
		imageNoteTimed(ctx, player, Pixels(0, 0, 192, 96))

		deadline := time.Now()

		player.Deadline = deadline
		player.Advance = func(time.Time) { player.Deadline = time.Time{} }

		ctx.SetAnimations(false)
		require.Zero(t, imageNextDue(ctx))
		require.False(t, cache.Tick())
		require.Equal(t, deadline, player.Deadline)

		ctx.SetAnimations(true)
		require.True(t, cache.Tick())
		require.Zero(t, player.Deadline)
	})

	t.Run("ImageTickDamagesWithoutHoldingCacheLock", func(t *testing.T) {
		path := writeGIF(t)

		ctx := NewContext(nil)
		defer ctx.Free()

		cache := NewImageCache(gifcodec.Decoder())
		ctx.SetImageCache(cache)

		_, ok := cache.Info(path)
		require.True(t, ok)
		require.NotNil(t, testAnimFrame(cache, ctx, path, nil))

		src := cache.source(path)

		ctx.FullDirty = false

		done := make(chan struct{})

		var once sync.Once

		ctx.Host = HostFuncs{RequestFunc: func() {
			cache.Stats()
			cache.Poll()
			once.Do(func() { close(done) })
		}}
		src.animDue = time.Now().Add(-time.Second)

		imageNoteWaiter(ctx, path, Pixels(0, 0, 4, 4), gpu.PixmapKey{})

		go cache.Tick()

		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("host callback deadlocked on the image cache lock")
		}
	})
}

func TestImageCache_Source(t *testing.T) {
	path := writeGIF(t)

	ctx := NewContext(nil)
	defer ctx.Free()

	cache := NewImageCache(gifcodec.Decoder())
	ctx.SetImageCache(cache)

	_, ok := cache.Info(path)
	require.True(t, ok)

	src := cache.source(path)
	a := testAnimFrame(cache, ctx, path, nil)
	require.NotNil(t, a, "the GIF opens as an animation")
	require.NotNil(t, src.animFrame)

	first := src.animFrame.Rect[0]

	src.animDue = time.Now().Add(-time.Second) // due now

	require.False(t, cache.Tick(), "nobody draws it: paused")

	ctx.FullDirty = false
	imageNoteWaiter(ctx, path, Pixels(0, 0, 4, 4), gpu.PixmapKey{})
	require.NotZero(t, imageNextDue(ctx))
	require.True(t, cache.Tick(), "shown: the next frame advanced")
	require.NotEqual(t, first, src.animFrame.Rect[0], "the frame pixels changed")
	ctx.flushImageDamage()
	require.NotEmpty(t, ctx.Dirty, "only the waiter rect is damaged")

	ctx.SetAnimations(false)

	src.animDue = time.Now().Add(-time.Second)

	require.False(t, cache.Tick(), "reduced motion holds the frame")
	require.Zero(t, imageNextDue(ctx))
}
