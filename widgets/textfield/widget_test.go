// SPDX-License-Identifier: GPL-3.0-or-later

package textfield

import (
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/text"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	static "github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestTextField_Configure(t *testing.T) {
	n := New("Old", "value", Opt{})
	n.Configure("", "new", rasm.Opt{}, nil)
	require.Equal(t, 1, n.ChildCount())
	require.Equal(t, "Old", n.Label)
	require.Equal(t, "new", n.Text)
}

func TestTextField_TextValue(t *testing.T) {
	w := New("", "", Opt{})

	var changes []string

	w.OnChange = func() { changes = append(changes, w.TextValue()) }
	w.SetPlaceholder("hint")
	w.SetTextValue("first")
	require.Equal(t, "hint", w.Placeholder)
	require.Equal(t, "first", w.TextValue())
	w.SetValueString("second")
	w.SetValueString("second")
	require.Equal(t, []string{"second"}, changes)
}

func TestBeginEdit(t *testing.T) {
	t.Run("CommitsPreviousField", func(t *testing.T) {
		a, b := New("", "one", Opt{}), New("", "two", Opt{})
		ctx := rasm.NewContext(column.New(column.Opt{}, a, b))

		defer ctx.Free()

		a.Activate()
		a.Key(&input.Event{Text: "changed"})
		b.Activate()
		require.Same(t, &b.Base, ctx.Focus)
		require.Equal(t, "changed", a.Text)
		require.Nil(t, a.Edit)
	})
	t.Run("CommitCallbackOpensTarget", func(t *testing.T) {
		b := New("", "two", Opt{})
		a := New("", "one", Opt{OnChange: func(string) { b.Activate() }})
		s := coretest.New(column.New(column.Opt{}, a, b), 200, 80)

		defer s.Close()

		s.Ctx.FocusNode(a)
		s.Key("x", "x", 0)
		s.Ctx.FocusNode(b)
		s.Key("y", "y", 0)
		require.Same(t, &b.Base, s.Focus())
		require.NotNil(t, b.Edit)
		require.Equal(t, "y", b.Edit.Text)
	})
}

func TestHandleKey(t *testing.T) {
	w := New("", "aé", Opt{})
	ctx := rasm.NewContext(w)

	defer ctx.Free()

	w.Edit = BeginEdit(w, w.Text, false)

	ctx.RD = nil

	w.Key(&input.Event{Keysym: "Left"})
	require.Equal(t, 1, w.Edit.Caret)
}

func TestTextField_WidgetInfo(t *testing.T) {
	field := New("", "", Opt{})
	require.Equal(t, rasm.ClsInteractive|rasm.ClsValue|rasm.ClsDrags, field.Meta.Flags)
	require.Equal(t, input.CursorText, field.Meta.Cursor)
	require.True(t, func() bool {
		_, ok := field.Widget().(rasm.Editor)

		return ok
	}())
	require.True(t, func() bool {
		_, ok := field.Widget().(rasm.TextParser)

		return ok
	}())
}

func TestTextField_Measure(t *testing.T) {
	rd := rasm.NewRenderer()

	n := New("", "", Opt{})
	w, h := n.Measure(rd)
	require.InDelta(t, 7*rd.Unit(), w, 0)
	require.InDelta(t, rd.Unit(), h, 0)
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

func TestTextField_SetMask(t *testing.T) {
	for _, tc := range []struct {
		name, v string
		want    rune
	}{
		{"set", "x", 'x'},
		{"first multibyte rune", "éx", 'é'},
		{"empty clears", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := New("", "1234", Opt{})
			n.SetMask("*")
			n.Activate()
			n.SetMask(tc.v)
			require.Equal(t, tc.want, n.Mask)
			require.Equal(t, n.Mask, n.Edit.Mask)
		})
	}
}

func TestTextField_Key(t *testing.T) {
	t.Run("undo typing burst inside change callback", func(t *testing.T) {
		field := New("", "", Opt{Live: true})
		s := coretest.New(field, 200, 40)

		defer s.Close()

		field.OnChange = func() {
			if field.Text == "ab" {
				field.OnChange = nil

				require.True(t, s.Ctx.History.Undo())
			}
		}

		s.Click(field.W/2, field.H/2, 0)
		s.Key("a", "a", 0)
		s.Key("b", "b", 0)
		require.Empty(t, field.Text)
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "ab", field.Text)
	})

	t.Run("removing middle field keeps typing groups separate", func(t *testing.T) {
		a := New("", "", Opt{Live: true})
		b := New("", "", Opt{Live: true})
		root := column.New(column.Opt{}, a, b)
		s := coretest.New(root, 200, 80)

		defer s.Close()

		for _, field := range []*TextField{a, b, a} {
			s.Click(field.X+field.W/2, field.Y+field.H/2, 0)
			s.Key("x", "x", 0)
		}

		require.Equal(t, "xx", a.Text)
		require.Equal(t, "x", b.Text)
		root.Remove(b)
		s.Key("", "Left", 0)
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "x", a.Text)
	})

	t.Run("button click commits within history limit", func(t *testing.T) {
		field := New("", "", Opt{})
		btn := button.New("Apply", button.Opt{})
		s := coretest.New(column.New(column.Opt{}, field, btn), 200, 80)

		defer s.Close()

		s.Ctx.History.Limit = 1
		s.Click(field.X+field.W/2, field.Y+field.H/2, 0)
		s.Key("a", "a", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "a", field.Text)

		s.Click(field.X+field.W/2, field.Y+field.H/2, 0)
		s.Key("", "End", 0)
		s.Key("b", "b", 0)
		s.Click(btn.X+btn.W/2, btn.Y+btn.H/2, 0)
		require.Equal(t, "ab", field.Text)

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "a", field.Text)
		require.False(t, s.Ctx.History.Undo())
	})

	t.Run("nested navigation preserves live typing group", func(t *testing.T) {
		field := New("", "", Opt{Live: true})
		s := coretest.New(field, 200, 40)

		defer s.Close()

		field.OnChange = func() { s.Ctx.Key("", "Left", 0) }
		s.Click(field.W/2, field.H/2, 0)
		s.Key("a", "a", 0)
		s.Key("b", "b", 0)
		require.Equal(t, "ba", field.Text)
		require.True(t, s.Ctx.History.Undo())
		require.Empty(t, field.Text)
	})

	t.Run("nested navigation preserves commit limit", func(t *testing.T) {
		field := New("", "", Opt{})
		s := coretest.New(field, 200, 40)

		defer s.Close()

		s.Ctx.History.Limit = 1
		field.OnChange = func() { s.Ctx.Key("", "Left", 0) }

		for _, key := range []string{"a", "b"} {
			s.Click(field.W/2, field.H/2, 0)
			s.Key(key, key, 0)
			s.Key("", "Return", 0)
		}

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "a", field.Text)
		require.False(t, s.Ctx.History.Undo())
	})

	t.Run("nested paste is a separate edit", func(t *testing.T) {
		field := New("", "start", Opt{})
		s := coretest.New(field, 200, 40)

		defer s.Close()

		field.OnChange = func() {
			field.OnChange = nil

			s.SetClipboard("second")
			s.Ctx.Key("", "v", input.Ctrl)
		}

		s.Motion(10, 10, 0)
		s.SetClipboard("first")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "second", field.Text)
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "first", field.Text)
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "start", field.Text)
	})

	for _, tc := range []struct {
		name string
		move func(*rasm.Context)
	}{
		{"motion", func(ctx *rasm.Context) { ctx.Motion(10, 10, 0) }},
		{"left", func(ctx *rasm.Context) { ctx.Key("", "Left", 0) }},
	} {
		t.Run("replacement after nested "+tc.name, func(t *testing.T) {
			var (
				changes []string
				field   *TextField
			)

			field = New("", "", Opt{Live: true, OnChange: func(value string) {
				changes = append(changes, value)
				if value == "ab" {
					tc.move(field.Ctx())
					field.FromText("AB")
				}
			}})

			s := coretest.New(field, 200, 40)

			defer s.Close()

			s.Click(field.W/2, field.H/2, 0)
			s.Key("a", "a", 0)
			s.Key("b", "b", 0)
			require.Equal(t, "AB", field.Text)

			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, []string{"a", "ab", "AB", "a"}, changes)
			require.Equal(t, "a", field.Text)
			require.True(t, s.Ctx.History.Undo())
			require.Empty(t, field.Text)

			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, "a", field.Text)
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, "AB", field.Text)
		})
	}

	t.Run("live typing undoes as one group", func(t *testing.T) {
		field := New("", "", Opt{Live: true})
		s := coretest.New(field, 200, 40)

		defer s.Close()

		s.Click(field.W/2, field.H/2, 0)
		s.Key("a", "a", 0)
		s.Key("b", "b", 0)
		require.Equal(t, "ab", field.Text)
		s.Key("", "Return", 0)
		require.True(t, s.Ctx.History.Undo())
		require.Empty(t, field.Text)
	})

	t.Run("ReopenOnCommit", func(t *testing.T) {
		field := New("", "", Opt{})
		s := coretest.New(field, 200, 30)

		defer s.Close()

		field.OnChange = field.Activate
		s.Ctx.FocusNode(field)
		s.Key("x", "x", 0)
		s.Key("", "Return", 0)
		s.Key("y", "y", 0)
		require.Same(t, &field.Base, s.Focus())
		require.NotNil(t, field.Edit)
		require.Equal(t, "y", field.Edit.Text)
	})

	for _, key := range []string{"Return", "Tab"} {
		t.Run("RedirectFocusOn"+key, func(t *testing.T) {
			a, b, c := New("", "a", Opt{}), New("", "b", Opt{}), New("", "c", Opt{})
			s := coretest.New(column.New(column.Opt{}, a, b, c), 200, 150)

			defer s.Close()

			if key == "Return" {
				a.SetEvents(true)

				s.Ctx.Tap = func(e rasm.Event) {
					if e.EventKind() == rasm.BuiltinKind(rasm.EvSubmit) {
						s.Ctx.FocusNode(c)
					}
				}
			} else {
				a.OnChange = func() { s.Ctx.FocusNode(c) }
			}

			s.Ctx.FocusNode(a)
			s.Key("x", "x", 0)
			s.Key("", key, 0)
			require.Same(t, &c.Base, s.Focus())
			require.Nil(t, a.Edit)
			require.Nil(t, b.Edit)
			require.NotNil(t, c.Edit)
		})
	}

	t.Run("TextClickFocusTypeConfirm", func(t *testing.T) {
		ctx, _, n := coretest.LayoutField(t, column.New(column.Opt{}), New("", "", Opt{}))

		n.Text = "abc"
		ctx.LayoutDirty = true
		ctx.Layout()

		submits := 0

		n.SetEvents(true)

		ctx.Tap = func(e rasm.Event) {
			if e.EventKind() == rasm.BuiltinKind(rasm.EvSubmit) {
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
		ctx, _, n := coretest.LayoutField(t, column.New(column.Opt{}), New("", "", Opt{}))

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
		ctx, _, n := coretest.LayoutField(t, column.New(column.Opt{}), New("", "", Opt{}))

		n.Text = "abc"
		ctx.LayoutDirty = true
		ctx.Layout()

		ctx.Press(n.X+n.W/2, n.Y+n.H/2, 0)
		ctx.Key("", "a", input.Ctrl)
		require.Equal(t, 0, n.Edit.Anchor)
		require.Equal(t, 3, n.Edit.Caret)
		ctx.Key("", "c", input.Ctrl)
		require.Equal(t, "abc", ctx.Clipboard.Get())

		ctx.Key("", "End", 0)
		ctx.Key("", "v", input.Ctrl)
		require.Equal(t, "abcabc", n.Edit.Text)
		ctx.Key("", "Return", 0)
		require.Equal(t, "abcabc", n.Text)
	})

	t.Run("TextTabWalksFields", func(t *testing.T) {
		ctx, root, a := coretest.LayoutField(t, column.New(column.Opt{}), New("", "", Opt{}))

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
		root := column.New(column.Opt{})
		root.Add(a)
		root.Add(b)

		ctx := rasm.NewContext(root)

		ctx.WinW, ctx.WinH = 200, 100
		root.X, root.Y, root.W, root.H = 0, 0, 200, 100

		ctx.Layout()
		a.Activate()
		rasm.EditNext(a, 1)
		require.Same(t, b.BaseWidget(), ctx.Focus)
		// Tab from the last field wraps to the first
		rasm.EditNext(b, 1)
		require.Same(t, a.BaseWidget(), ctx.Focus)
		// Shift+Tab from the first wraps to the last
		rasm.EditNext(a, -1)
		require.Same(t, b.BaseWidget(), ctx.Focus)
	})
}

func TestTextField_Drag(t *testing.T) {
	rd := rasm.NewRenderer()

	t.Run("masked field still selects on hold", func(t *testing.T) {
		field := New("", "one two", Opt{})
		field.SetMask("•")

		s := coretest.New(column.New(column.Opt{}, field), 320, 100)

		defer s.Close()

		s.Frame()

		x := float32(field.X+s.Ctx.RD.Pad()) + s.Ctx.RD.TextWidth("•", false)
		y := float32(field.Y + field.H/2)
		s.Touch(1, input.TouchDown, x, y, 0)
		s.Touch(1, input.TouchMove, x+4, y, 0)
		s.Advance(600 * time.Millisecond)
		s.Touch(1, input.TouchUp, x, y, 0)
		s.Frame()

		require.Nil(t, field.Ime())
		require.Equal(t, 0, field.Edit.Anchor)
		require.Equal(t, 3, field.Edit.Caret)
	})

	t.Run("drag both handles below the field", func(t *testing.T) {
		field := New("", "one two three", Opt{Live: true})
		s := coretest.New(column.New(column.Opt{Padding: 48}, field), 360, 200)

		defer s.Close()

		s.Frame()

		x := func(prefix string) float32 {
			return float32(field.X+s.Ctx.RD.Pad()) + s.Ctx.RD.TextWidth(prefix, false)
		}
		y := float32(field.Y + field.H/2)
		s.Touch(1, input.TouchDown, x("one t"), y, 0)
		s.Advance(600 * time.Millisecond)
		s.Touch(1, input.TouchUp, x("one t"), y, 0)
		s.Frame()
		require.Equal(t, 4, field.Edit.Anchor)
		require.Equal(t, 7, field.Edit.Caret)

		y = float32(field.Y + field.H + 10)
		for _, drag := range [][2]string{{"one ", "o"}, {"one two", "one two th"}} {
			s.Touch(1, input.TouchDown, x(drag[0]), y, 0)
			s.Touch(1, input.TouchMove, x(drag[1]), y, 0)
			s.Touch(1, input.TouchUp, x(drag[1]), y, 0)
			s.Frame()
			require.Same(t, &field.Base, s.Ctx.Focus)
		}

		s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Result: "X"})
		s.Frame()
		require.Equal(t, "oXree", field.Text)
	})

	t.Run("hold selects a word and typing replaces it", func(t *testing.T) {
		field := New("", "one two", Opt{Live: true})
		s := coretest.New(column.New(column.Opt{}, field), 320, 100)

		defer s.Close()

		s.Frame()

		x := float32(field.X+s.Ctx.RD.Pad()) + s.Ctx.RD.TextWidth("o", false)
		y := float32(field.Y + field.H/2)

		s.Touch(1, input.TouchDown, x, y, 0)
		s.Touch(1, input.TouchMove, x+4, y, 0)
		s.Advance(600 * time.Millisecond)
		s.Touch(1, input.TouchUp, x, y, 0)
		s.Frame()
		require.NotNil(t, field.Edit)
		require.Equal(t, 0, field.Edit.Anchor)
		require.Equal(t, 3, field.Edit.Caret)

		s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Result: "new"})
		s.Frame()
		require.Equal(t, "new two", field.Text)
	})

	t.Run("drag cancels the hold and keeps the selected range", func(t *testing.T) {
		field := New("", "one two", Opt{})
		s := coretest.New(column.New(column.Opt{}, field), 320, 100)

		defer s.Close()

		s.Frame()

		x := float32(field.X + s.Ctx.RD.Pad())
		y := float32(field.Y + field.H/2)
		end := x + s.Ctx.RD.TextWidth("one tw", false)

		s.Touch(1, input.TouchDown, x, y, 0)
		s.Touch(1, input.TouchMove, end, y, 0)
		s.Advance(600 * time.Millisecond)
		s.Touch(1, input.TouchUp, end, y, 0)
		s.Frame()
		require.NotNil(t, field.Edit)
		require.Equal(t, 0, field.Edit.Anchor)
		require.Equal(t, 6, field.Edit.Caret)
	})

	_, _, n := coretest.LayoutField(t, column.New(column.Opt{}), New("", "", Opt{}))

	n.Edit = text.NewEditor("one two", false)

	// a double-click selects the word under the pointer
	require.Equal(t, 1, n.Dbl(&input.Event{Lx: rd.Pad() + 2}))
	require.Equal(t, 0, n.Edit.Anchor)
	require.Equal(t, 3, n.Edit.Caret)

	// the drag extends the selection
	px := int(rd.TextWidth("one t", false))
	require.Equal(t, 1, n.Drag(&input.Event{Lx: rd.Pad() + px}))
	require.Greater(t, n.Edit.Caret, 3)
}

func TestTextField_Draw(t *testing.T) {
	rd := rasm.NewRenderer()

	t.Run("TextFieldDrawsInnerAndCaret", func(t *testing.T) {
		ctx, root, n := coretest.LayoutField(t, column.New(column.Opt{}), New("", "", Opt{}))

		n.Text = "Hi"
		ctx.LayoutDirty = true
		ctx.Layout()
		coretest.Draw(rd, root)
		require.Equal(t, uint32(0x001D1D1D), coretest.Pixel(rd.R, n.X+n.W-5, n.Y+n.H/2))

		// an empty focused field puts the solid caret at the left text edge
		n.Text = ""
		ctx.LayoutDirty = true
		ctx.Layout()
		ctx.Press(n.X+n.W/2, n.Y+n.H/2, 0)
		coretest.Draw(rd, root)
		require.Equal(
			t,
			uint32(0x0071A8FF),
			coretest.Pixel(rd.R, n.X+rd.Pad(), n.Y+n.H/2),
		)
	})

	t.Run("TeDrawSelectionAndMask", func(t *testing.T) {
		color := [4]uint8{230, 230, 230, 255}
		rect := rasm.Pixels(10, 10, 100, 20)
		r := coretest.Frame(rd, 120, 40)
		te := text.NewEditor("abc", false)
		te.Key(nil, nil, "", "a", input.Ctrl)
		DrawEdit(te, rd, &rect, color)

		p := coretest.Pixel(r, 20, 14)
		require.Greater(t, int(p&0xFF), int((p>>16)&0xFF)+20, "the selection is blue")

		r = coretest.Frame(rd, 120, 40)
		te = text.NewEditor("abc", false)
		te.Mask = '*'
		DrawEdit(te, rd, &rect, color)

		masked := append([]uint32(nil), r.Pixels()...)

		r = coretest.Frame(rd, 120, 40)
		te = text.NewEditor("abc", false)
		DrawEdit(te, rd, &rect, color)
		require.NotEqual(t, masked, r.Pixels(), "masked glyphs differ from plain text")
	})

	t.Run("TeDrawScrollsLongText", func(t *testing.T) {
		coretest.Frame(rd, 120, 40)

		rect := rasm.Pixels(10, 10, 60, 20)
		te := text.NewEditor(strings.Repeat("x", 100), false)
		DrawEdit(te, rd, &rect, [4]uint8{230, 230, 230, 255})
		require.Greater(t, te.Scroll, float32(0))
	})

	t.Run("TextFieldPlaceholderAndMaskDraw", func(t *testing.T) {
		n := New("", "", Opt{})
		caption := rasm.As[*static.Text](n.Child(0))
		rasm.Arrange(n, 0, 0, 100, 20, rd)

		draw := func() []uint32 {
			r := coretest.Frame(rd, 120, 24)
			rasm.DrawTree(n, rd)

			return r.Pixels()
		}

		empty := draw()

		n.SetPlaceholder("Search")
		n.SetMask("*")
		require.NotEqual(t, empty, draw())
		require.Equal(t, "Search", caption.Text)

		n.SetTextValue("secret")

		masked := draw()

		require.NotEqual(t, empty, masked)
		require.Equal(t, "******", caption.Text)
		n.SetMask("")
		n.SetTextValue("******")
		require.Equal(t, masked, draw())

		n.SetTextValue("secret")
		n.SetMask("*")
		n.Activate()
		require.NotEqual(t, empty, draw())
		require.Empty(t, caption.Text)
		require.Equal(t, '*', n.Edit.Mask)
	})
}

func TestDrawEdit(t *testing.T) {
	t.Run("Arabic composition", func(t *testing.T) {
		rd := rasm.NewRenderer()
		coretest.Frame(rd, 240, 32)

		te := text.NewEditor("سلام", false)

		te.Ime.Text = "ي"
		te.Ime.Cursor = len(te.Ime.Text)

		rect := rasm.Pixels(0, 0, 240, 32)
		DrawEdit(te, rd, &rect, rasm.DefaultTheme().Text)
		require.Equal(t, rd.Pad(), te.Ime.CaretX)
	})

	r := gpu.NewRaster(80, 24)
	te := text.NewEditor("", false)
	rect := rasm.Pixels(0, 0, 80, 24)
	rd := rasm.NewRenderer()
	rd.BeginFrame(r, 80, 24)
	DrawEdit(te, rd, &rect, rasm.DefaultTheme().Text)

	cur := colors.RGBA(rasm.DefaultTheme().Cursor)
	x := rect.Min.X + rasm.Pad()
	px := r.Pixels()[x+rect.Dy()/2*r.Width()]
	require.InDelta(t, cur[2], float64(px&0xFF)/255, 0.02, "the caret paints the cursor color")
}
