// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"strings"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/fieldtest"
	"github.com/stretchr/testify/require"
)

func TestText_WidgetInfo(t *testing.T) {
	text := New("", "", Opt{})
	require.Equal(t, kit.ClsInteractive|kit.ClsValue|kit.ClsDrags, text.Meta.Flags)
	require.Equal(t, kit.CursorText, text.Meta.Cursor)
	require.True(t, func() bool {
		_, ok := text.Widget.(kit.Editor)

		return ok
	}())
	require.True(t, func() bool {
		_, ok := text.Widget.(kit.TextParser)

		return ok
	}())
}

func TestText_Measure(t *testing.T) {
	n := New("", "", Opt{})
	w, h := n.Measure(fieldtest.Renderer)
	require.Equal(t, 7*fieldtest.Renderer.Unit(), w)
	require.Equal(t, fieldtest.Renderer.Unit(), h)
}

func TestNew(t *testing.T) {
	n := New("", "", Opt{})
	n.Text = "old"
	s, ok := n.ToText()
	require.True(t, ok)
	require.Equal(t, "old", s)
	require.True(t, n.FromText("new"))
	require.Equal(t, "new", n.Text)
	n.Reset()
	require.Empty(t, n.Text)
}

func TestText_Key(t *testing.T) {
	t.Run("TextClickFocusTypeConfirm", func(t *testing.T) {
		ctx, _, n := fieldtest.Layout(t, New("", "", Opt{}))
		n.Text = "abc"
		ctx.LayoutDirty = true
		ctx.Layout()

		submits := 0
		n.SetEvents(true)
		ctx.Tap = func(e kit.Event) {
			if e.EventKind() == kit.EventKind(kit.EvSubmit) {
				submits++
			}
		}

		require.Equal(t, 1, ctx.Press(n.X+n.W/2, n.Y+n.H/2, 0))
		require.Same(t, n.BaseWidget(), ctx.Focus)
		require.NotNil(t, n.Edit)
		require.Equal(t, "abc", n.Edit.Text)

		require.Equal(t, 1, ctx.Key("d", "d", 0))
		require.Equal(t, "abcd", n.Edit.Text)
		require.Equal(t, "abc", n.Text, "a plain field applies text on confirm")

		require.Equal(t, 1, ctx.Key("", "Return", 0))
		require.Nil(t, ctx.Focus)
		require.Nil(t, n.Edit)
		require.Equal(t, "abcd", n.Text)
		require.Equal(t, 1, submits)

		// activate selects the whole value
		n.Activate()
		require.Same(t, n.BaseWidget(), ctx.Focus)
		require.Equal(t, 0, n.Edit.Anchor)
		require.Equal(t, 4, n.Edit.Caret)
	})

	t.Run("TextEscapeCancels", func(t *testing.T) {
		ctx, _, n := fieldtest.Layout(t, New("", "", Opt{}))
		n.Text = "keep"
		ctx.LayoutDirty = true
		ctx.Layout()

		ctx.Press(n.X+n.W/2, n.Y+n.H/2, 0)
		ctx.Key("x", "x", 0)
		require.Equal(t, "keepx", n.Edit.Text)
		require.Equal(t, 1, ctx.Key("", "Escape", 0))
		require.Nil(t, ctx.Focus)
		require.Nil(t, n.Edit)
		require.Equal(t, "keep", n.Text, "cancel discards the edit")
	})

	t.Run("TextCtrlACV", func(t *testing.T) {
		ctx, _, n := fieldtest.Layout(t, New("", "", Opt{}))
		n.Text = "abc"
		ctx.LayoutDirty = true
		ctx.Layout()

		ctx.Press(n.X+n.W/2, n.Y+n.H/2, 0)
		ctx.Key("", "a", kit.Ctrl)
		require.Equal(t, 0, n.Edit.Anchor)
		require.Equal(t, 3, n.Edit.Caret)
		ctx.Key("", "c", kit.Ctrl)
		require.Equal(t, "abc", ctx.ClipboardGet())

		ctx.Key("", "End", 0)
		ctx.Key("", "v", kit.Ctrl)
		require.Equal(t, "abcabc", n.Edit.Text)
		ctx.Key("", "Return", 0)
		require.Equal(t, "abcabc", n.Text)
	})

	t.Run("TextTabWalksFields", func(t *testing.T) {
		ctx, root, a := fieldtest.Layout(t, New("", "", Opt{}))
		a.Text = "one"
		b := New("", "", Opt{})
		b.Text = "two"
		root.Add(b)
		ctx.LayoutDirty = true
		ctx.Layout()

		ctx.Press(a.X+a.W/2, a.Y+a.H/2, 0)
		require.Same(t, a.BaseWidget(), ctx.Focus)
		ctx.Key("", "Tab", 0)
		require.Nil(t, a.Edit)
		require.Equal(t, "one", a.Text)
		require.Same(t, b.BaseWidget(), ctx.Focus)
		require.NotNil(t, b.Edit)
		require.Equal(t, "two", b.Edit.Text)
	})

	t.Run("TextFieldWalkWraps", func(t *testing.T) {
		a := New("", "", Opt{})
		b := New("", "", Opt{})
		root := column.New(column.Opt{}).BaseWidget()
		root.Add(a)
		root.Add(b)
		ctx := kit.NewContext(root)
		ctx.WinW, ctx.WinH = 200, 100
		root.X, root.Y, root.W, root.H = 0, 0, 200, 100
		ctx.Layout()
		kit.BeginEdit(a, "a", false)
		kit.EditNext(a, 1)
		require.Same(t, b.BaseWidget(), ctx.Focus)
		// Tab from the last field wraps to the first
		kit.EditNext(b, 1)
		require.Same(t, a.BaseWidget(), ctx.Focus)
		// Shift+Tab from the first wraps to the last
		kit.EditNext(a, -1)
		require.Same(t, b.BaseWidget(), ctx.Focus)
	})
}

func TestText_Drag(t *testing.T) {
	_, _, n := fieldtest.Layout(t, New("", "", Opt{}))
	n.Edit = kit.NewTextEdit("one two", false)

	// a double-click selects the word under the pointer
	require.Equal(t, 1, n.Dbl(&kit.InputEvent{Lx: fieldtest.Renderer.Pad() + 2}))
	require.Equal(t, 0, n.Edit.Anchor)
	require.Equal(t, 3, n.Edit.Caret)

	// the drag extends the selection
	px := int(fieldtest.Renderer.TextWidth("one t", false))
	require.Equal(t, 1, n.Drag(&kit.InputEvent{Lx: fieldtest.Renderer.Pad() + px}))
	require.Greater(t, n.Edit.Caret, 3)
}

func TestText_Draw(t *testing.T) {
	t.Run("TextFieldDrawsInnerAndCaret", func(t *testing.T) {
		ctx, root, n := fieldtest.Layout(t, New("", "", Opt{}))
		n.Text = "Hi"
		ctx.LayoutDirty = true
		ctx.Layout()
		kit.DrawTree(root, fieldtest.Renderer)
		require.Equal(t, uint32(0x001D1D1D), fieldtest.Pixel(fieldtest.Renderer.R, n.X+n.W-5, n.Y+n.H/2))

		// an empty focused field puts the solid caret at the left text edge
		n.Text = ""
		ctx.LayoutDirty = true
		ctx.Layout()
		ctx.Press(n.X+n.W/2, n.Y+n.H/2, 0)
		fieldtest.Draw(root)
		require.Equal(
			t,
			uint32(0x0071A8FF),
			fieldtest.Pixel(fieldtest.Renderer.R, n.X+fieldtest.Renderer.Pad(), n.Y+n.H/2),
		)
	})

	t.Run("TeDrawSelectionAndMask", func(t *testing.T) {
		color := [4]uint8{230, 230, 230, 255}
		rect := kit.R(10, 10, 100, 20)
		r := fieldtest.Frame(120, 40)
		te := kit.NewTextEdit("abc", false)
		kit.TeKey(te, nil, "", "a", kit.Ctrl)
		fieldtest.Renderer.TeDraw(te, &rect, color)
		p := fieldtest.Pixel(r, 20, 14)
		require.Greater(t, int(p&0xFF), int((p>>16)&0xFF)+20, "the selection is blue")

		r = fieldtest.Frame(120, 40)
		te = kit.NewTextEdit("abc", false)
		te.Mask = '*'
		fieldtest.Renderer.TeDraw(te, &rect, color)
		masked := append([]uint32(nil), r.Pixels()...)
		r = fieldtest.Frame(120, 40)
		te = kit.NewTextEdit("abc", false)
		fieldtest.Renderer.TeDraw(te, &rect, color)
		require.NotEqual(t, masked, r.Pixels(), "masked glyphs differ from plain text")
	})

	t.Run("TeDrawScrollsLongText", func(t *testing.T) {
		fieldtest.Frame(120, 40)
		rect := kit.R(10, 10, 60, 20)
		te := kit.NewTextEdit(strings.Repeat("x", 100), false)
		fieldtest.Renderer.TeDraw(te, &rect, [4]uint8{230, 230, 230, 255})
		require.Greater(t, te.Scroll, float32(0))
	})

	t.Run("TextFieldPlaceholderAndMaskDraw", func(t *testing.T) {
		r := fieldtest.Frame(120, 24)
		n := New("", "", Opt{})
		n.Placeholder = "Search"
		n.X, n.Y, n.W, n.H = 0, 0, 100, 20
		n.Draw(fieldtest.Renderer)
		ph := 0

		for y := range 20 {
			for x := range 100 {
				if fieldtest.Pixel(r, x, y)&0xFF > 40 {
					ph++
				}
			}
		}
		require.Greater(t, ph, 0, "the placeholder draws")

		m := New("", "", Opt{})
		m.Edit = kit.NewTextEdit("secret", false)
		m.Mask = '*'
		m.X, m.Y, m.W, m.H = 0, 0, 100, 20
		rm := fieldtest.Frame(120, 24)
		m.Draw(fieldtest.Renderer)
		stars := 0

		for x := range 100 {
			if fieldtest.Pixel(rm, x, 10)&0xFF > 40 {
				stars++
			}
		}
		require.Greater(t, stars, 0, "the mask draws")
	})
}
