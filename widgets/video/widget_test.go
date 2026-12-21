// SPDX-License-Identifier: GPL-3.0-or-later

package video

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/stretchr/testify/require"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/internal/videoclip"
)

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

// drawRig points the shared test renderer at a fresh raster.
func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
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
	require.NoError(t, os.WriteFile(path, buf.Bytes(), 0o644))

	return path
}

func TestVideo_Measure(t *testing.T) {
	widget := New(nil, Opt{})
	player := Open("movie.mp4")
	widget.SetVideo(player, rasm.FitContain)

	require.Equal(t, rasm.RoleVideo, widget.Meta.A11yRole)
	require.Same(t, player, widget.Video())
	require.Equal(t, rasm.FitContain, widget.ImageFit)

	width, height := widget.Measure(testRD)
	require.Equal(t, rasm.IRound(300*testRD.Px()), width)
	require.Equal(t, rasm.IRound(150*testRD.Px()), height)

	widget.SetVideo(nil, 0)
	require.Nil(t, widget.Video())
}

func TestVideo_Poster(t *testing.T) {
	player := Open("missing.mp4")
	player.SetPoster(writeCachePNG(t, 8, 6))

	widget := New(nil, Opt{})
	widget.SetVideo(player, rasm.FitFill)

	width, height := widget.Measure(testRD)
	require.Equal(t, 8, width)
	require.Equal(t, 6, height)

	raster := drawRig(20, 16)

	widget.W, widget.H = 20, 16
	widget.Draw(testRD)
	require.Equal(t, Error, player.State())
	require.NotZero(t, pixel(raster, 10, 8)&0xffffff)
}

func TestVideo_SetVideo(t *testing.T) {
	t.Run("replacing the image releases the player", func(t *testing.T) {
		view := New(nil, Opt{})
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

	player := OpenFS(videoclip.Files, "sample.mp4")
	mount := func() *rasm.Context {
		view := New(nil, Opt{})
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
	require.Positive(t, player.image.Deadline)

	defer rasm.SetAnimations(rasm.AnimationsEnabled())

	rasm.SetAnimations(false)

	player.image.Deadline = time.Second

	require.False(t, a.ImageCache().Tick())
	require.Zero(t, player.Time())

	rasm.SetAnimations(true)
	require.True(t, a.ImageCache().Tick())
	require.LessOrEqual(t, (player.Time() - time.Second/12).Abs(), time.Microsecond)
	require.False(t, b.ImageCache().Tick(), "wait for the frame to be drawn")
	require.True(t, a.NeedsRender())
	require.True(t, b.NeedsRender())
}

func TestNew(t *testing.T) {
	t.Run("seek in borrowed source without a control overlay", func(t *testing.T) {
		clip, err := videoclip.Files.ReadFile("sample.mp4")
		require.NoError(t, err)

		src := bytes.NewReader(clip)

		_, err = src.Seek(10, io.SeekStart)
		require.NoError(t, err)

		widget := New(src, Opt{Autoplay: new(false), Fit: "fill"})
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

		player.Seek(player.Duration() / 2)
		require.True(t, ctx.NeedsRender())

		_, drawErr = ctx.Render(r, 240, 120, false)
		require.NoError(t, drawErr)
		require.NotEqual(t, first, pixel(r, 100, 30))

		later, err := src.Seek(0, io.SeekCurrent)
		require.NoError(t, err)
		require.Greater(t, later, pos)

		player.Seek(0)

		_, drawErr = ctx.Render(r, 240, 120, false)
		require.NoError(t, drawErr)
		require.Equal(t, first, pixel(r, 100, 30))

		rewound, err := src.Seek(0, io.SeekCurrent)
		require.NoError(t, err)
		require.Less(t, rewound, later)
	})

	t.Run("file stays open for caller", func(t *testing.T) {
		file, err := os.Open("../../internal/videoclip/sample.mp4")
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, file.Close()) })

		player := New(file, Opt{}).Video()
		require.NoError(t, player.Err())
		require.Equal(t, Playing, player.State())
		require.Equal(t, 4*time.Second, player.Duration())
	})

	t.Run("seek failure reaches caller", func(t *testing.T) {
		file, err := os.Open("../../internal/videoclip/sample.mp4")
		require.NoError(t, err)
		require.NoError(t, file.Close())

		player := New(file, Opt{}).Video()
		require.Equal(t, Error, player.State())
		require.ErrorIs(t, player.Err(), os.ErrClosed)
	})

	t.Run("lost source during seek is not a normal ending", func(t *testing.T) {
		file, err := os.Open("../../internal/videoclip/sample.mp4")
		require.NoError(t, err)

		ended := false
		view := New(file, Opt{OnEnded: func() { ended = true }})
		player := view.Video()
		require.NoError(t, player.Err())
		require.NoError(t, file.Close())

		player.Seek(time.Second)
		require.False(t, ended)
		require.Equal(t, Error, player.State())
		require.ErrorIs(t, player.Err(), os.ErrClosed)
	})

	t.Run("reject oversized source before decoding", func(t *testing.T) {
		src := io.NewSectionReader(bytes.NewReader(nil), 0, imbuf.ImBufMaxFileBytes+1)
		player := New(src, Opt{}).Video()
		require.ErrorIs(t, player.Err(), ErrUnsupported)
		require.ErrorContains(t, player.Err(), "exceeds")
	})

	t.Run("InvalidSource", func(t *testing.T) {
		states := make([]int, 0, 2)
		ended := 0
		n := New(bytes.NewReader([]byte("invalid")), Opt{
			Loop:         true,
			Muted:        true,
			Volume:       new(0.5),
			AudioEffects: true,
			Poster:       "poster.png",
			Fit:          "cover",
			Autoplay:     new(false),
			OnState:      func(s int) { states = append(states, s) },
			OnEnded:      func() { ended++ },
		})
		require.Equal(t, "video", n.Type())
		require.Equal(t, rasm.FitCover, n.ImageFit)
		require.True(t, n.Loop())

		require.True(t, n.AudioEffects())
		require.Equal(t, "poster.png", n.Poster())
		require.Equal(t, "cover", n.Fit())
		require.False(t, n.Autoplay())

		player := n.Video()
		require.NotNil(t, player)
		require.Equal(t, Error, player.State())
		require.True(t, player.Muted())
		require.InDelta(t, 0.5, player.Volume(), 1e-9)
		require.True(t, player.AudioEffects())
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
		empty := New(nil, Opt{})
		require.Equal(t, "video", empty.Type())
		require.Nil(t, empty.Video())
		require.Equal(t, Error, empty.Video().State())
		require.Equal(t, "contain", empty.Fit())
		empty.Video().Play()
		empty.Video().Pause()
		empty.Video().Seek(time.Second)

		require.Equal(t, "fill", New(bytes.NewReader(nil), Opt{Fit: "fill"}).Fit())
		require.True(t, New(bytes.NewReader(nil), Opt{}).Autoplay())
		require.InDelta(t, 1, New(bytes.NewReader(nil), Opt{}).Video().Volume(), 1e-9)
	})
}
