// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"sync"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestPair(t *testing.T) {
	for _, scales := range [][2]float32{{1, 4}, {4, 1}, {0, 0}} {
		t.Run(fmt.Sprint(scales), func(t *testing.T) {
			rd := rasm.NewRenderer()

			rd.TextScale = 2
			rd.Shadow = 0

			name := rasm.Init(&Text{String: "Label"})
			value := rasm.Init(&Text{})

			name.FontScale, value.FontScale = scales[0], scales[1]

			var (
				sizes        []float32
				stringsDrawn []string
				positions    []float32
			)

			r := gpu.NewRaster(500, 100)
			r.AttachSink(&gpu.FuncSink{TextFunc: func(x, _ float32, s string, size float32, _ [4]float32) {
				stringsDrawn = append(stringsDrawn, s)
				sizes = append(sizes, size)
				positions = append(positions, x)
			}})
			rd.BeginFrame(r, 500, 100)
			Pair(rd, image.Rect(0, 0, 500, 100), name, value, "123456", color.NRGBA{A: 255})
			require.Equal(t, []string{"Label", "123456"}, stringsDrawn)

			nameWidth, _ := name.CaptionSize(rd)
			require.LessOrEqual(t, positions[0]+nameWidth, positions[1])

			for i, caption := range []*Text{name, value} {
				restore := caption.UseScale(rd)
				require.InDelta(t, rd.FontSize(), sizes[i], 0)
				restore()
			}

			require.InDelta(t, 2, rd.TextScale, 0)
		})
	}
}

func TestText_UseScale(t *testing.T) {
	rd := rasm.NewRenderer()

	rd.TextScale = 2

	w := &Text{}
	restore := w.UseScale(rd)
	require.InDelta(t, 2, rd.TextScale, 0)
	restore()
	require.InDelta(t, 2, rd.TextScale, 0)

	w.FontScale = 1
	restore = w.UseScale(rd)
	require.InDelta(t, 1, rd.TextScale, 0)
	restore()
	require.InDelta(t, 2, rd.TextScale, 0)
}

func TestText_CaptionSize(t *testing.T) {
	rd := rasm.NewRenderer()
	w := rasm.Init(&Text{})

	rd.TextScale = 2

	width, height := w.CaptionSize(rd)
	require.Zero(t, width)
	require.Zero(t, height)

	_, height = rasm.Natural(w, rd)
	require.InDelta(t, rd.LineHeight(), height, 0)

	w.String = "Label"
	w.FontScale = 1
	width, height = w.CaptionSize(rd)
	rd.TextScale = 1
	require.InDelta(t, rd.TextWidth("Label", false), width, 0)
	require.InDelta(t, rd.LineHeight(), height, 0)
	w.SetVisible(false)

	width, height = w.CaptionSize(rd)
	require.Zero(t, width)
	require.Zero(t, height)
}

func TestText_LineSize(t *testing.T) {
	rd := rasm.NewRenderer()
	w := rasm.Init(&Text{String: "unchanged"})

	w.FontScale = 3

	width, height := w.LineSize(rd, "value")
	require.Positive(t, width)
	require.Positive(t, height)

	require.Equal(t, "unchanged", w.String)

	width, height = w.LineSize(rd, "")
	require.Zero(t, width)
	require.Zero(t, height)

	w.SetVisible(false)

	width, height = w.LineSize(rd, "value")
	require.Zero(t, width)
	require.Zero(t, height)
}

func TestText_Init(t *testing.T) {
	ui := struct {
		Root  column.Column
		Title Text
	}{Title: Text{String: "Settings", Bold: true, Color: &color.NRGBA{}}}
	title := &ui.Title
	ui.Root.Init()
	title.Init()
	require.True(t, ui.Root.Add(title))
	require.Same(t, title, title.Widget())
	require.Equal(t, title.Metadata(), title.Meta)

	require.Equal(t, "Settings", title.String)
	require.True(t, title.Bold)
	require.Equal(t, &color.NRGBA{}, title.Color)

	title.SetEnabled(false)
	title.Init()
	require.False(t, title.Enabled())

	s := coretest.New(&ui.Root, 120, 40)
	defer s.Close()

	s.Frame()
	require.Same(t, &ui.Root, s.Ctx.Root().Widget())
	require.Same(t, &ui.Title, s.Ctx.Root().Child(0))
}

func TestText_SetText(t *testing.T) {
	w := rasm.Init(&Text{String: "hello"})
	ctx := rasm.NewContext(w)

	defer ctx.Free()

	ctx.LayoutDirty = false

	w.SetText("hello")
	require.Equal(t, "hello", w.TextValue())
	require.Empty(t, ctx.Dirty)
	require.True(t, ctx.LayoutDirty)
}

func TestText_Layout(t *testing.T) {
	rd := rasm.NewRenderer()

	t.Run("Unpadded", func(t *testing.T) {
		w := rasm.Init(&Text{String: "Save"})
		width, height := rasm.Natural(w, rd)
		require.InDelta(t, rd.TextWidth("Save", false), width, 0)
		require.InDelta(t, rd.LineHeight(), height, 0)

		w.SetText("Save the current document")
		require.Greater(t, rasm.NaturalW(w, rd), width)
	})

	t.Run("Font scale applies once", func(t *testing.T) {
		w := rasm.Init(&Text{String: "One\nTwo"})
		w.SetFontScale(2)

		_, height := rasm.Natural(w, rd)
		scaled := rasm.NewRenderer()

		scaled.TextScale = 2
		require.InDelta(t, 2*scaled.LineHeight(), height, 0)
	})

	t.Run("Explicit lines", func(t *testing.T) {
		w := rasm.Init(&Text{String: "i\nWidest\n", Bold: true})

		w.Inset = 3.5

		width, height := rasm.Natural(w, rd)
		require.InDelta(t, w.Inset+rd.TextWidth("Widest", true), width, 0)
		require.InDelta(t, 3*rd.LineHeight(), height, 0)
	})

	for _, bold := range []bool{false, true} {
		t.Run(fmt.Sprintf("Wrap/bold=%v", bold), func(t *testing.T) {
			w := rasm.Init(&Text{String: "Word wrap", Wrap: true, Bold: bold})

			w.Inset = 5

			full, height := rasm.Natural(w, rd)
			require.InDelta(t, rd.LineHeight(), height, 0)

			rasm.Arrange(w, 0, 0, rd.TextWidth("Word ", bold)+w.Inset, height, rd)

			width, wrapped := rasm.Natural(w, rd)
			require.InDelta(t, full, width, 0)
			require.InDelta(t, 2*height, wrapped, 0)

			rasm.Arrange(w, 0, 0, full, wrapped, rd)

			_, expanded := rasm.Natural(w, rd)
			require.InDelta(t, height, expanded, 0)
		})
	}

	t.Run("wrapping follows padding changes", func(t *testing.T) {
		title := rasm.Init(&Text{String: "Search results for the current project and its dependencies", Wrap: true})
		sidebar := rasm.Init(&column.Column{Content: []rasm.Widget{title}})
		s := coretest.New(sidebar, 200, 200)

		defer s.Close()

		s.Frame()

		height := title.H

		title.Wrap, sidebar.Padding = false, 50
		sidebar.Redraw()
		s.Frame()
		require.Equal(t, 100, title.W)
		require.Less(t, title.H, height)

		title.Wrap, sidebar.Padding = true, 0
		sidebar.Redraw()
		s.Frame()
		require.Equal(t, 200, title.W)
		require.Equal(t, height, title.H)
	})
}

func TestText_Draw(t *testing.T) {
	t.Run("a transparent control color stays transparent", func(t *testing.T) {
		w := rasm.Init(&Text{String: "Open"})
		rd := rasm.NewRenderer()
		frame := coretest.Frame(rd, 80, 24)
		rasm.Arrange(w, 0, 0, 80, 24, rd)

		rd.Foreground = color.NRGBA{}
		rasm.DrawTree(w, rd)
		require.Zero(t, painted(frame))
	})

	t.Run("discarded spaces do not consume continuation width", func(t *testing.T) {
		rd := rasm.NewRenderer()
		w := rasm.Init(&Text{String: "Delete the file", Wrap: true})
		rasm.Arrange(w, 0, 0, rd.TextWidth("the file", false)+1, 100, rd)

		_, h := rasm.Natural(w, rd)
		require.InDelta(t, 2*rd.LineHeight(), h, 0)
	})

	t.Run("wrapping follows the attached metric source after configure", func(t *testing.T) {
		w := rasm.Init(&Text{String: strings.Repeat("i", 30), Wrap: true, Bold: true})
		ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{w}}))

		defer ctx.Free()

		ctx.RD.Shadow = 0
		ctx.Configure(100, 240)

		initial := w.H
		r := gpu.NewRaster(100, 240)

		for _, advance := range []int{20, 10} {
			var drawn string

			r.AttachSink(&gpu.FuncSink{
				MeasureTextFunc: func(_ string, _ int, _ float32, s string) (float32, bool) {
					return float32(len(s) * advance), true
				},
				TextFunc: func(_, _ float32, s string, _ float32, _ [4]float32) { drawn += s },
			})

			_, err := ctx.Render(r, 100, 240, true)
			require.NoError(t, err)
			require.Equal(t, w.String, drawn)
			require.Equal(t, 30*advance/100*int(ctx.RD.LineHeight()), w.H)
		}

		r.AttachSink(nil)

		_, err := ctx.Render(r, 100, 240, true)
		require.NoError(t, err)
		require.Equal(t, initial, w.H)
	})

	t.Run("backend advances differ at equal paragraph width", func(t *testing.T) {
		rd := rasm.NewRenderer()

		rd.Shadow = 0

		w := rasm.Init(&Text{String: "iiiiWWWW", Wrap: true})
		width := rd.TextWidth(w.String, false)

		var lines []string

		r := gpu.NewRaster(200, 100)
		r.AttachSink(&gpu.FuncSink{
			MeasureTextFunc: func(_ string, _ int, _ float32, s string) (float32, bool) {
				return float32(len(s)) * width / 8, true
			},
			TextFunc: func(_, _ float32, s string, _ float32, _ [4]float32) {
				lines = append(lines, s)
			},
		})

		rd.BeginFrame(r, 200, 100)
		rasm.Arrange(w, 0, 0, width/2, 100, rd)
		w.Draw(rd)
		require.Equal(t, []string{"iiii", "WWWW"}, lines)

		rd.EndFrame()

		_, h := rasm.Natural(w, rd)
		require.InDelta(t, 2*rd.LineHeight(), h, 0)
	})

	t.Run("embedded lines use a filtered shadow", func(t *testing.T) {
		w := rasm.Init(&Text{
			String: "Before \u202eone two three four five six seven eight nine ten\u202c after",
			Wrap:   true,
		})
		ctx := rasm.NewContext(w)

		defer ctx.Free()

		ctx.SetTextShadow(true)
		ctx.SetTextShadowStyle(3)

		var images []*gpu.Pixmap

		r := gpu.NewRaster(90, 200)
		r.AttachSink(
			&gpu.FuncSink{ImageFunc: func(_, _, _, _ float32, img *gpu.Pixmap, _ *[4]float32, _ float32, _ int) {
				images = append(images, img)
			}},
		)

		_, err := ctx.Render(r, 90, 200, true)
		require.NoError(t, err)
		require.NotEmpty(t, images)
		require.Zero(t, len(images)%2)

		for i := 0; i < len(images); i += 2 {
			shadow, ink := images[i], images[i+1]
			require.Equal(t, ink.W+2, shadow.W)
			require.Equal(t, ink.H+2, shadow.H)
		}
	})

	t.Run("underline follows paragraph embedding across wraps", func(t *testing.T) {
		rd := rasm.NewRenderer()

		rd.Shadow = 0

		w := rasm.Init(&Text{
			String: "Before \u202eone two three four five six seven eight nine ten\u202c after",
			Wrap:   true,
		})

		w.Underline = strings.Index(w.String, "three")
		w.UnderlineEnd = w.Underline + 1

		var marks []float32

		const width = 130

		r := gpu.NewRaster(width, 200)
		r.AttachSink(&gpu.FuncSink{TextFunc: func(x, _ float32, s string, _ float32, _ [4]float32) {
			if s == "_" {
				marks = append(marks, x)
			}
		}})
		rd.BeginFrame(r, width, 200)
		rasm.Arrange(w, 0, 0, width, 200, rd)
		w.Draw(rd)

		line := rd.TextLayout(w.String, false).Line(w.Underline, strings.Index(w.String, "six"))
		require.True(t, line.Contextual())
		require.Len(t, marks, 1)

		selected := false
		for left, right := range line.Selection(0, 1) {
			selected = true

			require.InDelta(t, (left+right)/2, marks[0]+rd.TextWidth("_", false)/2, 0.5)
		}

		require.True(t, selected)
	})

	t.Run("Fractional inset fits at natural width", func(t *testing.T) {
		rd := rasm.NewRenderer()
		w := rasm.Init(&Text{String: "Save document"})

		w.Inset = 3.1

		width, height := rasm.Natural(w, rd)
		rasm.Arrange(w, 500, 0, width, height, rd)

		frame := coretest.Frame(rd, w.X+w.W, w.H)
		w.Draw(rd)

		want := coretest.Frame(rd, w.X+w.W, w.H)
		rasm.DrawTextAt(rd, 500+w.Inset, rd.TextBaseline(rasm.NodeRect(w)), w.String, rd.Theme.Text, false)
		require.Equal(t, want.Pixels(), frame.Pixels())
	})

	t.Run("Clipped", func(t *testing.T) {
		w := rasm.Init(&Text{String: "abcdefghijklmno"})
		s := coretest.New(w, 300, 100)

		defer s.Close()

		rasm.Arrange(w, 0, 0, 29, 100, s.Ctx.RD)

		frame := s.Frame()

		require.Equal(t, 29, w.W)

		for i, pixel := range frame.Pixels() {
			if pixel != frame.Pixels()[0] {
				require.Less(t, i%300, w.W)
			}
		}
	})

	t.Run("No implicit inset", func(t *testing.T) {
		rd := rasm.NewRenderer()
		w := rasm.Init(&Text{String: "Save"})
		rasm.Arrange(w, 0, 0, 80, 24, rd)

		frame := coretest.Frame(rd, 80, 24)
		w.Draw(rd)

		want := coretest.Frame(rd, 80, 24)
		rasm.DrawTextAt(rd, 0, rd.TextBaseline(rasm.NodeRect(w)), "Save", rd.Theme.Text, false)
		require.Equal(t, want.Pixels(), frame.Pixels())
	})

	t.Run("Styled paragraphs", func(t *testing.T) {
		rd := rasm.NewRenderer()

		rd.TextDirection = gpu.FontLTR

		w := rasm.Init(&Text{String: "First\nNext", Wrap: true, Align: rasm.AlignStart})

		w.Direction = gpu.FontRTL
		w.ParagraphStyle = func(rd *rasm.Renderer, index int) (color.NRGBA, float32) {
			if index == 0 {
				return color.NRGBA{255, 0, 0, 255}, 0
			}

			return color.NRGBA{0, 255, 0, 255}, rd.LineHeight()
		}

		_, height := w.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
		require.InDelta(t, 3*rd.LineHeight(), height, 0)
		require.Equal(t, gpu.FontLTR, rd.TextDirection)

		rasm.Arrange(w, 0, 0, 200, height, rd)

		frame := coretest.Frame(rd, 200, int(height))
		w.Draw(rd)
		require.Equal(t, gpu.FontLTR, rd.TextDirection)

		var ink [3]uint32

		for i, pixel := range frame.Pixels() {
			if pixel&0xffffff != 0 {
				require.Greater(t, i%200, 100)

				ink[i/200/int(rd.LineHeight())] |= pixel & 0xffffff
			}
		}

		require.Positive(t, ink[0]&0xff0000)
		require.Zero(t, ink[1])
		require.Positive(t, ink[2]&0xff00)
	})
}

func TestText_Paint(t *testing.T) {
	t.Run("offscreen fragment skips text preparation", func(t *testing.T) {
		rd := rasm.NewRenderer()
		coretest.Frame(rd, 120, 32)

		w := rasm.Init(&Text{})
		calls := 0

		w.ParagraphStyle = func(*rasm.Renderer, int) (color.NRGBA, float32) {
			calls++

			return rd.Theme.Text, 0
		}

		w.Paint(rd, image.Rect(120, 0, 240, 32), "Offscreen", rd.Theme.Text, rasm.AlignLeft, 0)
		require.Zero(t, calls)
		w.DrawIn(rd, image.Rect(0, 0, 120, 32), rd.Theme.Text, rasm.AlignLeft, 0)
		require.Equal(t, 1, calls)
	})

	t.Run("fragment uses the caller's scale and clip without placement", func(t *testing.T) {
		rd := rasm.NewRenderer()
		frame := coretest.Frame(rd, 220, 80)
		box := image.Rect(60, 20, 200, 60)

		rd.ClipPush(60, 20, 140, 40)

		defer rd.ClipPop()

		w := rasm.Init(&Text{String: "Label"})

		rd.TextScale = 1.5
		w.Paint(rd, box, w.String, rd.Theme.Text, rasm.AlignLeft, 0)
		require.Positive(t, painted(frame))

		got := append([]uint32(nil), frame.Pixels()...)
		clear(frame.Pixels())

		w.FontScale = 1.5
		rasm.Arrange(w, 60, 20, 140, 40, rd)
		rasm.DrawTree(w, rd)
		require.Equal(t, got, frame.Pixels())
	})

	w := rasm.Init(&Text{})
	ctx := coretest.Bind(w)

	defer ctx.Free()

	rd := ctx.RD
	frame := coretest.Frame(rd, 120, 32)
	clip := image.Rect(0, 0, 24, 32)
	w.SetGeometry(rasm.Geom{HasClip: true, Clip: clip})
	rasm.Arrange(w, 0, 0, 120, 32, rd)

	var traced *rasm.Base

	ctx.Trace = &rasm.Trace{Draw: func(n *rasm.Base, _ image.Rectangle) { traced = n }}

	w.Paint(rd, rasm.NodeRect(w), "Long label", rd.Theme.Text, rasm.AlignLeft, 0)
	require.Positive(t, painted(frame))
	require.Same(t, &w.Base, traced)

	for i, pixel := range frame.Pixels() {
		if pixel != 0 {
			require.Less(t, i%120, clip.Max.X)
		}
	}
}

func TestText_PaintRotated(t *testing.T) {
	t.Run("CrossWindow", func(t *testing.T) {
		var owner rasm.Caches

		defer owner.Close()

		var first *rotEntry

		for range 2 {
			n := rasm.Init(&Text{})
			ctx := rasm.NewContextWithResources(n, nil, &owner)
			coretest.Frame(ctx.RD, 120, 200)
			n.PaintRotated(ctx.RD, 20, 10, "Item", color.NRGBA{255, 255, 255, 255})

			entries := *rasm.Cache[rotationCache](ctx)
			require.Len(t, entries, 1)

			for _, entry := range entries {
				if first == nil {
					first = entry
				}

				require.Same(t, first, entry)
			}

			ctx.Free()
		}
	})

	rd := rasm.NewRenderer()
	r := coretest.Frame(rd, 120, 200)
	// a bare draw of the rotated text helper: some white ink lands
	rasm.Init(&Text{}).PaintRotated(rd, 20, 10, "Item", color.NRGBA{255, 255, 255, 255})

	var lit int

	for _, px := range r.Pixels() {
		if px != 0 {
			lit++
		}
	}

	require.Positive(t, lit)

	var (
		wg   sync.WaitGroup
		bars [8]*Text
	)

	for g := range bars {
		bars[g] = rasm.Init(&Text{})

		ctx := rasm.NewContext(bars[g])
		t.Cleanup(ctx.Free)

		wg.Go(func() {
			r := gpu.NewRaster(120, 200)
			rd := ctx.RD
			rd.BeginFrame(r, r.Width(), r.Height())
			rd.ClipReset(120, 200)

			for i := range 150 {
				bars[g].PaintRotated(rd, 20, 10, fmt.Sprintf("tab %d-%d", g, i%90), color.NRGBA{255, 255, 255, 255})
			}
		})
	}

	wg.Wait()

	for g, bar := range bars {
		cache := *rasm.Cache[rotationCache](bar.Ctx())
		require.NotEmpty(t, cache)
		require.LessOrEqual(t, len(cache), 64)

		for key := range cache {
			require.Contains(t, key.text, fmt.Sprintf("tab %d-", g))
		}
	}
}

func TestText_UnderlineText(t *testing.T) {
	col := color.NRGBA{255, 255, 255, 255}
	r := gpu.NewRaster(80, 24)
	rd := labelFrame(r)

	line := rasm.Init(&Text{String: "File"})
	line.drawPadded(rd, image.Rect(0, 0, 80, 24), col, line.Align, rd.Pad())

	plain := painted(r)

	line.UnderlineEnd = 1

	ru := gpu.NewRaster(80, 24)
	rd.BeginFrame(ru, ru.Width(), ru.Height())

	line.drawPadded(rd, image.Rect(0, 0, 80, 24), col, line.Align, rd.Pad())
	require.Greater(t, painted(ru), plain, "the menu key underline paints")
}

func TestText_DrawPadded(t *testing.T) {
	t.Run("Wrapped caption stays inside its assigned row", func(t *testing.T) {
		r := gpu.NewRaster(160, 100)
		rd := labelFrame(r)
		caption := rasm.Init(&Text{String: "First\nSecond\nThird", Wrap: true})
		rasm.Arrange(caption, 0, 0, 160, 100, rd)

		row := image.Rect(10, 40, 150, 60)
		caption.drawPadded(rd, row, rasm.DefaultTheme().Text, caption.Align, 0)

		count := 0

		for i, px := range r.Pixels() {
			if px != 0 {
				require.True(t, image.Pt(i%160, i/160).In(row))

				count++
			}
		}

		require.Positive(t, count)
	})

	t.Run("Logical alignment", func(t *testing.T) {
		r := gpu.NewRaster(200, 40)
		rd := labelFrame(r)

		for _, tc := range []struct {
			s     string
			align int
			right bool
		}{
			{"abc", rasm.AlignStart, false},
			{"abc", rasm.AlignEnd, true},
			{"سلام", rasm.AlignStart, true},
			{"سلام", rasm.AlignEnd, false},
		} {
			r.Clear(0, 0, 200, 40)

			caption := rasm.Init(&Text{String: tc.s, Align: tc.align})
			caption.drawPadded(rd, rasm.Pixels(0, 0, 200, 40), rasm.DefaultTheme().Text, caption.Align, rd.Pad())

			count := 0

			for i, p := range r.Pixels() {
				if p != 0 {
					require.Equal(t, tc.right, i%200 >= 100)

					count++
				}
			}

			require.Positive(t, count)
		}
	})

	t.Run("WideMultiline", func(t *testing.T) {
		rd := labelFrame(gpu.NewRaster(8192, 60))

		line := strings.Repeat("i", 510) + "éXYZ"
		caption := rasm.Init(&Text{String: line + "\ni"})
		got := caption.drawPadded(rd, rasm.Pixels(0, 0, 8192, 60), rasm.DefaultTheme().Text, caption.Align, rd.Pad())
		require.InDelta(t, rd.TextWidth(line, false), got, 0)
	})

	t.Run("TextInEllipsizes", func(t *testing.T) {
		r := gpu.NewRaster(200, 24)
		rd := labelFrame(r)

		// wide text in a narrow rect: drawn, and narrower than the full text
		full := "the quick brown fox jumps over the lazy dog"
		rect := rasm.Pixels(0, 0, 80, 24)
		caption := rasm.Init(&Text{String: full})
		drawn := caption.drawPadded(rd, rect, rasm.DefaultTheme().Text, caption.Align, rd.Pad())
		require.Less(t, drawn, rd.TextWidth(full, false))
		require.Greater(t, drawn, float32(10))
	})

	t.Run("EllipsisAlwaysDraws", func(t *testing.T) {
		r := gpu.NewRaster(40, 20)
		rd := labelFrame(r)

		caption := rasm.Init(&Text{String: "some long text"})
		w := caption.drawPadded(rd, rasm.Pixels(0, 0, 6, 20), rasm.DefaultTheme().Text, caption.Align, rd.Pad())
		require.Greater(t, w, float32(0)) // at least the ellipsis
	})
}

func labelFrame(r *gpu.Raster) *rasm.Renderer {
	rd := rasm.NewRenderer()
	rd.BeginFrame(r, r.Width(), r.Height())

	return rd
}

func painted(r *gpu.Raster) int {
	n := 0

	for _, p := range r.Pixels() {
		if p&0x00FFFFFF != 0 {
			n++
		}
	}

	return n
}
