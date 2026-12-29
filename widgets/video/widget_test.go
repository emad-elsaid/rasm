// SPDX-License-Identifier: GPL-3.0-or-later

package video

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"testing/fstest"
	"time"
	"weak"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/internal/videoclip"
	imagewidget "github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/stretchr/testify/require"
)

type slowReader struct {
	*bytes.Reader

	delay time.Duration
	reads int
}

func TestVideo_Layout(t *testing.T) {
	rd := rasm.NewRenderer()
	widget := rasm.Init(&Video{})
	player := Open("movie.mp4")
	widget.SetVideo(player, rasm.FitContain)

	require.Equal(t, a11y.RoleVideo, widget.Meta.A11yRole)
	require.Same(t, player, widget.Video())
	require.Equal(t, rasm.FitContain, widget.ImageFit)

	width, height := widget.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
	require.InDelta(t, 300*rd.Px(), width, 0)
	require.InDelta(t, 150*rd.Px(), height, 0)

	widget.SetVideo(nil, 0)
	require.Nil(t, widget.Video())
}

func TestVideo_Poster(t *testing.T) {
	rd := rasm.NewRenderer()
	player := Open("missing.mp4")
	player.SetPoster(writeCachePNG(t, 8, 6))

	widget := rasm.Init(&Video{})
	widget.SetVideo(player, rasm.FitFill)

	width, height := widget.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
	require.InDelta(t, 8, width, 0)
	require.InDelta(t, 6, height, 0)

	raster := coretest.Frame(rd, 20, 16)

	layoutRD := rasm.RendererOf(widget)
	rasm.Layout(widget, layoutRD, rasm.Tight(20, 16)).At(layoutRD, 0, 0)

	rd.Bounds = widget.Box()
	widget.Draw(rd)
	require.Equal(t, Error, player.State())
	require.NotZero(t, pixel(raster, 10, 8)&0xffffff)
}

func TestVideo_Draw(t *testing.T) {
	view := rasm.Init(&Video{ImageFit: rasm.FitContain})
	frame := imbuf.FromRGBA([]byte{255, 0, 0, 255}, 1, 1, 0)
	view.SetTimedImage(&rasm.TimedImage{Frame: frame}, rasm.FitFill)

	rd := rasm.NewRenderer()
	r := coretest.Frame(rd, 12, 4)
	rasm.Layout(view, rd, rasm.Tight(12, 4)).At(rd, 0, 0)

	rd.Bounds = view.Box()
	view.Draw(rd)
	require.NotZero(t, r.Pixels()[0])
	require.Equal(t, "fill", view.Fit())

	view.ImageFit = rasm.FitContain

	clear(r.Pixels())

	rd.Bounds = view.Box()
	view.Draw(rd)
	require.Zero(t, r.Pixels()[0])
	require.NotZero(t, r.Pixels()[6])
}

func TestVideo_SetVideo(t *testing.T) {
	t.Run("the current fit applies to a borrowed player", func(t *testing.T) {
		view := rasm.Init(&Video{ImageFit: rasm.FitNone})
		view.SetVideo(OpenReader(bytes.NewReader(videoclip.Bytes())), rasm.FitFill)
		require.Equal(t, "fill", view.Fit())

		view.ImageFit = rasm.FitCover
		require.Equal(t, "cover", view.Fit())
	})

	t.Run("source callbacks follow the displayed player", func(t *testing.T) {
		view := &Video{Source: bytes.NewReader(videoclip.Bytes())}

		view.OnState = func(state int) {
			require.NotNil(t, view.Video())
			require.Equal(t, Playing, state)
			require.Equal(t, state, view.Video().State())
		}
		view.Init()
		require.Nil(t, view.Source)

		player := view.Video()

		var states []int

		view.OnState = func(state int) { states = append(states, state) }

		player.Pause()
		require.Equal(t, []int{Paused}, states)

		replacement := OpenReader(bytes.NewReader(videoclip.Bytes()))

		var borrowed []int

		replacement.SetListener(func(_ *Player, state int) { borrowed = append(borrowed, state) })
		view.SetVideo(replacement, rasm.FitFill)
		player.Play()
		replacement.Pause()
		require.Equal(t, []int{Paused}, states)
		require.Equal(t, []int{Paused}, borrowed)
	})

	t.Run("freeing the view during the end notification stops delivery", func(t *testing.T) {
		view := rasm.Init(&Video{Source: bytes.NewReader(videoclip.Bytes())})
		player := view.Video()

		view.OnState = func(state int) {
			require.Equal(t, Ended, state)
			view.Free()
		}
		view.OnEnded = func() { t.Error("callback after Free") }

		player.Seek(player.Duration())
		finishSeek(t, player)
		player.advance(player.image.Deadline)
		require.Nil(t, view.Video())
		player.Play()
		require.Equal(t, Playing, player.State())
	})

	t.Run("keeping the player does not retain the view", func(t *testing.T) {
		player, ref := func() (*Player, weak.Pointer[Video]) {
			view := rasm.Init(&Video{Source: bytes.NewReader(videoclip.Bytes())})

			return view.Video(), weak.Make(view)
		}()

		require.Eventually(t, func() bool {
			runtime.GC()

			return ref.Value() == nil
		}, 5*time.Second, 10*time.Millisecond)
		player.Pause()
		require.Equal(t, Paused, player.State())
	})

	t.Run("replacing the image releases the player", func(t *testing.T) {
		view := rasm.Init(&Video{})
		ref := func() weak.Pointer[Player] {
			p := Open("movie.mp4")
			view.SetVideo(p, rasm.FitContain)

			return weak.Make(p)
		}()

		view.SetImage([]byte{255, 0, 0, 255}, 1, 1)
		require.Eventually(t, func() bool {
			runtime.GC()

			return ref.Value() == nil
		}, 5*time.Second, 10*time.Millisecond)
		require.Nil(t, view.Video())
	})

	player := OpenFS(fstest.MapFS{"sample.mp4": {Data: videoclip.Bytes()}}, "sample.mp4")
	mount := func() *rasm.Context {
		view := rasm.Init(&Video{})
		view.SetVideo(player, rasm.FitContain)

		ctx := rasm.NewContext(view)
		t.Cleanup(ctx.Free)
		ctx.SetImageCache(rasm.NewImageCache())

		_, err := ctx.Render(gpu.NewRaster(192, 96), 192, 96, true)
		require.NoError(t, err)

		return ctx
	}
	a, b := mount(), mount()

	require.Equal(t, Playing, player.State())
	require.NotZero(t, player.image.Deadline)

	a.SetAnimations(false)

	player.image.Deadline = time.Now()

	require.False(t, a.ImageCache().Tick())
	require.Zero(t, player.Time())

	a.SetAnimations(true)
	require.True(t, a.ImageCache().Tick())
	require.LessOrEqual(t, (player.Time() - time.Second/12).Abs(), time.Microsecond)
	require.False(t, b.ImageCache().Tick(), "wait for the frame to be drawn")
	require.True(t, a.NeedsRender())
	require.True(t, b.NeedsRender())
}

func TestVideo_Init(t *testing.T) {
	t.Run("seek in borrowed source without a control overlay", func(t *testing.T) {
		src := bytes.NewReader(videoclip.Bytes())

		_, err := src.Seek(10, io.SeekStart)
		require.NoError(t, err)

		widget := rasm.Init(&Video{Source: src, Paused: true, ImageFit: rasm.FitFill})
		player := widget.Video()
		require.NoError(t, player.Err())
		require.Equal(t, Paused, player.State())

		ctx := rasm.NewContext(widget)
		t.Cleanup(ctx.Free)

		r := gpu.NewRaster(240, 120)
		_, drawErr := ctx.Render(r, 240, 120, true)
		require.NoError(t, drawErr)

		first := pixel(r, 100, 30)
		pos, err := src.Seek(0, io.SeekCurrent)
		require.NoError(t, err)
		require.Nil(t, ctx.HitAt(15, 105))

		drawSeek := func(target time.Duration) {
			player.Seek(target)

			for i := 0; player.seeking && i < 16; i++ {
				require.True(t, ctx.NeedsRender())

				_, drawErr = ctx.Render(r, 240, 120, false)
				require.NoError(t, drawErr)
			}

			require.False(t, player.seeking)
		}

		drawSeek(player.Duration() / 2)
		require.NotEqual(t, first, pixel(r, 100, 30))

		later, err := src.Seek(0, io.SeekCurrent)
		require.NoError(t, err)
		require.Greater(t, later, pos)

		drawSeek(0)
		require.Equal(t, first, pixel(r, 100, 30))

		rewound, err := src.Seek(0, io.SeekCurrent)
		require.NoError(t, err)
		require.Less(t, rewound, later)
	})

	t.Run("file stays open for caller", func(t *testing.T) {
		file, err := os.Open("../../internal/videoclip/sample.mp4")
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, file.Close()) })

		player := rasm.Init(&Video{Source: file}).Video()
		require.NoError(t, player.Err())
		require.Equal(t, Playing, player.State())
		require.Equal(t, 4*time.Second, player.Duration())
	})

	t.Run("seek failure reaches caller", func(t *testing.T) {
		file, err := os.Open("../../internal/videoclip/sample.mp4")
		require.NoError(t, err)
		require.NoError(t, file.Close())

		player := rasm.Init(&Video{Source: file}).Video()
		require.Equal(t, Error, player.State())
		require.ErrorIs(t, player.Err(), os.ErrClosed)
	})

	t.Run("lost source during seek is not a normal ending", func(t *testing.T) {
		file, err := os.Open("../../internal/videoclip/sample.mp4")
		require.NoError(t, err)

		ended := false
		view := rasm.Init(&Video{Source: file, OnEnded: func() { ended = true }})
		player := view.Video()
		require.NoError(t, player.Err())
		require.NoError(t, file.Close())

		player.Seek(time.Second)
		player.prepare()
		require.False(t, ended)
		require.Equal(t, Error, player.State())
		require.ErrorIs(t, player.Err(), os.ErrClosed)
	})

	t.Run("reject oversized source before decoding", func(t *testing.T) {
		src := io.NewSectionReader(bytes.NewReader(nil), 0, imbuf.ImBufMaxFileBytes+1)
		player := rasm.Init(&Video{Source: src}).Video()
		require.ErrorIs(t, player.Err(), ErrUnsupported)
		require.ErrorContains(t, player.Err(), "exceeds")
	})

	t.Run("InvalidSource", func(t *testing.T) {
		states := make([]int, 0, 2)
		ended := 0
		n := rasm.Init(&Video{
			Source:     bytes.NewReader([]byte("invalid")),
			Repeat:     true,
			PosterPath: "poster.png",
			ImageFit:   rasm.FitCover,
			Paused:     true,
			OnState:    func(s int) { states = append(states, s) },
			OnEnded:    func() { ended++ },
		})
		require.Equal(t, "video", n.Type())
		require.Equal(t, rasm.FitCover, n.ImageFit)
		require.True(t, n.Loop())

		require.Equal(t, "poster.png", n.Poster())
		require.Equal(t, "cover", n.Fit())
		require.False(t, n.Autoplay())

		player := n.Video()
		require.NotNil(t, player)
		require.Equal(t, Error, player.State())
		require.NotEmpty(t, states)
		require.Equal(t, Error, states[0], "the failed load is reported")
		require.Zero(t, ended)

		_, _, ok := n.ImageSize()
		require.False(t, ok, "no frames are decoded")

		player.Play()
		player.Pause()
		player.Seek(time.Second)
		require.Equal(t, Error, player.State())
	})

	t.Run("NilVideo", func(t *testing.T) {
		var video *Video

		require.Equal(t, "contain", video.Fit())
	})

	t.Run("VideoDefaults", func(t *testing.T) {
		empty := rasm.Init(&Video{})
		require.Equal(t, "video", empty.Type())
		require.Nil(t, empty.Video())
		require.Equal(t, Error, empty.Video().State())
		require.Equal(t, "fill", empty.Fit())
		empty.Video().Play()
		empty.Video().Pause()
		empty.Video().Seek(time.Second)

		require.Equal(t, "contain", rasm.Init(&Video{Source: bytes.NewReader(nil), ImageFit: rasm.FitContain}).Fit())
		require.True(t, rasm.Init(&Video{Source: bytes.NewReader(nil)}).Autoplay())
	})
}

func TestOpen(t *testing.T) {
	t.Run("NilVideo", func(t *testing.T) {
		require.Nil(t, Open(""))

		var v *Player

		require.Equal(t, Error, v.State())
		require.Zero(t, v.Time())
		require.Zero(t, v.Duration())

		w, h, ok := v.Size()

		require.False(t, ok)
		require.Zero(t, w)
		require.Zero(t, h)
		require.Zero(t, v.Texture(nil, 10, 10))
	})

	t.Run("ZeroValue", func(t *testing.T) {
		var v Player

		prev := gpu.NewTexture(1, 1, nil, 0)
		require.Same(t, prev, v.Texture(prev, 100, 100))
		require.Equal(t, Error, v.State())
		require.ErrorIs(t, v.Err(), os.ErrNotExist)
	})

	t.Run("VideoMissingFile", func(t *testing.T) {
		v := Open("movie.mp4")
		require.NotNil(t, v)
		require.Equal(t, Loading, v.State())
		require.NoError(t, v.Err())

		require.Zero(t, v.Time())
		require.Zero(t, v.Duration())

		_, _, ok := v.Size()
		require.False(t, ok)

		var states []int

		v.SetListener(func(player *Player, state int) {
			require.Same(t, v, player)

			states = append(states, state)
		})

		prev := gpu.NewTexture(1, 1, nil, 0)
		require.Same(t, prev, v.Texture(prev, 100, 100))
		require.Equal(t, Error, v.State())
		require.ErrorIs(t, v.Err(), os.ErrNotExist)
		require.Equal(t, []int{Error}, states)

		// The texture passed in comes back unchanged; no first frame is invented.
		require.Same(t, prev, v.Texture(prev, 100, 100))
		require.Len(t, states, 1, "the state does not change twice")

		checkErrorControls(t, v)
	})

	t.Run("VideoPlayback", func(t *testing.T) {
		v := OpenFS(fstest.MapFS{"sample.mp4": {Data: videoclip.Bytes()}}, "sample.mp4")

		var states []int

		v.SetListener(func(_ *Player, state int) {
			states = append(states, state)
		})

		v.Pause()
		require.NoError(t, v.Err())
		require.Equal(t, 4*time.Second, v.Duration())

		w, h, ok := v.Size()
		require.True(t, ok)
		require.Equal(t, [2]int{192, 96}, [2]int{w, h})

		tex := v.Texture(nil, 48, 48)
		require.NotNil(t, tex)

		defer tex.Free()

		w, h, rgba, gen, ok := tex.Data()
		require.True(t, ok)
		require.Equal(t, [2]int{48, 24}, [2]int{w, h})

		first := string(rgba)

		require.Same(t, tex, v.Texture(tex, 48, 48))

		_, _, _, nextGen, _ := tex.Data()
		require.Equal(t, gen, nextGen, "paused frame is not uploaded twice")

		require.True(t, tex.Update(0, 0, 1, 1, []byte{rgba[0] ^ 255, 0, 0, 0}, 4))
		require.Same(t, tex, v.Texture(tex, 48, 48))

		_, _, rgba, _, _ = tex.Data()
		require.Equal(t, first[:4], string(rgba[:4]), "restore an externally modified frame")

		v.Seek(1520 * time.Millisecond)
		finishSeek(t, v)
		require.Equal(t, 1500*time.Millisecond, v.Time())
		require.Same(t, tex, v.Texture(tex, 48, 48))

		_, _, rgba, _, _ = tex.Data()
		require.NotEqual(t, first, string(rgba))

		v.Seek(10 * time.Second)
		finishSeek(t, v)
		require.LessOrEqual(t, (v.Time() - 47*time.Second/12).Abs(), time.Microsecond)
		v.Play()
		advanceVideoTexture(v, tex)
		require.Equal(t, Ended, v.State())

		v.Play()
		require.Zero(t, v.Time())
		v.SetLoop(true)
		v.Seek(4 * time.Second)
		finishSeek(t, v)
		advanceVideoTexture(v, tex)
		require.Zero(t, v.Time())
		require.Equal(t, []int{Paused, Playing, Ended, Playing}, states)
	})

	t.Run("VideoInvalidSource", func(t *testing.T) {
		files := fstest.MapFS{"corrupt.mp4": {Data: []byte("not a movie")}}
		v := OpenFS(files, "corrupt.mp4")
		v.Play()
		require.ErrorIs(t, v.Err(), ErrUnsupported)
		require.Equal(t, Error, v.State())
		require.Zero(t, v.Texture(nil, 0, 0))
	})
}

func TestOpenFS(t *testing.T) {
	path := writeCachePNG(t, 4, 3)
	v := OpenFS(os.DirFS(filepath.Dir(path)), "missing.mp4")
	v.SetPoster(filepath.Base(path))
	v.Play()
	require.ErrorIs(t, v.Err(), os.ErrNotExist)

	w, h, ok := v.Size()
	require.True(t, ok)
	require.Equal(t, [2]int{4, 3}, [2]int{w, h})
}

func TestPlayer_Time(t *testing.T) {
	v := Open("../../internal/videoclip/sample.mp4")
	v.SetRate(2)

	for i := range 48 {
		v.prepare()
		require.NotNil(t, v.image.Frame)
		require.NoError(t, v.Err())
		require.LessOrEqual(t, (v.Time() - time.Duration(i)*time.Second/12).Abs(), time.Microsecond)
		v.advance(v.image.Deadline)
	}

	require.Equal(t, Ended, v.State())
}

func TestPlayer_Seek(t *testing.T) {
	t.Run("opening read consumes the first draw budget", func(t *testing.T) {
		want := &slowReader{Reader: bytes.NewReader(videoclip.Bytes())}
		require.NoError(t, OpenReader(want).openMovie())

		for _, target := range []time.Duration{0, 3990 * time.Millisecond} {
			src := &slowReader{Reader: bytes.NewReader(videoclip.Bytes()), delay: 5 * time.Millisecond}
			v := OpenReader(src)
			v.Seek(target)

			pending := v.prepare()
			require.NoError(t, v.Err())
			require.Equal(t, want.reads, src.reads)
			require.True(t, pending)
			require.Nil(t, v.image.Frame)

			src.delay = 0

			finishSeek(t, v)
			require.NotNil(t, v.image.Frame)
			require.Less(t, (target - v.Time()).Abs(), time.Second/12)
		}
	})

	t.Run("yield after a slow keyframe read", func(t *testing.T) {
		src := &slowReader{Reader: bytes.NewReader(videoclip.Bytes())}
		v := OpenReader(src)
		v.prepare()
		require.NoError(t, v.Err())

		first := v.image.Frame

		src.delay = 5 * time.Millisecond

		v.Seek(0)
		require.True(t, v.prepare())
		require.Same(t, first, v.image.Frame)
		require.NotNil(t, v.next)
		require.Equal(t, v.origin, v.next.Timestamp)

		src.delay = 0

		finishSeek(t, v)
		require.NotSame(t, first, v.image.Frame)
		require.Zero(t, v.Time())
	})

	t.Run("suspend playback deadlines until the target is ready", func(t *testing.T) {
		v := OpenReader(bytes.NewReader(videoclip.Bytes()))
		v.prepare()

		deadline := v.image.Deadline
		require.NotZero(t, deadline)

		v.Seek(3990 * time.Millisecond)
		require.Zero(t, v.image.Deadline)
		require.True(t, v.prepare())
		require.Zero(t, v.image.Deadline)

		first := v.image.Frame
		v.advance(deadline)
		require.Same(t, first, v.image.Frame)
		require.Equal(t, Playing, v.State())
		finishSeek(t, v)
		require.NotSame(t, first, v.image.Frame)
		require.NotZero(t, v.image.Deadline)
	})

	t.Run("coalesce before opening the reader", func(t *testing.T) {
		src := bytes.NewReader(videoclip.Bytes())
		v := OpenReader(src)
		v.Seek(3990 * time.Millisecond)
		v.Pause()
		v.Seek(time.Second)

		pos, err := src.Seek(0, io.SeekCurrent)
		require.NoError(t, err)
		require.Zero(t, pos)
		require.Equal(t, Loading, v.State())

		finishSeek(t, v)
		require.NoError(t, v.Err())
		require.Equal(t, Paused, v.State())
		require.Equal(t, time.Second, v.Time())
	})

	t.Run("defer seek errors until drawing", func(t *testing.T) {
		v := OpenReader(bytes.NewReader(nil))
		v.Seek(time.Second)
		require.NoError(t, v.Err())
		v.prepare()
		require.ErrorIs(t, v.Err(), ErrUnsupported)
	})

	t.Run("shared views prepare once and publish together", func(t *testing.T) {
		a := rasm.Init(&Video{Source: bytes.NewReader(videoclip.Bytes()), Paused: true, ImageFit: rasm.FitContain})
		b := rasm.Init(&Video{})
		v := a.Video()
		b.SetVideo(v, rasm.FitContain)

		ctx := rasm.NewContext(rasm.Init(&row.Row{Content: []rasm.Widget{a, b}}))
		t.Cleanup(ctx.Free)

		r := gpu.NewRaster(384, 96)
		_, err := ctx.Render(r, 384, 96, true)
		require.NoError(t, err)

		calls := 0

		v.image.Prepare = func() bool {
			calls++

			return v.prepare()
		}

		first := v.image.Frame
		v.Seek(3990 * time.Millisecond)

		requests := 0

		ctx.Host = rasm.HostFuncs{RequestFunc: func() { requests++ }}

		for i := range 16 {
			require.True(t, ctx.NeedsRender())

			_, err = ctx.Render(r, 384, 96, i == 0)
			require.NoError(t, err)
			require.Equal(t, i+1, calls)

			if i == 0 {
				require.Equal(t, 2, requests, "one redraw per visible copy")
			}

			if v.image.Frame != first {
				break
			}
		}

		require.False(t, v.seeking)

		require.Equal(t, a.Box().W, b.Box().W)

		for y := range 96 {
			line := r.Pixels()[y*384 : (y+1)*384]
			require.Equal(t, line[a.Box().X:a.Box().X+a.Box().W], line[b.Box().X:b.Box().X+b.Box().W])
		}
	})

	t.Run("supersede a paused seek through a borrowed timed image", func(t *testing.T) {
		view := rasm.Init(&Video{Source: bytes.NewReader(videoclip.Bytes()), Paused: true})
		v := view.Video()
		borrower := rasm.Init(&imagewidget.Image{})
		borrower.SetTimedImage(view.TimedImage(), rasm.FitContain)

		ctx := rasm.NewContext(borrower)
		t.Cleanup(ctx.Free)
		ctx.SetAnimations(false)

		r := gpu.NewRaster(192, 96)
		_, err := ctx.Render(r, 192, 96, true)
		require.NoError(t, err)

		first := v.image.Frame
		v.Seek(3990 * time.Millisecond)
		require.Same(t, first, v.image.Frame)
		require.Equal(t, 3990*time.Millisecond, v.Time())

		_, err = ctx.Render(r, 192, 96, false)
		require.NoError(t, err)
		require.Same(t, first, v.image.Frame)
		require.True(t, ctx.NeedsRender())

		v.Seek(1990 * time.Millisecond)
		require.Same(t, first, v.image.Frame)

		for range 16 {
			require.True(t, ctx.NeedsRender())

			_, err = ctx.Render(r, 192, 96, false)
			require.NoError(t, err)

			if v.image.Frame != first {
				break
			}
		}

		require.NoError(t, v.Err())
		require.LessOrEqual(t, (v.Time() - 23*time.Second/12).Abs(), time.Microsecond)
		require.Equal(t, Paused, v.State())
		require.Zero(t, v.image.Deadline)
	})

	v := Open("../../internal/videoclip/sample.mp4")
	v.SetRate(2)
	v.Seek(3990 * time.Millisecond)
	finishSeek(t, v)
	require.NoError(t, v.Err())
	require.LessOrEqual(t, (v.Time() - 47*time.Second/12).Abs(), time.Microsecond)
	v.SetLoop(true)
	v.prepare()

	due := v.due
	v.advance(due.Add(-time.Millisecond))

	require.Greater(t, v.Time(), 3900*time.Millisecond)
	v.advance(due.Add(10 * time.Millisecond))
	require.Zero(t, v.Time())
	require.LessOrEqual(t, (v.due.Sub(due) - time.Second/24).Abs(), time.Microsecond)
	v.advance(due.Add(time.Second))
	require.Zero(t, v.Time(), "wait for the new frame to be drawn")
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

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

func advanceVideoTexture(v *Player, tex *gpu.Texture) {
	v.Texture(tex, 48, 48)

	v.image.Deadline = time.Now()
	v.Texture(tex, 48, 48)
}

func finishSeek(t *testing.T, v *Player) {
	t.Helper()

	for range 16 {
		if !v.seeking {
			return
		}

		v.prepare()
		require.NoError(t, v.Err())
	}

	t.Fatal("seek did not finish")
}

func checkErrorControls(t *testing.T, v *Player) {
	t.Helper()

	v.Pause()
	v.Play()
	require.Equal(t, Error, v.State())

	v.SetRate(1.0 / 1000.0)
	require.InDelta(t, 1.0/16.0, v.rate, 0)
	v.SetRate(99)
	require.InDelta(t, 16.0, v.rate, 0)
	v.SetRate(0)
	v.SetRate(math.NaN())
	require.InDelta(t, 16.0, v.rate, 0)

	v.SetLoop(true)
	require.True(t, v.loop)
	v.SetPoster("poster.png")

	// Seek clamps to [0, duration] with duration unknown; time shows the seek.
	v.Seek(2500 * time.Millisecond)
	require.Equal(t, 2500*time.Millisecond, v.Time())
	v.Seek(-3 * time.Second)
	require.Zero(t, v.Time())
	require.Zero(t, v.Duration())
}

func (r *slowReader) Read(p []byte) (int, error) {
	r.reads++
	time.Sleep(r.delay)

	return r.Reader.Read(p)
}
