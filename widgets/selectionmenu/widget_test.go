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
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/stretchr/testify/require"
)

func TestSelectionMenu_Init(t *testing.T) {
	t.Run("release after toolbar disappears", func(t *testing.T) {
		field := rasm.Init(&textarea.Textarea{Text: "one two"})
		s := coretest.New(rasm.Init(&column.Column{Padding: 60, Content: []rasm.Widget{field}}), 400, 240)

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
			field := rasm.Init(&textarea.Textarea{Text: "one two", Rows: 3})
			s := coretest.New(rasm.Init(&column.Column{Padding: 60, Content: []rasm.Widget{field}}), 400, 240)

			defer s.Close()

			s.Ctx.FocusNode(field)
			textarea.SetSelection(field, 0, 3)
			s.SetClipboard("replacement")

			var target *rasm.Base

			s.Ctx.Trace = &rasm.Trace{Draw: func(n *rasm.Base, _ image.Rectangle) {
				if b := rasm.As[*button.Button](n.ParentWidget()); b != nil && b.TextValue() == action {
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

func TestSelectionMenu_Layout(t *testing.T) {
	for _, tc := range []struct {
		name        string
		font, scale float32
		height      int
	}{
		{"default", 16, 1, 40},
		{"small font", 8, 1, 40},
		{"large font", 40, 1, 70},
		{"large font and scale", 40, 2, 140},
	} {
		t.Run(tc.name, func(t *testing.T) {
			field := rasm.Init(&textarea.Textarea{})
			menu := rasm.Init(&selectionmenu.SelectionMenu{Editor: field})
			s := coretest.New(menu, 1200, 300)

			defer s.Close()

			s.Ctx.SetFontSize(tc.font)
			s.Ctx.SetScale(tc.scale)
			s.Frame()

			rd := s.Ctx.RD
			width, height := rasm.NaturalAtWidth(menu, rd, 0)
			wantWidth := 0

			for _, caption := range []string{"Cut", "Copy", "Paste", "Select All"} {
				wantWidth += int(text.PlainWidth(rd, caption)+0.5) + int(40*tc.scale)/2
			}

			require.InDelta(t, tc.height, height, 0)
			require.InDelta(t, wantWidth, width, 0)
		})
	}
}

func TestSelectionMenu_SetSelected(t *testing.T) {
	field := rasm.Init(&textarea.Textarea{Text: "hello"})
	menu := rasm.Init(&selectionmenu.SelectionMenu{Editor: field})
	s := coretest.New(menu, 360, 60)

	defer s.Close()

	s.Frame()
	require.Equal(t, "Cut", rasm.As[*button.Button](s.Ctx.HitAt(4, 10)).TextValue())
	menu.SetSelected(false)
	s.Frame()
	require.Equal(t, "Paste", rasm.As[*button.Button](s.Ctx.HitAt(4, 10)).TextValue())
}
