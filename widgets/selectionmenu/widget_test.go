// SPDX-License-Identifier: GPL-3.0-or-later

package selectionmenu_test

import (
	"image"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/selectionmenu"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Run("release after toolbar disappears", func(t *testing.T) {
		field := textarea.New("one two", textarea.Opt{})
		s := coretest.New(column.New(column.Opt{Padding: 60}, field), 400, 240)

		defer s.Close()

		s.Ctx.FocusNode(field)
		textarea.SetSelection(field, 0, 3)
		require.True(t, s.Ctx.ShowTouchOverlay())
		s.Frame()
		s.Touch(1, input.TouchDown, 20, 40, 0)
		s.Resize(140, 240)
		s.Frame()
		s.Touch(1, input.TouchUp, 20, 40, 0)
		require.Equal(t, "one two", field.TextValue())
	})

	for _, action := range []string{"Copy", "Cut", "Paste", "Select All"} {
		t.Run(action, func(t *testing.T) {
			field := textarea.New("one two", textarea.Opt{Rows: 3})
			s := coretest.New(column.New(column.Opt{Padding: 60}, field), 400, 240)

			defer s.Close()

			s.Ctx.FocusNode(field)
			textarea.SetSelection(field, 0, 3)
			s.SetClipboard("replacement")

			var target *rasm.Base

			s.Ctx.Trace = &rasm.Trace{Draw: func(n *rasm.Base, _ image.Rectangle) {
				if b := rasm.As[*button.Button](n.ParentWidget()); b != nil && b.DisplayText() == action {
					target = &b.Base
				}
			}}
			require.True(t, s.Ctx.ShowTouchOverlay())
			s.Frame()
			require.NotNil(t, target)

			x, y := float32(target.X+target.W/2), float32(target.Y+target.H/2)
			s.Touch(1, input.TouchDown, x, y, 0)
			s.Frame()
			s.Touch(1, input.TouchUp, x, y, 0)
			require.Same(t, &field.Base, s.Ctx.Focus)

			switch action {
			case "Copy":
				require.Equal(t, "one", s.Clipboard())
				require.Equal(t, "one two", field.TextValue())
			case "Cut":
				require.Equal(t, "one", s.Clipboard())
				require.Equal(t, " two", field.TextValue())
			case "Paste":
				require.Equal(t, "replacement two", field.TextValue())
			case "Select All":
				start, end, ok := textarea.Selection(field)
				require.True(t, ok)
				require.Equal(t, 0, start)
				require.Equal(t, len("one two"), end)

				target = nil

				s.Frame()
				require.NotNil(t, target)
			}
		})
	}
}

func TestSelectionMenu_SetSelected(t *testing.T) {
	field := textarea.New("hello", textarea.Opt{})
	menu := selectionmenu.New(field)
	s := coretest.New(menu, 360, 60)

	defer s.Close()

	s.Frame()
	require.Equal(t, "Cut", rasm.As[*button.Button](s.Ctx.HitAt(4, 10)).DisplayText())
	menu.SetSelected(false)
	s.Frame()
	require.Equal(t, "Paste", rasm.As[*button.Button](s.Ctx.HitAt(4, 10)).DisplayText())
}
