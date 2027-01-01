// SPDX-License-Identifier: GPL-3.0-or-later
package rasm_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/selectionhandles"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

type imeTouchField struct {
	textfield.TextField

	layer *frameProbe
}

func TestIME_Event(t *testing.T) {
	t.Run("masked edit scrolls after caret moves without layout", func(t *testing.T) {
		field := &textfield.TextField{Text: "abcdefghijklmnopqrstuvwxyz"}
		field.SetMask("*")

		s := coretest.New(field, 80, 24)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(field)
		s.Key("", "Home", 0)
		s.Frame()
		require.Zero(t, field.Edit.Scroll)

		s.Key("", "End", 0)
		require.False(t, s.Ctx.LayoutDirty)
		s.Frame()
		require.Positive(t, field.Edit.Scroll)
	})

	t.Run("composition refreshes placement without layout", func(t *testing.T) {
		field := &textfield.TextField{Text: "abc"}

		field.FontScale = 1.7

		s := coretest.New(field, 320, 160)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(field)
		s.Frame()

		before := field.Edit.Ime.CaretX

		s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "hello", CursorPos: 5})
		require.False(t, s.Ctx.LayoutDirty)
		s.Ctx.Layout()
		require.Greater(t, field.Edit.Ime.CaretX, before)
	})

	for _, mode := range []string{"direct", "composing", "replacement"} {
		t.Run("platform result dismisses original touch controls/"+mode, func(t *testing.T) {
			original := newFrameProbe()
			field := &imeTouchField{layer: original, Live: true}

			field.OnChange = func(string) {
				require.Zero(t, original.frees)

				if mode == "replacement" {
					field.layer = newFrameProbe()
					require.True(t, field.Ctx().ShowTouchOverlay())
				}
			}

			s := coretest.New(field, 320, 160)

			defer s.Close()

			s.Frame()
			s.Ctx.FocusNode(field)
			require.True(t, s.Ctx.ShowTouchOverlay())

			if mode != "direct" {
				s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
			}

			s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Result: "文"})
			require.Equal(t, 1, original.frees)
			require.Same(t, &field.Base, s.Focus())
			require.Equal(t, "文", field.Text)

			if mode == "replacement" {
				require.Same(t, &field.Base, field.layer.Parent())
			}
		})
	}

	for _, popup := range []string{"explicit", "context", "palette"} {
		t.Run("composition with "+popup, func(t *testing.T) {
			field := rasm.Init(&textfield.TextField{Text: "draft"})
			s := coretest.New(field, 480, 320)

			defer s.Close()

			s.Ctx.FocusNode(field)

			switch popup {
			case "explicit":
				m := rasm.Init(&menu.Menu{})

				m.Placement().CaptureKeys = true
				s.Ctx.Popups.Open(m, field, nil)
			case "context":
				menu.Bind(s.Ctx)
				s.Ctx.ContextMenu(10, 10, 0)
			case "palette":
				menu.OpenPalette(s.Ctx, []menu.Item{{Text: "Open"}}, nil)
			}

			s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)

			if popup == "explicit" {
				s.Key("", "Escape", 0)
			}

			require.Equal(t, 1, s.Ctx.Popups.Len())
			s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Result: "界", Composite: "面"})
			s.Ctx.EndEdit(true)
			require.Equal(t, "界面", field.Text)
		})
	}

	t.Run("ImeTextFieldComposition", func(t *testing.T) {
		ctx, n, r := imeRig(t, rasm.Init(&textfield.TextField{Text: "abc"}))
		ctx.FocusNode(n)
		require.Same(t, &n.Base, ctx.Focus)

		te := n.Edit
		require.NotNil(t, te)

		te.Anchor = -1 // no selection: the composition inserts at the caret
		te.Caret = len(te.Text)

		requireInitialImeState(t, ctx, n)

		require.Equal(t, 1, ctx.IME.Event(rasm.ImeCompositionStart, nil))
		require.True(t, ctx.IME.Composing())
		require.Empty(t, te.Ime.Text)

		comp := &rasm.ImeEvent{Composite: "にほ", CursorPos: 6, SelStart: 0, SelEnd: 6}
		require.Equal(t, 1, ctx.IME.Event(rasm.ImeComposition, comp))
		require.Equal(t, "にほ", te.Ime.Text)
		require.Equal(t, 6, te.Ime.Cursor)
		require.Equal(t, 0, te.Ime.SelStart)
		require.Equal(t, 6, te.Ime.SelEnd)

		// Placement records the composition width and the candidate window.
		_, drawErr := ctx.Render(r, 300, 200, true)
		require.NoError(t, drawErr)
		require.True(t, te.Ime.CandValid)
		require.True(t, te.Ime.CaretValid)

		st, changed := ctx.IME.State()

		require.True(t, changed)
		require.Greater(t, st.X, n.X)
		require.Greater(t, st.CaretX, n.X)
		require.Positive(t, st.CaretW)
		require.Positive(t, st.CaretH)

		// typed text and Escape belong to the IME
		require.Equal(t, 1, ctx.Key("x", "", 0))
		require.Equal(t, "abc", te.Text)
		require.Equal(t, 1, ctx.Key("", "Escape", 0))
		require.NotNil(t, ctx.Focus)

		// a committed result goes in through the node's key path
		require.Equal(t, 1, ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{
			Result: "日本", CursorPos: -1, SelStart: -1, SelEnd: -1,
		}))
		require.Equal(t, "abc日本", te.Text)
		require.True(t, ctx.IME.Composing(), "the composition resumes for the rest")

		require.Equal(t, 1, ctx.IME.Event(rasm.ImeCompositionEnd, nil))
		require.False(t, ctx.IME.Composing())
		require.Empty(t, te.Ime.Text)
	})

	t.Run("ImeStartReplacesSelection", func(t *testing.T) {
		ctx, n, _ := imeRig(t, rasm.Init(&textfield.TextField{Text: "abc"}))
		ctx.FocusNode(n)

		n.Edit.Anchor, n.Edit.Caret = 0, 3

		require.Equal(t, 1, ctx.IME.Event(rasm.ImeCompositionStart, nil))
		require.Empty(t, n.Edit.Text)
	})

	t.Run("ImeRejectsNumberAndMasked", func(t *testing.T) {
		ctx, num, _ := imeRig(t, rasm.Init(&number.Number{Value: 1}))
		num.Activate()
		require.Equal(t, 0, ctx.IME.Event(rasm.ImeCompositionStart, nil))

		st, changed := ctx.IME.State()
		require.False(t, changed)
		require.Equal(t, 0, st.Enabled)

		ctx, n, _ := imeRig(t, rasm.Init(&textfield.TextField{Text: "secret"}))
		n.SetMask("*")
		ctx.FocusNode(n)
		require.NotNil(t, n.Edit)
		require.Equal(t, 0, ctx.IME.Event(rasm.ImeCompositionStart, nil))
		require.False(t, ctx.IME.Composing())
	})
}

func TestIME_Place(t *testing.T) {
	field := rasm.Init(&textfield.TextField{Text: "one two"})
	field.Activate()

	handles := rasm.Init(&selectionhandles.SelectionHandles{Owner: field})
	root := rasm.Init(&frame.Frame{Content: []rasm.Widget{handles, field}})
	root.SetChildLayout(handles, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})
	root.SetChildLayout(field, frame.Item{Manager: frame.GeomPlace, Y: 80, Width: 300, Height: 24})

	s := coretest.New(root, 400, 240)
	defer s.Close()

	s.Frame()

	control := rasm.BaseOf(handles.Child(0))

	require.Nil(t, s.Focus())
	require.False(t, s.Ctx.IME.TextFocus())
	require.True(t, control.Visible())

	s.Motion(20, 90, 0)
	s.Key("", "Home", 0)
	s.Ctx.Layout()
	require.False(t, control.Visible())

	root.Remove(handles)
	require.True(t, root.AddAt(handles, 0))
	root.SetChildLayout(handles, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})
	s.Ctx.Layout()
	require.False(t, control.Visible())

	s.Key("", "A", input.Ctrl)
	s.Ctx.Layout()
	require.True(t, control.Visible())
	require.Nil(t, s.Focus())
	require.False(t, s.Ctx.IME.TextFocus())
}

func TestIME_State(t *testing.T) {
	t.Run("ImeStateReportsCaretRectChanges", func(t *testing.T) {
		ctx, n, _ := imeRig(t, rasm.Init(&textfield.TextField{Text: "abc"}))
		ctx.FocusNode(n)

		te := n.Edit
		st, changed := ctx.IME.State()
		require.True(t, changed)

		te.Ime.CaretValid = true
		te.Ime.CaretX = st.CaretX + 7
		te.Ime.CaretY = st.CaretY
		te.Ime.CaretW = st.CaretW
		te.Ime.CaretH = st.CaretH
		_, changed = ctx.IME.State()
		require.True(t, changed, "a caret rectangle move is a change")

		_, changed = ctx.IME.State()
		require.False(t, changed, "the new rectangle is now current")
	})

	t.Run("ImeRestartOnAnotherField", func(t *testing.T) {
		ctx, a, _ := imeRig(t, rasm.Init(&textfield.TextField{Text: "a"}))
		b := rasm.Init(&textfield.TextField{})

		b.Text = "b"
		rasm.As[*column.Column](ctx.Root()).Add(b)
		ctx.Configure(300, 200)

		ctx.FocusNode(a)

		st, changed := ctx.IME.State()
		require.True(t, changed)
		require.Equal(t, 1, st.Restart)
		ctx.FocusNode(b)

		st, changed = ctx.IME.State()
		require.True(t, changed)
		require.Equal(t, 1, st.Restart)
	})
}

func TestIME_Commit(t *testing.T) {
	t.Run("standalone commit preserves replacement touch controls", func(t *testing.T) {
		original := newFrameProbe()
		field := &imeTouchField{layer: original, Live: true}

		field.OnChange = func(string) {
			field.layer = newFrameProbe()
			require.True(t, field.Ctx().ShowTouchOverlay())
		}

		s := coretest.New(field, 320, 160)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(field)
		require.True(t, s.Ctx.ShowTouchOverlay())
		s.Ctx.IME.Commit()
		require.Zero(t, original.frees)
		s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
		s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "文"})
		s.Ctx.IME.Commit()

		require.Equal(t, "文", field.Text)
		require.Equal(t, 1, original.frees)
		require.Same(t, &field.Base, field.layer.Parent())
	})

	t.Run("standalone commit releases touch capture without ending the edit", func(t *testing.T) {
		field := &textfield.TextField{Text: "one two"}
		s := coretest.New(&column.Column{Padding: 70, Content: []rasm.Widget{field}}, 400, 300)

		defer s.Close()

		s.Ctx.FocusNode(field)
		require.True(t, s.Ctx.ShowTouchOverlay())
		s.Frame()

		x, y := float32(20), float32(field.Y-30)
		s.Touch(1, input.TouchDown, x, y, 0)

		hit := s.Ctx.Grab
		require.True(t, hit.IsWithin(&field.Base))
		s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
		s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "文"})
		s.Ctx.IME.Commit()

		require.False(t, s.Ctx.IME.Composing())
		require.Same(t, &field.Base, s.Focus())
		require.Equal(t, "one two", field.Text)
		require.Equal(t, "文", field.Edit.Text)
		require.Nil(t, hit.Ctx())
		require.Nil(t, s.Ctx.Grab)
		s.Touch(1, input.TouchUp, x, y, 0)
		require.Empty(t, s.Clipboard())
	})

	ctx, n, _ := imeRig(t, rasm.Init(&textfield.TextField{Text: "abc"}))
	ctx.FocusNode(n)

	n.Edit.Anchor = -1
	n.Edit.Caret = 3

	ctx.IME.Event(rasm.ImeCompositionStart, nil)
	ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "あ", CursorPos: 3, SelStart: -1, SelEnd: -1})
	ctx.FocusNode(nil) // end edit: the composite is inserted

	require.Nil(t, ctx.Focus)
	require.Nil(t, n.Edit)
	require.Equal(t, "abcあ", n.Text)
}

func TestIME_DeleteSurrounding(t *testing.T) {
	t.Run("focus changes during live deletion", func(t *testing.T) {
		next := rasm.Init(&textfield.TextField{Text: "safe"})
		ctx, field, _ := imeRig(
			t,
			rasm.Init(&textfield.TextField{Text: "abc", Live: true, OnChange: func(string) { next.Activate() }}),
		)
		rasm.As[*column.Column](ctx.Root()).Add(next)
		ctx.FocusNode(field)
		require.True(t, ctx.IME.DeleteSurrounding(2, 0))
		require.Equal(t, "a", field.Text)
		require.Same(t, &next.Base, ctx.Focus)
		require.Equal(t, "safe", next.Edit.Text)
	})

	for _, cluster := range []string{"e\u0301", "🇯🇵", "👩‍💻"} {
		t.Run(cluster, func(t *testing.T) {
			value := "a" + cluster + "b"
			ctx, n, _ := imeRig(t, rasm.Init(&textfield.TextField{Text: value}))
			ctx.FocusNode(n)

			n.Edit.Caret = 1 + len(cluster)
			require.False(t, ctx.IME.DeleteSurrounding(len(cluster)-1, 0))
			require.Equal(t, value, n.Edit.Text)
			require.True(t, ctx.IME.DeleteSurrounding(len(cluster), 0))
			require.Equal(t, "ab", n.Edit.Text)
			ctx.Key("", "z", input.Ctrl)
			require.Equal(t, value, n.Edit.Text)

			n.Edit.Caret = 1

			require.True(t, ctx.IME.DeleteSurrounding(0, len(cluster)))
			require.Equal(t, "ab", n.Edit.Text)
		})
	}

	t.Run("ImeDeleteSurroundingTextField", func(t *testing.T) {
		ctx, n, _ := imeRig(t, rasm.Init(&textfield.TextField{Text: "abcdef"}))
		ctx.FocusNode(n)

		n.Edit.Anchor = -1
		n.Edit.Caret = 4

		require.True(t, ctx.IME.TextFocus())
		require.True(t, ctx.IME.DeleteSurrounding(2, 1))
		require.Equal(t, "abf", n.Edit.Text, "two bytes before, one after")
		require.Equal(t, 2, n.Edit.Caret)
		ctx.Key("", "z", input.Ctrl)
		require.Equal(t, "abcdef", n.Edit.Text)

		// the window is clamped to rune starts: no half rune is deleted
		ctx, n, _ = imeRig(t, rasm.Init(&textfield.TextField{Text: "aあい"}))
		ctx.FocusNode(n)

		n.Edit.Anchor = -1
		n.Edit.Caret = len(n.Edit.Text)

		require.True(t, ctx.IME.DeleteSurrounding(4, 0))
		require.Equal(t, "aあ", n.Edit.Text, "4 bytes cut one rune, not one and a half")

		require.False(t, ctx.IME.DeleteSurrounding(0, 0))
	})

	t.Run("ImeDeleteSurroundingIgnoresSelection", func(t *testing.T) {
		ctx, n, _ := imeRig(t, rasm.Init(&textfield.TextField{Text: "abcdef"}))
		ctx.FocusNode(n)

		n.Edit.Caret = 3
		n.Edit.Anchor = 1 // selects "bc"; the range must still be the two before/one after

		require.True(t, ctx.IME.DeleteSurrounding(2, 1))
		require.Equal(t, "aef", n.Edit.Text)
		require.Equal(t, 1, n.Edit.Caret)
		require.Equal(t, -1, n.Edit.Anchor)
	})
}

func TestIME_TextFocus(t *testing.T) {
	ctx, num, _ := imeRig(t, rasm.Init(&number.Number{Value: 1}))
	num.Activate()
	require.False(t, ctx.IME.TextFocus())
}

func imeRig[T rasm.Widget](t *testing.T, n T) (*rasm.Context, T, *gpu.Raster) {
	t.Helper()

	r := gpu.NewRaster(300, 200)

	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)

	root.X, root.Y, root.W, root.H = 0, 0, 300, 200

	root.Add(n)
	ctx.Configure(300, 200)
	t.Cleanup(n.BaseWidget().Free)

	return ctx, n, r
}

func requireInitialImeState(t *testing.T, ctx *rasm.Context, n *textfield.TextField) {
	t.Helper()

	st, changed := ctx.IME.State()
	require.True(t, changed)
	require.Equal(t, 1, st.Enabled)
	require.Equal(t, 1, st.Restart)
	require.Equal(t, n.X, st.X)
	require.Equal(t, n.Y+n.H+1, st.Y)

	st, changed = ctx.IME.State()

	require.False(t, changed, "nothing changed")
	require.Equal(t, 0, st.Restart)
}

func (f *imeTouchField) Init() {
	f.InitFor(f)
}

func (f *imeTouchField) TouchOverlay() rasm.Widget {
	return f.layer
}
