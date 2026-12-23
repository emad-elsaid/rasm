// SPDX-License-Identifier: GPL-3.0-or-later

package richtext

import (
	"slices"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func render(t *testing.T, w *Richtext, width int) (*rasm.Context, *gpu.Raster) {
	t.Helper()

	ctx := rasm.NewContext(w)
	t.Cleanup(ctx.Free)

	r := gpu.NewRaster(width, 160)
	_, drawErr := ctx.Render(r, width, 160, true)
	require.NoError(t, drawErr)

	return ctx, r
}

func TestRichtext_HeightForWidth(t *testing.T) {
	for _, tc := range []struct {
		name         string
		runs         []Run
		width, lines int
	}{
		{"Empty", nil, 40, 1},
		{"BlankAndTrailing", []Run{{Text: "a\n"}, {}, {Text: "\nb\n"}}, 40, 4},
		{"StyledWord", []Run{{Text: "red bl"}, {Text: "ue", Italic: true}}, 35, 2},
		{"Combining", []Run{{Text: "e\u0301é"}}, 1, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := New(tc.runs, Opt{})
			ctx, _ := render(t, w, tc.width)
			require.InDelta(
				t,
				float32(tc.lines)*ctx.RD.FontSize()*1.45,
				w.HeightForWidth(ctx.RD, float32(tc.width)),
				0.001,
			)
		})
	}
}

func TestRichtext_Drag(t *testing.T) {
	for name, space := range map[string]string{"OverflowSpace": " ", "OverflowTab": "\t"} {
		t.Run(name, func(t *testing.T) {
			w := New([]Run{{Text: "WW" + space}}, Opt{})
			width := int(rasm.NewRenderer().TextWidth("WW", false) + .99)
			ctx, r := render(t, w, width)
			before := slices.Clone(r.Pixels())
			y := int(ctx.RD.LineHeight()) + 3
			ctx.Press(0, y, 0)
			ctx.Motion(width-1, y, 0)
			ctx.Release(width-1, y, 0)
			require.Equal(t, space, w.SelectedText())

			_, drawErr := ctx.Render(r, width, 160, false)
			require.NoError(t, drawErr)
			require.NotEqual(t, before[y*width], r.Pixels()[y*width])
		})
	}

	t.Run("SiblingBlocks", func(t *testing.T) {
		a := New([]Run{{Text: "Title", Bold: true}}, Opt{})
		b := New([]Run{{Text: "Body"}}, Opt{})
		c := New([]Run{{Text: "End"}}, Opt{})
		ctx := rasm.NewContext(column.New(column.Opt{}, a, b, c))
		t.Cleanup(ctx.Free)

		r := gpu.NewRaster(100, 120)
		_, drawErr := ctx.Render(r, 100, 120, true)
		require.NoError(t, drawErr)

		ctx.Press(c.X+60, c.Y+3, 0)
		ctx.Motion(a.X, a.Y+3, 0)
		ctx.Release(a.X, a.Y+3, 0)
		ctx.Key("", "c", input.Ctrl)
		require.Equal(t, "Title\nBody\nEnd", ctx.Clipboard.Get())
		ctx.Press(b.X, b.Y+2, 0)
		ctx.Release(b.X, b.Y+2, 0)
		require.Empty(t, c.SelectedText())
	})

	for _, reverse := range []bool{false, true} {
		name := "Forward"
		if reverse {
			name = "Reverse"
		}

		t.Run(name, func(t *testing.T) {
			w := New(
				[]Run{
					{Text: "Title", Bold: true, Scale: 1.5},
					{Text: "\n\none two three "},
					{Text: "café", Code: true},
				},
				Opt{},
			)
			ctx, r := render(t, w, 48)
			require.Greater(t, w.HeightForWidth(ctx.RD, 48), w.HeightForWidth(ctx.RD, 240))

			before := slices.Clone(r.Pixels())
			a, b := 0, 150

			if reverse {
				a, b = b, a
			}

			ctx.Press(0, a, 0)
			ctx.Motion(0, b, 0)
			ctx.Release(0, b, 0)
			ctx.Key("", "c", input.Ctrl)
			require.Equal(t, "Title\n\none two three café", ctx.Clipboard.Get())

			_, drawErr := ctx.Render(r, 48, 160, false)
			require.NoError(t, drawErr)
			require.False(t, slices.Equal(before, r.Pixels()))
		})
	}
}

func TestRichtext_Press(t *testing.T) {
	a := New([]Run{{Text: "first"}}, Opt{})
	b := New([]Run{{Text: "second"}}, Opt{})
	c := New([]Run{{Text: "third"}}, Opt{})
	ctx := rasm.NewContext(column.New(column.Opt{}, a, b, c))
	t.Cleanup(ctx.Free)

	_, drawErr := ctx.Render(gpu.NewRaster(100, 120), 100, 120, true)
	require.NoError(t, drawErr)

	ctx.Press(b.X, b.Y+3, 0)
	ctx.Release(b.X, b.Y+3, 0)
	ctx.Press(c.X+60, c.Y+3, input.Shift)
	ctx.Release(c.X+60, c.Y+3, input.Shift)
	require.Equal(t, "second\nthird", c.SelectedText())
	ctx.Press(a.X, a.Y+3, input.Shift)
	ctx.Release(a.X, a.Y+3, input.Shift)
	require.Equal(t, "first\n", a.SelectedText())
}

func TestRichtext_SelectedText(t *testing.T) {
	for _, tc := range []struct {
		name   string
		index  int
		toggle func(*rasm.Base, bool)
	}{
		{"HideFocused", 0, (*rasm.Base).SetVisible},
		{"DisableFocused", 0, (*rasm.Base).SetEnabled},
		{"HideMiddle", 1, (*rasm.Base).SetVisible},
		{"DisableMiddle", 1, (*rasm.Base).SetEnabled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := New([]Run{{Text: "first"}}, Opt{})
			b := New([]Run{{Text: "second"}}, Opt{})
			c := New([]Run{{Text: "third"}}, Opt{})
			ctx := rasm.NewContext(column.New(column.Opt{}, a, b, c))
			t.Cleanup(ctx.Free)

			r := gpu.NewRaster(100, 120)
			_, drawErr := ctx.Render(r, 100, 120, true)
			require.NoError(t, drawErr)

			before := slices.Clone(r.Pixels())

			ctx.Press(a.X, a.Y+3, 0)
			ctx.Motion(c.X+60, c.Y+3, 0)
			ctx.Release(c.X+60, c.Y+3, 0)
			require.Equal(t, "first\nsecond\nthird", a.SelectedText())

			_, drawErr = ctx.Render(r, 100, 120, false)
			require.NoError(t, drawErr)

			block := []*Richtext{a, b, c}[tc.index]
			tc.toggle(&block.Base, false)
			tc.toggle(&block.Base, true)

			_, drawErr = ctx.Render(r, 100, 120, false)
			require.NoError(t, drawErr)
			require.Empty(t, c.SelectedText())
			require.True(t, slices.Equal(before, r.Pixels()))

			ctx.Press(c.X+60, c.Y+3, input.Shift)
			ctx.Release(c.X+60, c.Y+3, input.Shift)
			require.Equal(t, "third", c.SelectedText())
		})
	}

	a := New([]Run{{Text: "first"}}, Opt{})
	b := New([]Run{{Text: "second"}}, Opt{})
	ctx := rasm.NewContext(column.New(column.Opt{}, a, b))
	t.Cleanup(ctx.Free)

	r := gpu.NewRaster(100, 120)
	_, drawErr := ctx.Render(r, 100, 120, true)
	require.NoError(t, drawErr)

	before := slices.Clone(r.Pixels())

	ctx.Press(a.X, a.Y+3, 0)
	ctx.Release(a.X, a.Y+3, 0)
	ctx.Key("", "a", input.Ctrl)

	_, drawErr = ctx.Render(r, 100, 120, false)
	require.NoError(t, drawErr)
	require.NotEmpty(t, b.SelectedText())

	ctx.Press(90, 110, 0)
	ctx.Release(90, 110, 0)

	_, drawErr = ctx.Render(r, 100, 120, false)
	require.NoError(t, drawErr)
	require.Empty(t, b.SelectedText())
	require.True(t, slices.Equal(before, r.Pixels()))
}

func TestRichtext_Release(t *testing.T) {
	t.Run("FinalPosition", func(t *testing.T) {
		w := New([]Run{{Text: "hello world"}}, Opt{})
		ctx, _ := render(t, w, 100)
		ctx.Press(0, 5, 0)
		ctx.Motion(10, 5, 0)
		ctx.Release(90, 5, 0)
		require.Equal(t, "hello world", w.SelectedText())
	})
	t.Run("Escape", func(t *testing.T) {
		var opened bool

		w := New([]Run{{Text: "link", Link: "/go"}}, Opt{OnLink: func(string) { opened = true }})
		ctx, _ := render(t, w, 100)
		ctx.Press(2, 5, 0)
		ctx.Key("", "Escape", 0)
		ctx.Release(2, 5, 0)
		require.False(t, opened)
	})
	t.Run("RepeatedTarget", func(t *testing.T) {
		var opened bool

		w := New(
			[]Run{{Text: "one", Link: "/go"}, {Text: " "}, {Text: "two", Link: "/go"}},
			Opt{OnLink: func(string) { opened = true }},
		)
		ctx, _ := render(t, w, 100)
		x := int(ctx.RD.TextWidth("one ", false)) + 3
		ctx.Press(x, 5, 0)
		ctx.Release(x, 5, 0)
		require.True(t, opened)

		opened = false

		ctx.Press(2, 5, 0)
		ctx.Release(x, 5, 0)
		require.False(t, opened)
	})

	var targets []string

	w := New(
		[]Run{{Text: "link", Link: "/go"}, {Text: " end"}},
		Opt{OnLink: func(s string) { targets = append(targets, s) }},
	)
	ctx, _ := render(t, w, 100)
	ctx.Press(2, 5, 0)
	ctx.Release(2, 5, 0)
	require.Equal(t, []string{"/go"}, targets)

	ctx.Press(0, 5, 0)
	ctx.Motion(12, 5, 0)
	ctx.Release(12, 5, 0)
	require.NotEmpty(t, w.SelectedText())
	require.NotEqual(t, w.DisplayText(), w.SelectedText())
	ctx.Press(2, 80, 0)
	ctx.Release(2, 80, 0)
	require.Equal(t, []string{"/go"}, targets)
}

func TestRichtext_SetRuns(t *testing.T) {
	w := New([]Run{{Text: "one two three four"}}, Opt{})
	ctx, r := render(t, w, 40)
	ctx.Press(2, 5, 0)
	ctx.Release(2, 5, 0)
	ctx.Key("", "a", input.Ctrl)
	require.Equal(t, "one two three four", w.SelectedText())

	runs := []Run{{Text: "New", Scale: 2, Bold: true}}
	w.SetRuns(runs)

	runs[0].Text = "changed"

	_, drawErr := ctx.Render(r, 100, 160, true)
	require.NoError(t, drawErr)
	require.Empty(t, w.SelectedText())
	require.Equal(t, "New", w.DisplayText())
	require.Greater(t, w.HeightForWidth(ctx.RD, 100), ctx.RD.LineHeight())
}

func TestRichtext_Draw(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style Run
	}{
		{"Bold", Run{Bold: true}},
		{"Italic", Run{Italic: true}},
		{"Link", Run{Link: "/docs"}},
		{"Code", Run{Code: true}},
		{"Heading", Run{Scale: 1.5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := New([]Run{{Text: "Plain "}, {Text: "sample"}}, Opt{})
			ctx, r := render(t, w, 120)
			before := slices.Clone(r.Pixels())

			tc.style.Text = "sample"
			w.SetRuns([]Run{{Text: "Plain "}, tc.style})

			_, drawErr := ctx.Render(r, 120, 160, false)
			require.NoError(t, drawErr)
			require.False(t, slices.Equal(before, r.Pixels()))
		})
	}
}
