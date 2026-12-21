// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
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

func TestContext_ImageCache(t *testing.T) {
	t.Run("IndependentRequests", func(t *testing.T) {
		require.Same(t, imageCache, (&Context{}).ImageCache())

		before := ImageStats()
		a, b := NewImageCache(), &ImageCache{}
		path := writeCachePNG(t, 4, 4)

		a.SetBudget(0)
		a.SetNotify(func(any) { require.Equal(t, 1, a.Poll()) }, nil)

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
		a.Exit()
		require.Same(t, second, b.Get(path, imgFit()))
		require.Equal(t, before, ImageStats())
	})

	t.Run("WidgetSourceRefresh", func(t *testing.T) {
		files := fstest.MapFS{}
		path := "picture.png"
		a, b := newTestImageWidget(), newTestImageWidget()

		for _, n := range []*testImageWidget{a, b} {
			ctx := NewContext(n)
			t.Cleanup(ctx.Free)
			ctx.SetImageCache(NewImageCache())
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

				ib, _, _ := n.ref.drawFrame(n.Ctx(), R(0, 0, 4, 4), imgFit(), false)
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
			ctx.SetImageCache(NewImageCache())

			ctx.FullDirty = false

			_, ok := ctx.ImageCache().Info(path)
			require.True(t, ok)
			require.NotNil(t, ctx.ImageCache().animFrame(path, nil))
			imageNoteWaiter(ctx, path, R(0, 0, 4, 4))

			ctx.ImageCache().source(path).animDue = Now() - time.Second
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
		rect := R(0, 0, 4, 4)

		for _, ctx := range []*Context{a, b} {
			ctx.SetImageCache(NewImageCache())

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

	c := NewImageCache()
	ctx.SetImageCache(c)

	path := writeGIF(t)
	_, ok := c.Info(path)
	require.True(t, ok)
	require.NotNil(t, c.animFrame(path, nil))

	rect := R(0, 0, 4, 4)
	imageNoteWaiter(ctx, path, rect)

	v := &TimedImage{}
	imageNoteTimed(ctx, v, rect)
	ctx.SetImageCache(c)
	require.Positive(t, imageNextDue(ctx))

	ctx.SetImageCache(nil)
	require.Same(t, imageCache, ctx.ImageCache())
	require.Empty(t, c.source(path).waiters)
	require.NotContains(t, c.timed, v)
	require.NotContains(t, v.caches, c)

	ctx.FullDirty = false
	c.source(path).animDue = Now() - time.Second
	require.False(t, c.Tick())

	v.SetFallbackFS(nil, "other.png")
	ctx.flushImageDamage()
	require.Empty(t, ctx.Dirty)
}

func TestImageCache_Clear(t *testing.T) {
	c := NewImageCache()
	ctx := NewContext(nil)

	defer ctx.Free()

	ctx.SetImageCache(c)

	_, drawErr := ctx.Render(gpu.NewRaster(4, 4), 4, 4, true)
	require.NoError(t, drawErr)

	path := writeGIF(t)
	info, ok := c.Info(path)
	require.True(t, ok)
	require.Equal(t, 4, info.Width)
	require.NotNil(t, c.animFrame(path, nil))
	imageNoteWaiter(ctx, path, R(0, 0, 4, 4))

	require.False(t, ctx.NeedsRender())

	data, err := os.ReadFile(writeCachePNG(t, 9, 5))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, data, 0o600))
	c.Clear()
	require.True(t, ctx.NeedsRender())

	info, ok = c.Info(path)
	require.True(t, ok)
	require.Equal(t, [2]int{9, 5}, [2]int{info.Width, info.Height})
	require.Nil(t, c.animFrame(path, nil))
}

func TestImagePassBegin(t *testing.T) {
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
		imagePassBegin(ctx, R(0, 0, 5, 10))
		require.NotContains(t, c.timed, v)
	})

	c := NewImageCache()
	a, b := NewContext(nil), NewContext(nil)

	defer a.Free()
	defer b.Free()

	a.SetImageCache(c)
	b.SetImageCache(c)

	a.FullDirty = false

	path := writeGIF(t)
	_, ok := c.Info(path)
	require.True(t, ok)
	require.NotNil(t, c.animFrame(path, nil))

	left, right := R(0, 0, 4, 4), R(8, 0, 4, 4)
	imageNoteWaiter(a, path, left)
	imageNoteWaiter(a, path, right)
	imageNoteWaiter(b, path, right)

	for range 2 {
		_, drawErr := b.Render(gpu.NewRaster(12, 4), 12, 4, true)
		require.NoError(t, drawErr)
	}

	require.Zero(t, imageNextDue(b))
	require.Positive(t, imageNextDue(a))
	imagePassBegin(a, right)
	require.Positive(t, imageNextDue(a))
	imagePassBegin(a, left)
	require.Zero(t, imageNextDue(a))
}

func TestNodeImageRef(t *testing.T) {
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

func TestImageData_SetImageSourceFS(t *testing.T) {
	t.Run("ImageFSRefresh", func(t *testing.T) {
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
	})

	t.Run("AnimatedImageFS", func(t *testing.T) {
		path := writeGIF(t)
		n := newTestImageWidget()
		n.SetImageSourceFS(os.DirFS(filepath.Dir(path)), "anim.gif", FitContain)

		w, h, ok := n.ImageSize()
		require.True(t, ok)
		require.Equal(t, [2]int{4, 4}, [2]int{w, h})

		key, data := nodeImageRef(n.BaseWidget()).source.resolve(imageCache)
		require.NotNil(t, imageCache.animFrame(key, data))
	})
}

func TestImagePoll(t *testing.T) {
	t.Run("ImageCachePollOrdering", func(t *testing.T) {
		ImageExit()
		defer ImageExit()

		SetImageBudget(1 << 20)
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
	})

	t.Run("ImageStress", func(t *testing.T) {
		ImageExit()
		defer ImageExit()

		var n atomic.Int32

		stubDecode(t, func(src string, f imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
			k := n.Add(1)
			if k%3 == 0 {
				time.Sleep(time.Duration(k%5) * 100 * time.Microsecond)
			}

			if k%4 == 0 {
				return nil, f
			}

			return &imbuf.ImBuf{Size: 16}, f
		})

		keys := []string{"a", "b", "c", "d", "e"}

		var wg sync.WaitGroup

		for g := range 12 {
			wg.Go(func() {
				ctx := &Context{}

				for i := range 300 {
					k := keys[(g+i)%len(keys)]
					switch (g + i) % 7 {
					case 0:
						ClearImageCache()
					case 1:
						imageForgetContext(ctx)
					case 2:
						ImageTick()
						ImageFrameBegin()
					case 3:
						ImagePoll()
					case 4:
						imageNoteWaiter(ctx, k, Rect{Xmin: 0, Xmax: 1})
					default:
						ImageCacheGet(k, imgFit())
					}
				}
			})
		}

		wg.Wait()

		for range 3 {
			ImagePoll()
		}

		require.Equal(t, 0, ImageStats().Pending)
		require.Zero(t, ImagePoll())
		ClearImageCache()
		require.Zero(t, ImageStats().Entries)
	})
}

func TestImageCachePrefetch(t *testing.T) {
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

func TestSetImageNotify(t *testing.T) {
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

func stubDecode(t *testing.T, fn func(string, imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit)) {
	t.Helper()

	old := imageCache.decode

	imageCache.decode = fn

	t.Cleanup(func() { imageCache.decode = old })
}

func imgFit() imbuf.ImageFit {
	return imbuf.ImageFit{Fit: 1, BoxW: 4, BoxH: 4, PosX: 0.5, PosY: 0.5}
}

func TestImageCacheGet(t *testing.T) {
	t.Run("ImageSlowDecodeDoesNotBlockOtherKeys", func(t *testing.T) {
		ImageExit()
		defer ImageExit()

		release, started := make(chan struct{}), make(chan struct{})

		stubDecode(t, func(src string, f imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
			if src == "a" {
				close(started)
				<-release
			}

			return &imbuf.ImBuf{Size: 1}, f
		})

		go ImageCacheGet("a", imgFit())

		<-started

		done := make(chan struct{})

		go func() {
			ImageCacheGet("b", imgFit())
			ImageStats()
			ImageFrameBegin()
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
		ImageExit()
		defer ImageExit()

		var calls atomic.Int32

		release := make(chan struct{})

		stubDecode(t, func(_ string, f imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
			calls.Add(1)
			<-release

			return &imbuf.ImBuf{Size: 1}, f
		})

		var wg sync.WaitGroup

		for range 16 {
			wg.Go(func() { ImageCacheGet("a", imgFit()) })
		}

		require.Eventually(t, func() bool { return calls.Load() == 1 }, 5*time.Second, time.Millisecond)
		require.Equal(t, 1, ImageStats().Pending)
		close(release)
		wg.Wait()
		require.Equal(t, int32(1), calls.Load())
		require.Equal(t, 1, ImagePoll())

		first := ImageCacheGet("a", imgFit())
		require.NotNil(t, first)

		for range 4 {
			require.Same(t, first, ImageCacheGet("a", imgFit()))
		}

		require.Equal(t, int32(1), calls.Load())
		require.Equal(t, 1, ImageStats().Decoded)
	})
}

func TestImageExit(t *testing.T) {
	for name, drop := range map[string]func(){
		"exit":   ImageExit,
		"forget": nil,
	} {
		t.Run(name, func(t *testing.T) {
			ImageExit()
			defer ImageExit()

			release, started := make(chan struct{}), make(chan struct{})

			stubDecode(t, func(_ string, f imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
				close(started)
				<-release

				return &imbuf.ImBuf{Size: 8}, f
			})

			ctx := &Context{}
			imageNoteWaiter(ctx, "a", Rect{Xmin: 0, Xmax: 1})

			done := make(chan struct{})

			go func() {
				ImageCacheGet("a", imgFit())
				close(done)
			}()

			<-started

			if drop != nil {
				drop()
			} else {
				imageForgetContext(ctx)
				ClearImageCache()
				ImageFrameBegin()
				ImageFrameBegin()
			}

			close(release)
			<-done
			imageCache.mu.Lock()

			for _, s := range imageCache.sources {
				require.Empty(t, s.waiters)
			}

			imageCache.mu.Unlock()

			if drop != nil {
				require.Equal(t, 0, ImagePoll())

				st := ImageStats()
				require.Zero(t, st.Entries)
				require.Zero(t, st.Pending)
				require.Zero(t, st.Bytes)

				return
			}

			require.Equal(t, 1, ImagePoll())
			require.Equal(t, 1, ImageStats().Entries)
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
	f, err := os.Create(path)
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

	rect, other := R(10, 10, 192, 96), R(10, 110, 100, 10)
	imageNoteTimed(ctx, v, rect)
	imageNoteTimed(ctx, v, other)

	v.Deadline = time.Second
	v.Advance = func(time.Duration) {
		v.Deadline = 0
		v.Invalidate()
	}

	require.Positive(t, imageNextDue(ctx))

	imagePassBegin(ctx, rect)
	imageNoteTimed(ctx, v, rect)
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

func TestImageTick(t *testing.T) {
	t.Run("first callback cancels the other", func(t *testing.T) {
		ctx := NewContext(nil)
		defer ctx.Free()

		ctx.SetImageCache(NewImageCache())

		a, b := &TimedImage{Deadline: 1}, &TimedImage{Deadline: 1}
		calls := 0

		for _, src := range []*TimedImage{a, b} {
			src.Advance = func(time.Duration) {
				calls++

				a.Advance, b.Advance = nil, nil
			}
			imageNoteTimed(ctx, src, R(0, 0, 10, 10))
		}

		require.True(t, ctx.ImageCache().Tick())
		require.Equal(t, 1, calls)
	})

	t.Run("ImageTickRespectsReducedMotionForTimedImage", func(t *testing.T) {
		ctx := NewContext(nil)
		defer ctx.Free()

		player := &TimedImage{}
		imageNoteTimed(ctx, player, R(0, 0, 192, 96))

		player.Deadline = time.Second
		player.Advance = func(time.Duration) { player.Deadline = 0 }

		defer SetAnimations(AnimationsEnabled())

		SetAnimations(false)
		require.Zero(t, imageNextDue(ctx))
		require.False(t, ImageTick())
		require.Equal(t, time.Second, player.Deadline)

		SetAnimations(true)
		require.True(t, ImageTick())
		require.Zero(t, player.Deadline)
	})

	t.Run("ImageTickDamagesWithoutHoldingCacheLock", func(t *testing.T) {
		path := writeGIF(t)
		src := imageSourceGet(path)
		_, ok := imageCache.sourceInfo(src, nil)
		require.True(t, ok)
		require.NotNil(t, imageCache.sourceAnim(src, nil))

		ctx := NewContext(nil)
		defer ctx.Free()

		ctx.FullDirty = false

		done := make(chan struct{})

		var once sync.Once

		ctx.Host = HostFuncs{RequestFunc: func() {
			ImageStats()
			ImagePoll()
			once.Do(func() { close(done) })
		}}
		src.animDue = Now() - time.Second

		imageNoteWaiter(ctx, path, R(0, 0, 4, 4))

		go ImageTick()

		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("host callback deadlocked on the image cache lock")
		}
	})
}

func TestImageSourceGet(t *testing.T) {
	path := writeGIF(t)
	src := imageSourceGet(path)
	_, ok := imageCache.sourceInfo(src, nil)
	require.True(t, ok)

	a := imageCache.sourceAnim(src, nil)
	require.NotNil(t, a, "the GIF opens as an animation")
	require.NotNil(t, src.animFrame)

	first := src.animFrame.Rect[0]

	src.animDue = Now() - time.Second // due now

	require.False(t, ImageTick(), "nobody draws it: paused")

	ctx := NewContext(nil)

	ctx.FullDirty = false
	imageNoteWaiter(ctx, path, R(0, 0, 4, 4))
	require.Positive(t, imageNextDue(ctx))
	require.True(t, ImageTick(), "shown: the next frame advanced")
	require.NotEqual(t, first, src.animFrame.Rect[0], "the frame pixels changed")
	ctx.flushImageDamage()
	require.NotEmpty(t, ctx.Dirty, "only the waiter rect is damaged")

	defer SetAnimations(true)

	SetAnimations(false)

	src.animDue = Now() - time.Second

	require.False(t, ImageTick(), "reduced motion holds the frame")
	require.Zero(t, imageNextDue(ctx))
}
