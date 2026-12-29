// SPDX-License-Identifier: GPL-3.0-or-later

package disclosure

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestDisclosure_Init(t *testing.T) {
	t.Run("heading controls body and reports only user changes", func(t *testing.T) {
		var changes []bool

		body := rasm.Init(&text.Text{String: "details"})
		w := rasm.Init(&Disclosure{
			Title:     text.Text{String: "More"},
			Collapsed: true,
			OnToggle:  func(open bool) { changes = append(changes, open) },
			Content:   []rasm.Widget{body},
		})
		s := coretest.New(w, 200, 90)

		defer s.Close()

		closed := s.Frame().Pixels()

		require.Equal(t, "More", w.TextValue())
		require.False(t, w.Body.Visible())
		s.Click(10, 10, 0)
		require.NotEqual(t, closed, s.Frame().Pixels())
		require.True(t, w.Body.Visible())
		require.Equal(t, []bool{true}, changes)
		require.GreaterOrEqual(t, body.Box().Y, rasm.RendererOf(w).Unit())
		s.Click(10, body.Box().Y+2, 0)
		require.False(t, w.IsCollapsed())

		s.Motion(10, 10, 0)
		s.Key("", "Left", 0)
		require.True(t, w.IsCollapsed())
		w.A11yDo(0, a11y.Collapse)
		require.True(t, w.IsCollapsed())
		w.SetCollapsed(false)
		require.True(t, w.Body.Visible())
		require.Equal(t, []bool{true, false}, changes)
	})
}

func TestDisclosure_Layout(t *testing.T) {
	w := rasm.Init(&Disclosure{Title: text.Text{String: "More"}})
	rd := rasm.NewRenderer()
	coretest.Frame(rd, 240, 120)

	for _, collapsed := range []bool{false, true} {
		w.SetCollapsed(collapsed)
		rasm.Layout(w, rd, rasm.Tight(200, 90)).At(rd, 10, 5)

		u := rd.LayoutUnit()
		require.Equal(t, rasm.R(10+u, 5, 200-u, u), w.Title.Box().LayoutRect)
	}
}

func TestDisclosure_Key(t *testing.T) {
	body := rasm.Init(&text.Text{String: "details"})
	w := rasm.Init(&Disclosure{Title: text.Text{String: "More"}, Content: []rasm.Widget{body}})
	s := coretest.New(w, 200, 90)

	defer s.Close()

	s.Frame()
	s.Motion(body.Box().X+5, body.Box().Y+5, 0)
	s.Key("", "Left", 0)
	require.False(t, w.IsCollapsed())
	s.Motion(w.Box().X+5, w.Box().Y+5, 0)
	s.Key("", "Left", 0)
	require.True(t, w.IsCollapsed())
}
