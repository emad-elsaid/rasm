// SPDX-License-Identifier: GPL-3.0-or-later

package selectionhandles_test

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/selectionhandles"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestSelectionHandles_Hit(t *testing.T) {
	t.Run("blurred editor receives touch at former handle", func(t *testing.T) {
		field := rasm.Init(&textarea.Textarea{Text: "one two"})
		handles := rasm.Init(&selectionhandles.SelectionHandles{Owner: field})
		root := rasm.Init(&frame.Frame{Content: []rasm.Widget{field, handles}})

		for _, child := range []rasm.Widget{field, handles} {
			root.SetChildLayout(child, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})
		}

		s := coretest.New(root, 400, 200)
		defer s.Close()

		s.Ctx.FocusNode(field)
		s.Key("", "A", input.Ctrl)
		s.Frame()

		c := field.Ime()
		x, y := c.CaretX+9, c.CaretY+c.CaretH+9
		require.Same(t, &handles.Base, s.Ctx.HitAt(x, y))

		s.Ctx.FocusNode(nil)
		require.False(t, c.CaretValid)
		require.False(t, c.CandValid)
		require.Empty(t, c.Anchor)
		s.Ctx.Layout()
		require.Same(t, &field.Base, s.Ctx.HitAt(x, y))

		s.Touch(1, input.TouchDown, float32(x), float32(y), 0)
		s.Touch(1, input.TouchUp, float32(x), float32(y), 0)
		require.Same(t, &field.Base, s.Ctx.Focus)
		s.Frame()
		require.True(t, c.CaretValid)
	})

	t.Run("handles above editor in the same frame", func(t *testing.T) {
		field := rasm.Init(&textarea.Textarea{Text: "word"})
		cover := rasm.Init(&button.Button{})
		handles := rasm.Init(&selectionhandles.SelectionHandles{Owner: field})
		root := rasm.Init(&frame.Frame{Content: []rasm.Widget{field, cover, handles}})

		for _, child := range []rasm.Widget{field, cover, handles} {
			root.SetChildLayout(child, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})
		}

		s := coretest.New(root, 400, 200)
		defer s.Close()

		field.Ime().SetCaret(120, 80, 1, 20)
		require.Same(t, &cover.Base, s.Ctx.HitAt(120, 109))
		cover.SetVisible(false)
		require.Same(t, &handles.Base, s.Ctx.HitAt(120, 109))
	})

	field := rasm.Init(&textarea.Textarea{Text: "word"})
	field.Ime().SetCaret(120, 80, 1, 20)
	field.Ime().SetAnchor(rasm.Pixels(80, 80, 1, 20))

	w := rasm.Init(&selectionhandles.SelectionHandles{Owner: field})
	s := coretest.New(w, 400, 200)

	defer s.Close()

	s.Frame()
	require.Same(t, &w.Base, s.Ctx.HitAt(129, 109))
	require.Same(t, &w.Base, s.Ctx.HitAt(71, 109))
	require.Nil(t, s.Ctx.HitAt(350, 180))
}

func TestSelectionHandles_PlaceIMEControls(t *testing.T) {
	t.Run("owner and handles move together during paint", func(t *testing.T) {
		field := rasm.Init(&textarea.Textarea{Text: "one two", Rows: 4})
		handles := rasm.Init(&selectionhandles.SelectionHandles{Owner: field})
		row := rasm.Init(&frame.Frame{Content: []rasm.Widget{field, handles}})
		row.SetChildLayout(field, frame.Item{Manager: frame.GeomPack})
		row.SetChildLayout(handles, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})

		s := coretest.New(row, 400, 300)

		defer s.Close()

		s.Ctx.FocusNode(field)
		s.Key("", "A", input.Ctrl)

		initial := s.Frame()
		c := *field.Ime()
		x, y := c.CaretX+9, c.CaretY+c.CaretH+9
		before := coretest.Pixel(initial, x, y)
		require.Same(t, &handles.Base, s.Ctx.HitAt(x, y))

		const dx, dy = 40, 50

		rd := s.Ctx.RD
		moved := coretest.Frame(rd, 400, 300)

		row.ShiftTree(dx, dy)
		rasm.DrawTree(row, rd)
		row.ShiftTree(-dx, -dy)

		require.Equal(t, c, *field.Ime())
		require.Same(t, &handles.Base, s.Ctx.HitAt(x, y))
		require.Equal(t, before, coretest.Pixel(moved, x+dx, y+dy))
		require.NotEqual(t, before, coretest.Pixel(moved, x, y))
	})

	t.Run("mounted selection changes without relayout", func(t *testing.T) {
		field := rasm.Init(&textarea.Textarea{Text: "first line\nsecond line\nthird line", Rows: 8})
		handles := rasm.Init(&selectionhandles.SelectionHandles{Owner: field})
		root := rasm.Init(&frame.Frame{Content: []rasm.Widget{field, handles}})

		for _, child := range []rasm.Widget{field, handles} {
			root.SetChildLayout(child, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})
		}

		s := coretest.New(root, 400, 300)
		defer s.Close()

		s.Ctx.FocusNode(field)
		s.Key("", "A", input.Ctrl)
		s.Frame()

		menu := rasm.BaseOf(handles.Child(0))
		oldY := menu.Y

		require.True(t, menu.Visible())
		s.Key("", "Home", input.Ctrl)
		s.Key("", "End", input.Shift)
		require.False(t, s.Ctx.LayoutDirty)
		s.Ctx.Layout()
		require.NotEqual(t, oldY, menu.Y)

		cut := rasm.BaseOf(handles.Child(0).Child(0))
		require.Same(t, cut, s.Ctx.HitAt(cut.X+cut.W/2, cut.Y+cut.H/2))
	})

	t.Run("detached owner geometry changes without relayout", func(t *testing.T) {
		field := rasm.Init(&textarea.Textarea{Text: "word"})
		field.Ime().SetCaret(120, 80, 1, 20)
		field.Ime().SetAnchor(rasm.Pixels(80, 80, 1, 20))

		handles := rasm.Init(&selectionhandles.SelectionHandles{Owner: field})
		root := rasm.Init(&frame.Frame{Content: []rasm.Widget{handles}})
		root.SetChildLayout(handles, frame.Item{Manager: frame.GeomPlace, Width: 460, Height: 85})

		s := coretest.New(root, 600, 300)

		defer s.Close()

		s.Ctx.Layout()
		require.NotNil(t, s.Ctx.HitAt(20, 40))

		menu := rasm.BaseOf(handles.Child(0))
		oldX := menu.X

		require.True(t, menu.Visible())

		r := s.Frame()
		oldHandle := r.Pixels()[109*600+129]

		field.Ime().SetCaret(500, 80, 1, 20)
		field.Ime().SetAnchor(rasm.Pixels(450, 80, 1, 20))

		regions, err := s.Ctx.Render(r, 600, 300, false)
		require.NoError(t, err)
		require.Positive(t, regions)
		require.True(t, slices.Equal(r.Pixels(), s.Frame().Pixels()))
		require.NotEqual(t, oldHandle, r.Pixels()[109*600+129])
		require.Equal(t, oldHandle, r.Pixels()[109*600+509])
		require.Greater(t, menu.X, oldX)

		cut := rasm.BaseOf(handles.Child(0).Child(0))
		require.Same(t, cut, s.Ctx.HitAt(cut.X+cut.W/2, cut.Y+cut.H/2))
		require.Nil(t, s.Ctx.HitAt(20, 40))

		field.Ime().SetAnchor(image.Rectangle{})

		regions, err = s.Ctx.Render(r, 600, 300, false)
		require.NoError(t, err)
		require.Positive(t, regions)
		require.True(t, slices.Equal(r.Pixels(), s.Frame().Pixels()))

		handles.SetEnabled(false)
		handles.SetEnabled(true)
		field.Ime().SetCaret(120, 80, 1, 20)
		field.Ime().SetAnchor(rasm.Pixels(80, 80, 1, 20))
		require.False(t, s.Ctx.LayoutDirty)
		s.Ctx.Layout()
		require.Same(t, cut, s.Ctx.HitAt(20, 40))
	})

	for _, name := range []string{"textfield", "textarea"} {
		for frames, phase := range []string{"before paint", "after one frame"} {
			t.Run(name+"/cut "+phase, func(t *testing.T) {
				var field interface {
					rasm.Widget
					TextValue() string
				} = &textfield.TextField{Text: "one two", Live: true}

				if name == "textarea" {
					field = &textarea.Textarea{Text: "one two", Rows: 2}
				}

				s := coretest.New(rasm.Init(&column.Column{Padding: 70, Content: []rasm.Widget{field}}), 400, 260)

				defer s.Close()

				s.Ctx.FocusNode(field)
				s.Key("", "A", input.Ctrl)
				require.True(t, s.Ctx.ShowTouchOverlay())
				require.True(t, s.Ctx.Layers.SetPosition(s.Ctx.TouchLayer(), rasm.BeforeRoot))
				s.Ctx.Layout()

				for range frames {
					s.Frame()
				}

				s.Touch(1, input.TouchDown, 20, 40, 0)
				s.Touch(1, input.TouchUp, 20, 40, 0)
				require.Equal(t, "one two", s.Clipboard())
				require.Empty(t, field.TextValue())
			})
		}
	}
}

func TestSelectionHandles_Release(t *testing.T) {
	t.Run("long press menu fits and recovers", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{Text: "one two", Live: true})
		s := coretest.New(rasm.Init(&column.Column{Padding: 70, Content: []rasm.Widget{field}}), 256, 192)

		defer s.Close()

		s.Frame()
		s.Touch(1, input.TouchDown, 85, 80, 0)
		s.Advance(600 * time.Millisecond)
		s.Touch(1, input.TouchUp, 85, 80, 0)
		s.Frame()
		require.True(t, field.HasSelection())

		menu := s.Ctx.TouchLayer().ChildBase(0)
		require.True(t, menu.Visible())
		s.Resize(150, 192)
		s.Frame()
		require.False(t, menu.Visible())

		s.Resize(256, 192)
		s.Frame()
		require.True(t, menu.Visible())
		require.GreaterOrEqual(t, menu.X, 0)
		require.LessOrEqual(t, menu.X+menu.W, 256)

		for i := range menu.ChildCount() {
			b := menu.ChildBase(i)
			require.GreaterOrEqual(t, b.W, 40)
			require.LessOrEqual(t, b.X+b.W, 256)
		}

		copyButton := menu.ChildBase(1)
		x, y := float32(copyButton.X+copyButton.W/2), float32(copyButton.Y+copyButton.H/2)
		require.Same(t, copyButton, rasm.Hit(s.Ctx.TouchLayer(), int(x), int(y)))
		s.Touch(2, input.TouchDown, x, y, 0)
		s.Touch(2, input.TouchUp, x, y, 0)
		require.Equal(t, "one", s.Clipboard())
		require.Same(t, &field.Base, s.Ctx.Focus)
	})

	for _, tc := range []struct {
		name                string
		mask, frame, unmask bool
	}{
		{name: "uninterrupted cut"},
		{name: "stay masked", mask: true},
		{name: "unmask after frame", mask: true, frame: true, unmask: true},
		{name: "unmask before frame", mask: true, unmask: true},
	} {
		t.Run("masking during a cut/"+tc.name, func(t *testing.T) {
			field := rasm.Init(&textfield.TextField{Text: "one two", Live: true})
			s := coretest.New(rasm.Init(&column.Column{Padding: 70, Content: []rasm.Widget{field}}), 400, 260)

			defer s.Close()

			s.Ctx.FocusNode(field)
			require.True(t, s.Ctx.ShowTouchOverlay())
			s.Frame()
			s.Touch(1, input.TouchDown, 20, 40, 0)

			if tc.mask {
				field.SetMask("•")
			}

			if tc.frame {
				s.Frame()
			}

			if tc.unmask {
				field.SetMask("")
				s.Frame()
			}

			s.Touch(1, input.TouchUp, 20, 40, 0)
			require.Same(t, &field.Base, s.Ctx.Focus)

			if tc.mask {
				require.Empty(t, s.Clipboard())
				require.Equal(t, "one two", field.Text)
			} else {
				require.Equal(t, "one two", s.Clipboard())
				require.Empty(t, field.Text)
			}
		})
	}

	for _, phase := range []int{input.TouchUp, input.TouchCancel} {
		t.Run(map[int]string{input.TouchUp: "release outside", input.TouchCancel: "cancel"}[phase], func(t *testing.T) {
			field := rasm.Init(&textfield.TextField{Text: "one two", Live: true})
			s := coretest.New(rasm.Init(&column.Column{Padding: 70, Content: []rasm.Widget{field}}), 400, 260)

			defer s.Close()

			s.Frame()
			s.Touch(1, input.TouchDown, 85, 80, 0)
			s.Advance(600 * time.Millisecond)
			s.Touch(1, input.TouchUp, 85, 80, 0)
			s.Frame()
			require.True(t, field.HasSelection())

			s.Touch(2, input.TouchDown, 20, 40, 0)
			s.Touch(2, phase, 350, 40, 0)
			require.Equal(t, "one two", field.Text)
			require.Same(t, &field.Base, s.Ctx.Focus)
		})
	}
}
