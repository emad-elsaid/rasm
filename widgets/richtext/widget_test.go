// SPDX-License-Identifier: GPL-3.0-or-later

package richtext

import (
	"slices"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestRichtext_HeightForWidth(t *testing.T) {
	t.Run("RTL tab", func(t *testing.T) {
		w := rasm.Init(&Richtext{Runs: []Run{{Text: "اب\tجد"}}})
		ctx, _ := render(t, w, 300)

		for _, f := range w.page.lines[0].parts {
			if w.text[f.start:f.end] == "\t" {
				want, _ := ctx.RD.MeasureText(f.family, f.flags, f.size, "    ")
				require.InDelta(t, want, f.width, 0)

				return
			}
		}

		t.Fatal("missing tab")
	})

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
			w := rasm.Init(&Richtext{Runs: tc.runs})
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
	t.Run("Directional split inside style", func(t *testing.T) {
		w := rasm.Init(&Richtext{Runs: []Run{{Text: "aبب"}, {Text: "ت", Bold: true, Link: "bold"}}})
		ctx, _ := render(t, w, 240)
		x := int(ctx.RD.TextWidth("a", false) + ctx.RD.TextWidth("ت", true)/2)
		ctx.Press(x, 3, 0)
		require.Equal(t, 1, w.pressed)
	})

	t.Run("Styled RTL words", func(t *testing.T) {
		w := rasm.Init(&Richtext{Runs: []Run{{Text: "سلام "}, {Text: "عليكم", Bold: true}}})
		ctx, _ := render(t, w, 240)
		ctx.Press(0, 3, 0)
		ctx.Motion(239, 3, 0)
		ctx.Release(239, 3, 0)
		require.Equal(t, "سلام عليكم", w.SelectedText())
		require.Equal(t, len("سلام عليكم"), w.anchor)
	})

	t.Run("Wrapped paragraph direction", func(t *testing.T) {
		const (
			prefix = "سلامسلام "
			tail   = "abc ب"
		)

		w := rasm.Init(&Richtext{Runs: []Run{{Text: prefix + tail + "\n" + tail}}})
		ctx, _ := render(t, w, 56)
		require.Len(t, w.page.lines, 3)

		y := int(w.page.lines[1].top) + 2
		ctx.Press(0, y, 0)
		ctx.Motion(54, y, 0)
		ctx.Release(54, y, 0)
		require.Equal(t, tail, w.SelectedText())
		require.Equal(t, len(prefix+tail), w.anchor)
	})

	t.Run("Arabic across links", func(t *testing.T) {
		w := rasm.Init(&Richtext{Runs: []Run{{Text: "سلام "}, {Text: "عليكم", Link: "example"}}})
		ctx, _ := render(t, w, 240)
		x := int(ctx.RD.TextLayout("سلام عليكم", false).Caret(len("سلام ")) + 0.5)
		ctx.Press(0, 3, 0)
		ctx.Motion(x, 3, 0)
		ctx.Release(x, 3, 0)
		require.Equal(t, "عليكم", w.SelectedText())

		ctx.Press(x, 3, 0)
		ctx.Motion(-8, 3, 0)
		ctx.Release(-8, 3, 0)
		require.Equal(t, "عليكم", w.SelectedText())
	})

	t.Run("Arabic", func(t *testing.T) {
		const text = "سلام عليكم"

		w := rasm.Init(&Richtext{Runs: []Run{{Text: text}}})
		ctx, _ := render(t, w, 240)
		x := int(ctx.RD.TextLayout(text, false).Caret(len("سلام ")) + 0.5)
		ctx.Press(0, 3, 0)
		ctx.Motion(x, 3, 0)
		ctx.Release(x, 3, 0)
		require.Equal(t, "عليكم", w.SelectedText())
	})

	for name, space := range map[string]string{"OverflowSpace": " ", "OverflowTab": "\t"} {
		t.Run(name, func(t *testing.T) {
			w := rasm.Init(&Richtext{Runs: []Run{{Text: "WW" + space}}})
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
		a := rasm.Init(&Richtext{Runs: []Run{{Text: "Title", Bold: true}}})
		b := rasm.Init(&Richtext{Runs: []Run{{Text: "Body"}}})
		c := rasm.Init(&Richtext{Runs: []Run{{Text: "End"}}})
		ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{a, b, c}}))
		t.Cleanup(ctx.Free)

		r := gpu.NewRaster(100, 120)
		_, drawErr := ctx.Render(r, 100, 120, true)
		require.NoError(t, drawErr)

		ctx.Press(c.Box().X+60, c.Box().Y+3, 0)
		ctx.Motion(a.Box().X, a.Box().Y+3, 0)
		ctx.Release(a.Box().X, a.Box().Y+3, 0)
		ctx.Key("", "c", input.Ctrl)
		require.Equal(t, "Title\nBody\nEnd", ctx.Clipboard.Get())
		ctx.Press(b.Box().X, b.Box().Y+2, 0)
		ctx.Release(b.Box().X, b.Box().Y+2, 0)
		require.Empty(t, c.SelectedText())
	})

	for _, reverse := range []bool{false, true} {
		name := "Forward"
		if reverse {
			name = "Reverse"
		}

		t.Run(name, func(t *testing.T) {
			w := rasm.Init(&Richtext{
				Runs: []Run{
					{Text: "Title", Bold: true, Scale: 1.5},
					{Text: "\n\none two three "},
					{Text: "café", Code: true},
				},
			})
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
	a := rasm.Init(&Richtext{Runs: []Run{{Text: "first"}}})
	b := rasm.Init(&Richtext{Runs: []Run{{Text: "second"}}})
	c := rasm.Init(&Richtext{Runs: []Run{{Text: "third"}}})
	ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{a, b, c}}))
	t.Cleanup(ctx.Free)

	_, drawErr := ctx.Render(gpu.NewRaster(100, 120), 100, 120, true)
	require.NoError(t, drawErr)

	ctx.Press(b.Box().X, b.Box().Y+3, 0)
	ctx.Release(b.Box().X, b.Box().Y+3, 0)
	ctx.Press(c.Box().X+60, c.Box().Y+3, input.Shift)
	ctx.Release(c.Box().X+60, c.Box().Y+3, input.Shift)
	require.Equal(t, "second\nthird", c.SelectedText())
	ctx.Press(a.Box().X, a.Box().Y+3, input.Shift)
	ctx.Release(a.Box().X, a.Box().Y+3, input.Shift)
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
			a := rasm.Init(&Richtext{Runs: []Run{{Text: "first"}}})
			b := rasm.Init(&Richtext{Runs: []Run{{Text: "second"}}})
			c := rasm.Init(&Richtext{Runs: []Run{{Text: "third"}}})
			ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{a, b, c}}))
			t.Cleanup(ctx.Free)

			r := gpu.NewRaster(100, 120)
			_, drawErr := ctx.Render(r, 100, 120, true)
			require.NoError(t, drawErr)

			before := slices.Clone(r.Pixels())

			ctx.Press(a.Box().X, a.Box().Y+3, 0)
			ctx.Motion(c.Box().X+60, c.Box().Y+3, 0)
			ctx.Release(c.Box().X+60, c.Box().Y+3, 0)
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

			ctx.Press(c.Box().X+60, c.Box().Y+3, input.Shift)
			ctx.Release(c.Box().X+60, c.Box().Y+3, input.Shift)
			require.Equal(t, "third", c.SelectedText())
		})
	}

	a := rasm.Init(&Richtext{Runs: []Run{{Text: "first"}}})
	b := rasm.Init(&Richtext{Runs: []Run{{Text: "second"}}})
	ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{a, b}}))
	t.Cleanup(ctx.Free)

	r := gpu.NewRaster(100, 120)
	_, drawErr := ctx.Render(r, 100, 120, true)
	require.NoError(t, drawErr)

	before := slices.Clone(r.Pixels())

	ctx.Press(a.Box().X, a.Box().Y+3, 0)
	ctx.Release(a.Box().X, a.Box().Y+3, 0)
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
	t.Run("link inside a capturing popup", func(t *testing.T) {
		var opened string

		link := rasm.Init(
			&Richtext{Runs: []Run{{Text: "link", Link: "/go"}}, OnLink: func(target string) { opened = target }},
		)
		field := rasm.Init(&textfield.TextField{Text: "draft"})
		panel := rasm.Init(&popover.Popover{String: "Panel", Content: []rasm.Widget{link}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{field, panel}}), 480, 320)

		defer s.Close()

		s.Ctx.FocusNode(field)
		panel.Press(&input.Event{})

		rasm.PopupPlaceOf(s.Ctx.Popups.At(0)).CaptureKeys = true
		s.Frame()
		s.Click(link.Box().X+2, link.Box().Y+5, 0)
		require.Equal(t, "/go", opened)
		require.Same(t, &field.Base, s.Focus())
	})

	t.Run("FinalPosition", func(t *testing.T) {
		w := rasm.Init(&Richtext{Runs: []Run{{Text: "hello world"}}})
		ctx, _ := render(t, w, 100)
		ctx.Press(0, 5, 0)
		ctx.Motion(10, 5, 0)
		ctx.Release(90, 5, 0)
		require.Equal(t, "hello world", w.SelectedText())
	})
	t.Run("Escape", func(t *testing.T) {
		var opened bool

		w := rasm.Init(&Richtext{Runs: []Run{{Text: "link", Link: "/go"}}, OnLink: func(string) { opened = true }})
		ctx, _ := render(t, w, 100)
		ctx.Press(2, 5, 0)
		ctx.Key("", "Escape", 0)
		ctx.Release(2, 5, 0)
		require.False(t, opened)
	})
	t.Run("RepeatedTarget", func(t *testing.T) {
		var opened bool

		w := rasm.Init(&Richtext{
			Runs:   []Run{{Text: "one", Link: "/go"}, {Text: " "}, {Text: "two", Link: "/go"}},
			OnLink: func(string) { opened = true },
		})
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

	w := rasm.Init(&Richtext{
		Runs:   []Run{{Text: "link", Link: "/go"}, {Text: " end"}},
		OnLink: func(s string) { targets = append(targets, s) },
	})
	ctx, _ := render(t, w, 100)
	ctx.Press(2, 5, 0)
	ctx.Release(2, 5, 0)
	require.Equal(t, []string{"/go"}, targets)

	ctx.Press(0, 5, 0)
	ctx.Motion(12, 5, 0)
	ctx.Release(12, 5, 0)
	require.NotEmpty(t, w.SelectedText())
	require.NotEqual(t, w.TextValue(), w.SelectedText())
	ctx.Press(2, 80, 0)
	ctx.Release(2, 80, 0)
	require.Equal(t, []string{"/go"}, targets)
}

func TestRichtext_SetRuns(t *testing.T) {
	t.Run("Style follows whole grapheme", func(t *testing.T) {
		for _, cluster := range []string{"a\u0301", "👨‍👩‍👧‍👦", "🇯🇵"} {
			w := rasm.Init(&Richtext{Runs: []Run{{Text: cluster[:1]}, {Text: cluster[1:] + "b", Bold: true}}})
			require.Equal(t, cluster, w.Runs[0].Text)
			require.Equal(t, "b", w.Runs[1].Text)
			require.Equal(t, cluster+"b", w.TextValue())
		}
	})

	w := rasm.Init(&Richtext{Runs: []Run{{Text: "one two three four"}}})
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
	require.Equal(t, "New", w.TextValue())
	require.Greater(t, w.HeightForWidth(ctx.RD, 100), ctx.RD.LineHeight())
}

func TestRichtext_Draw(t *testing.T) {
	t.Run("inline code in monospace", func(t *testing.T) {
		w := rasm.Init(&Richtext{Runs: []Run{{Text: "plain "}, {Text: "é"}}})
		ctx, r := render(t, w, 120)
		ctx.SetFont("monospace")

		_, err := ctx.Render(r, 120, 160, true)
		require.NoError(t, err)

		before := slices.Clone(r.Pixels())

		w.SetRuns([]Run{{Text: "plain "}, {Text: "é", Code: true}})

		_, err = ctx.Render(r, 120, 160, true)
		require.NoError(t, err)
		require.False(t, slices.Equal(before, r.Pixels()))
	})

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
			w := rasm.Init(&Richtext{Runs: []Run{{Text: "Plain "}, {Text: "sample"}}})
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

func render(t *testing.T, w *Richtext, width int) (*rasm.Context, *gpu.Raster) {
	t.Helper()

	ctx := rasm.NewContext(w)
	t.Cleanup(ctx.Free)

	r := gpu.NewRaster(width, 160)
	_, drawErr := ctx.Render(r, width, 160, true)
	require.NoError(t, drawErr)

	return ctx, r
}
