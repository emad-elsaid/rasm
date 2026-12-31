// SPDX-License-Identifier: GPL-3.0-or-later

package selectionhandles_test

import (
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
	t.Run("standalone menu is placed before paint", func(t *testing.T) {
		field := rasm.Init(&textarea.Textarea{Text: "word"})
		field.Ime().SetCaret(120, 80, 1, 20)
		field.Ime().SetAnchor(rasm.Pixels(80, 80, 1, 20))

		w := rasm.Init(&selectionhandles.SelectionHandles{Owner: field})
		s := coretest.New(w, 400, 200)

		defer s.Close()

		s.Ctx.Layout()
		require.NotNil(t, s.Ctx.HitAt(20, 40))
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

func TestSelectionHandles_Placed(t *testing.T) {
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
