// SPDX-License-Identifier: GPL-3.0-or-later

package textfield

import (
	"image"
	"image/color"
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

type undoColumn struct {
	column.Column

	remount func()
}

func TestTextField_Init(t *testing.T) {
	n := rasm.Init(&TextField{Label: "Old", Text: "value"})
	n.SetTextValue("new")
	n.Init()
	require.Equal(t, 1, n.ChildCount())
	require.Equal(t, "Old", n.Label)
	require.Equal(t, "new", n.Text)
}

func (c *undoColumn) Init() {
	c.InitFor(c)
}

func (c *undoColumn) ChildUndo(*rasm.Base) func() {
	c.remount()

	return nil
}

func TestTextField_TextValue(t *testing.T) {
	for _, setter := range []string{"SetValueString", "FromText"} {
		t.Run(setter+" remount during child undo", func(t *testing.T) {
			w := &TextField{Text: "old"}
			root := &undoColumn{}

			root.Content = []rasm.Widget{w}

			s := coretest.New(root, 200, 40)
			defer s.Close()

			var changes []string

			root.remount = func() {
				s.Close()

				next := coretest.New(root, 200, 40)
				t.Cleanup(next.Close)

				w.SetTextValue("new session")
				w.Activate()

				w.OnChange = func(value string) { changes = append(changes, value) }
			}

			s.Ctx.Bind("ctrl+s", func() {
				if setter == "SetValueString" {
					w.SetValueString("stale")
				} else {
					w.FromText("stale")
				}
			})

			s.Key("", "s", input.Ctrl)
			require.NotSame(t, s.Ctx, w.Ctx())
			require.NotNil(t, w.Edit)
			require.Empty(t, changes)
			require.Equal(t, "new session", w.Text)
			require.Equal(t, "new session", w.Edit.Text)
		})
	}

	w := rasm.Init(&TextField{})

	var changes []string

	w.BeforeChange = func() { changes = append(changes, w.TextValue()) }
	w.SetPlaceholder("hint")
	w.SetTextValue("first")
	require.Equal(t, "hint", w.Placeholder)
	require.Equal(t, "first", w.TextValue())
	w.SetValueString("second")
	w.SetValueString("second")
	require.Equal(t, []string{"second"}, changes)
}

func TestTextField_Changing(t *testing.T) {
	w := rasm.Init(&TextField{Text: "outer"})
	s := coretest.New(w, 200, 40)

	defer s.Close()

	s.Frame()

	var calls []string

	w.BeforeChange = func() {
		require.True(t, w.Changing())

		calls = append(calls, "before:"+w.Text)

		if w.Text == "outer" {
			w.SetValueString("")
			require.False(t, w.Changing())

			w.Text = "outer"
			require.True(t, w.Changing())
		}
	}
	w.OnChange = func(value string) {
		require.True(t, w.Changing())

		calls = append(calls, "change:"+value)
	}

	rasm.Changed(w)
	require.False(t, w.Changing())
	require.Equal(t, []string{"before:outer", "before:", "change:", "change:outer"}, calls)
}

func TestBeginEdit(t *testing.T) {
	t.Run("CommitsPreviousField", func(t *testing.T) {
		a, b := rasm.Init(&TextField{Text: "one"}), rasm.Init(&TextField{Text: "two"})
		ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{a, b}}))

		defer ctx.Free()

		a.Activate()
		a.Key(&input.Event{Text: "changed"})
		b.Activate()
		require.Same(t, &b.Base, ctx.Focus)
		require.Equal(t, "changed", a.Text)
		require.Nil(t, a.Edit)
	})
	t.Run("CommitCallbackOpensTarget", func(t *testing.T) {
		b := rasm.Init(&TextField{Text: "two"})
		a := rasm.Init(&TextField{Text: "one", OnChange: func(string) { b.Activate() }})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{a, b}}), 200, 80)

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
	w := rasm.Init(&TextField{Text: "aé"})
	ctx := rasm.NewContext(w)

	defer ctx.Free()

	w.Edit = BeginEdit(w, w.Text, false)

	ctx.RD = nil

	w.Key(&input.Event{Keysym: "Left"})
	require.Equal(t, 1, w.Edit.Caret)
}

func TestTextField_Metadata(t *testing.T) {
	field := rasm.Init(&TextField{})
	require.Equal(
		t,
		rasm.FlagInteractive|rasm.FlagTouchPress|rasm.FlagBoundedTree|rasm.FlagTextInput|rasm.FlagTabStop,
		field.Meta.Flags,
	)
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

func TestTextField_Layout(t *testing.T) {
	rd := rasm.NewRenderer()

	n := rasm.Init(&TextField{})
	w, h := n.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
	require.InDelta(t, 7*rd.Unit(), w, 0)
	require.InDelta(t, rd.Unit(), h, 0)
}

func TestTextField_Placed(t *testing.T) {
	rd := rasm.NewRenderer()
	coretest.Frame(rd, 160, 40)

	w := rasm.Init(&TextField{Text: strings.Repeat("abcdef", 12)})
	s := coretest.New(w, 80, 24)

	defer s.Close()

	w.Activate()
	require.Same(t, &w.Base, s.Focus())

	w.Edit.Ime.Text = "xy"
	w.Edit.Ime.Cursor = 1

	w.Relayout()
	s.Ctx.Layout()

	require.Positive(t, w.Edit.Scroll)
	require.True(t, w.Edit.Ime.CaretValid)
	require.Equal(t, w.X+w.W-rd.Pad(), w.Edit.Ime.CaretX)
	require.Equal(t, w.Edit.Ime.CaretX+5, w.Edit.Ime.CandX)
	require.False(t, w.Edit.Ime.Anchor.Empty())

	before := *w.Edit
	w.DrawTree(rd)
	require.Equal(t, before, *w.Edit)
}

func TestTextField_FromText(t *testing.T) {
	n := rasm.Init(&TextField{})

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
			n := rasm.Init(&TextField{Text: "1234"})
			n.SetMask("*")
			n.Activate()
			n.SetMask(tc.v)
			require.Equal(t, tc.want, n.Mask)
			require.Equal(t, n.Mask, n.Edit.Mask)
		})
	}
}

func TestTextField_SetValueString(t *testing.T) {
	field := rasm.Init(&TextField{Live: true})
	s := coretest.New(field, 200, 40)

	defer s.Close()

	s.Ctx.Bind("ctrl+k", "replace")

	s.Ctx.On = func(e rasm.Event) {
		if _, ok := e.(rasm.CallEvent); ok {
			field.SetValueString("preset")
		}
	}

	s.Click(field.W/2, field.H/2, 0)
	s.Key("a", "a", 0)
	s.Key("", "Return", 0)
	s.Key("", "k", input.Ctrl)
	require.Equal(t, "preset", field.Text)

	require.True(t, s.Ctx.History.Undo())
	require.Equal(t, "a", field.Text)
	require.True(t, s.Ctx.History.Undo())
	require.Empty(t, field.Text)
	require.True(t, s.Ctx.History.Redo())
	require.Equal(t, "a", field.Text)
	require.True(t, s.Ctx.History.Redo())
	require.Equal(t, "preset", field.Text)
}

func TestTextField_Press(t *testing.T) {
	t.Run("edit opened before mount", func(t *testing.T) {
		w := rasm.Init(&TextField{Text: "abcdefghij"})
		w.SetMask("*")
		w.Activate()

		s := coretest.New(w, 300, 40)

		defer s.Close()

		require.Nil(t, s.Ctx.Focus)

		endX := w.Edit.Ime.CaretX

		s.Motion(10, 20, 0)
		s.Key("", "Home", 0)
		s.Ctx.Layout()
		require.Zero(t, w.Edit.Caret)
		require.Equal(t, s.Ctx.RD.Pad(), w.Edit.Ime.CaretX)

		s.Click(290, 20, 0)
		s.Frame()
		require.Equal(t, len(w.Edit.Text), w.Edit.Caret)
		require.Equal(t, endX, w.Edit.Ime.CaretX)
	})

	for _, tc := range []struct {
		name        string
		home, paint bool
	}{
		{name: "first click"},
		{name: "immediately after Home", home: true},
		{name: "after Home and a frame", home: true, paint: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			field := rasm.Init(&TextField{Text: strings.Repeat("abcdef", 12)})
			s := coretest.New(field, 80, 24)

			defer s.Close()

			if tc.home {
				field.Activate()
				s.Frame()
				require.Positive(t, field.Edit.Scroll)
				s.Key("", "Home", 0)
			}

			if tc.paint {
				s.Frame()
			}

			s.Click(field.X+1, field.Y+field.H/2, 0)
			require.Zero(t, field.Edit.Caret)
		})
	}
}

func TestTextField_Key(t *testing.T) {
	t.Run("inactive paste distinguishes missing, literal and empty text", func(t *testing.T) {
		w := &TextField{Text: "keep"}
		s := coretest.New(w, 240, 40)

		defer s.Close()

		s.Ctx.SetHost(rasm.NoHost{})
		s.Motion(10, 10, 0)
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "keep", w.Text)

		s.Ctx.Clipboard.Set("  keep  ")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "  keep  ", w.Text)

		s.Ctx.Clipboard.Set("")
		s.Key("", "v", input.Ctrl)
		require.Empty(t, w.Text)
	})
	t.Run("focused live paste ends typing burst after confirmation", func(t *testing.T) {
		field := rasm.Init(&TextField{Live: true})
		s := coretest.New(field, 200, 40)

		defer s.Close()

		s.Click(field.W/2, field.H/2, 0)
		s.Key("a", "a", 0)
		s.SetClipboard("b")
		s.Key("", "v", input.Ctrl)
		s.Key("", "Return", 0)
		require.Nil(t, field.Edit)
		require.Equal(t, "ab", field.Text)

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "a", field.Text)
		require.True(t, s.Ctx.History.Undo())
		require.Empty(t, field.Text)
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "a", field.Text)
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "ab", field.Text)
	})

	t.Run("undo typing burst inside change callback", func(t *testing.T) {
		field := rasm.Init(&TextField{Live: true})
		s := coretest.New(field, 200, 40)

		defer s.Close()

		field.OnChange = func(string) {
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
		a := rasm.Init(&TextField{Live: true})
		b := rasm.Init(&TextField{Live: true})
		root := rasm.Init(&column.Column{Content: []rasm.Widget{a, b}})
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
		field := rasm.Init(&TextField{})
		btn := rasm.Init(&button.Button{Label: "Apply"})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{field, btn}}), 200, 80)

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
		field := rasm.Init(&TextField{Live: true})
		s := coretest.New(field, 200, 40)

		defer s.Close()

		field.OnChange = func(string) { s.Ctx.Key("", "Left", 0) }
		s.Click(field.W/2, field.H/2, 0)
		s.Key("a", "a", 0)
		s.Key("b", "b", 0)
		require.Equal(t, "ba", field.Text)
		require.True(t, s.Ctx.History.Undo())
		require.Empty(t, field.Text)
	})

	t.Run("nested navigation preserves commit limit", func(t *testing.T) {
		field := rasm.Init(&TextField{})
		s := coretest.New(field, 200, 40)

		defer s.Close()

		s.Ctx.History.Limit = 1
		field.OnChange = func(string) { s.Ctx.Key("", "Left", 0) }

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
		field := rasm.Init(&TextField{Text: "start"})
		s := coretest.New(field, 200, 40)

		defer s.Close()

		field.OnChange = func(string) {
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

			field = rasm.Init(&TextField{Live: true, OnChange: func(value string) {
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
		field := rasm.Init(&TextField{Live: true})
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
		field := rasm.Init(&TextField{})
		s := coretest.New(field, 200, 30)

		defer s.Close()

		field.BeforeChange = field.Activate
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
			a, b, c := rasm.Init(
				&TextField{Text: "a"},
			), rasm.Init(
				&TextField{Text: "b"},
			), rasm.Init(
				&TextField{Text: "c"},
			)
			s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{a, b, c}}), 200, 150)

			defer s.Close()

			if key == "Return" {
				a.SetEvents(true)

				s.Ctx.Tap = func(e rasm.Event) {
					if e.EventKind() == rasm.BuiltinKind(rasm.EvSubmit) {
						s.Ctx.FocusNode(c)
					}
				}
			} else {
				a.BeforeChange = func() { s.Ctx.FocusNode(c) }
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
		ctx, _, n := coretest.LayoutField(t, rasm.Init(&column.Column{}), rasm.Init(&TextField{}))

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
		ctx, _, n := coretest.LayoutField(t, rasm.Init(&column.Column{}), rasm.Init(&TextField{}))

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
		ctx, _, n := coretest.LayoutField(t, rasm.Init(&column.Column{}), rasm.Init(&TextField{}))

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
		ctx, root, a := coretest.LayoutField(t, rasm.Init(&column.Column{}), rasm.Init(&TextField{}))

		a.Text = "one"

		b := rasm.Init(&TextField{})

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
		a := rasm.Init(&TextField{})
		b := rasm.Init(&TextField{})
		root := rasm.Init(&column.Column{})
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

	t.Run("drag back to the scrolled edge without a frame", func(t *testing.T) {
		field := rasm.Init(&TextField{Text: strings.Repeat("a b c ", 12)})
		s := coretest.New(field, 80, 24)

		defer s.Close()

		field.Activate()
		s.Frame()
		s.Press(23, 12, 0)
		s.Motion(-50, 12, 0)

		left := field.Edit.Caret
		require.Positive(t, left)
		require.Less(t, left, field.Edit.Anchor)
		s.Motion(rd.Pad(), 12, 0)
		s.Release(rd.Pad(), 12, 0)
		require.Equal(t, left, field.Edit.Caret)
	})

	t.Run("inherited font scale places both ends of a selection", func(t *testing.T) {
		field := &TextField{Text: "MMMMMMMM"}
		parent := rasm.Init(&column.Column{Content: []rasm.Widget{field}})
		parent.SetFontScale(2)

		s := coretest.New(parent, 360, 100)
		defer s.Close()

		s.Frame()

		scaled := rasm.NewRenderer()

		scaled.TextScale = 2

		x, y := field.X+scaled.Pad(), field.Y+field.H/2
		end := x + int(scaled.TextWidth("MMMM", false))

		s.Press(x+int(scaled.TextWidth("MM", false)), y, 0)
		s.Motion(end, y, 0)
		s.Release(end, y, 0)
		require.NotNil(t, field.Edit)
		require.Equal(t, 2, field.Edit.Anchor)
		require.Equal(t, 4, field.Edit.Caret)
		require.InDelta(t, 1, s.Ctx.RD.TextScale, 0)
	})

	t.Run("masked field still selects on hold", func(t *testing.T) {
		field := rasm.Init(&TextField{Text: "one two"})
		field.SetMask("•")

		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{field}}), 320, 100)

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
		field := rasm.Init(&TextField{Text: "one two three", Live: true})
		s := coretest.New(rasm.Init(&column.Column{Padding: 48, Content: []rasm.Widget{field}}), 360, 200)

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
		field := rasm.Init(&TextField{Text: "one two", Live: true})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{field}}), 320, 100)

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
		field := rasm.Init(&TextField{Text: "one two"})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{field}}), 320, 100)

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

	_, _, n := coretest.LayoutField(t, rasm.Init(&column.Column{}), rasm.Init(&TextField{}))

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

func TestTextField_DrawTree(t *testing.T) {
	rd := rasm.NewRenderer()

	t.Run("TextFieldDrawsInnerAndCaret", func(t *testing.T) {
		ctx, root, n := coretest.LayoutField(t, rasm.Init(&column.Column{}), rasm.Init(&TextField{}))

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
		ctx.Layout()
		coretest.Draw(rd, root)
		require.Equal(
			t,
			uint32(0x0071A8FF),
			coretest.Pixel(rd.R, n.X+rd.Pad(), n.Y+n.H/2),
		)
	})

	t.Run("TeDrawSelectionAndMask", func(t *testing.T) {
		ink := color.NRGBA{230, 230, 230, 255}
		rect := rasm.Pixels(10, 10, 100, 20)
		r := coretest.Frame(rd, 120, 40)
		te := text.NewEditor("abc", false)
		te.Key(nil, nil, "", "a", input.Ctrl)
		PlaceEdit(te, rd, &rect)
		DrawEdit(te, rd, &rect, ink)

		p := coretest.Pixel(r, rect.Min.X+rd.Pad()+2, rect.Min.Y+5)
		require.Greater(t, int(p&0xFF), int((p>>16)&0xFF)+20, "the selection is blue")

		r = coretest.Frame(rd, 120, 40)
		te = text.NewEditor("abc", false)
		te.Mask = '*'
		PlaceEdit(te, rd, &rect)
		DrawEdit(te, rd, &rect, ink)

		masked := append([]uint32(nil), r.Pixels()...)

		r = coretest.Frame(rd, 120, 40)
		te = text.NewEditor("abc", false)
		PlaceEdit(te, rd, &rect)
		DrawEdit(te, rd, &rect, ink)
		require.NotEqual(t, masked, r.Pixels(), "masked glyphs differ from plain text")
	})

	t.Run("placement scrolls long text", func(t *testing.T) {
		coretest.Frame(rd, 120, 40)

		rect := rasm.Pixels(10, 10, 60, 20)
		te := text.NewEditor(strings.Repeat("x", 100), false)
		PlaceEdit(te, rd, &rect)
		require.Greater(t, te.Scroll, float32(0))
	})

	t.Run("TextFieldPlaceholderAndMaskDraw", func(t *testing.T) {
		n := rasm.Init(&TextField{})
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
		require.Equal(t, "Search", caption.String)

		n.SetTextValue("secret")

		masked := draw()

		require.NotEqual(t, empty, masked)
		require.Equal(t, "******", caption.String)
		n.SetMask("")
		n.SetTextValue("******")
		require.Equal(t, masked, draw())

		n.SetTextValue("secret")
		n.SetMask("*")
		n.Activate()
		require.NotEqual(t, empty, draw())
		require.Empty(t, caption.String)
		require.Equal(t, '*', n.Edit.Mask)
	})
}

func TestDrawEdit(t *testing.T) {
	t.Run("paint leaves editor geometry alone", func(t *testing.T) {
		rd := rasm.NewRenderer()
		coretest.Frame(rd, 80, 24)

		te := text.NewEditor(strings.Repeat("x", 60), true)
		before := *te
		rect := rasm.Pixels(0, 0, 80, 24)
		DrawEdit(te, rd, &rect, rasm.DefaultTheme().Text)
		require.Equal(t, before, *te)
	})

	for _, name := range []string{"Arabic composition", "scrolled masked graphemes"} {
		t.Run(name, func(t *testing.T) {
			rd := rasm.NewRenderer()
			r := coretest.Frame(rd, 270, 100)
			te := text.NewEditor("سلام", false)

			if name == "Arabic composition" {
				te.Ime.Text = "ي"
				te.Ime.Cursor = len(te.Ime.Text)
			} else {
				te = text.NewEditor(strings.Repeat("ábc d", 70), false)
				te.Mask = '*'
			}

			rect := rasm.Pixels(15, 10, 140, 24)
			PlaceEdit(te, rd, &rect)

			if name == "Arabic composition" {
				require.Equal(t, rect.Min.X+rd.Pad(), te.Ime.CaretX)
			} else {
				require.Positive(t, te.Scroll)
			}

			before := *te
			DrawEdit(te, rd, &rect, rd.Theme.Text)
			require.Equal(t, uint32(0x0071A8FF), coretest.Pixel(r, te.Ime.CaretX, rect.Min.Y+12))

			shift := image.Pt(50, 40)
			moved := rect.Add(shift)
			next := coretest.Frame(rd, 270, 100)
			DrawEdit(te, rd, &moved, rd.Theme.Text)
			require.Equal(t, before, *te)
			require.Equal(t, uint32(0x0071A8FF), coretest.Pixel(next, te.Ime.CaretX+shift.X, moved.Min.Y+12))
		})
	}

	r := gpu.NewRaster(80, 24)
	te := text.NewEditor("", false)
	rect := rasm.Pixels(0, 0, 80, 24)
	rd := rasm.NewRenderer()
	rd.BeginFrame(r, 80, 24)
	PlaceEdit(te, rd, &rect)
	DrawEdit(te, rd, &rect, rasm.DefaultTheme().Text)

	cur := colors.RGBA(rasm.DefaultTheme().Cursor)
	x := rect.Min.X + rasm.Pad()
	px := r.Pixels()[x+rect.Dy()/2*r.Width()]
	require.InDelta(t, cur[2], float64(px&0xFF)/255, 0.02, "the caret paints the cursor color")
}
