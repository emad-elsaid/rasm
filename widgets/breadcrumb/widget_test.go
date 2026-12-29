// SPDX-License-Identifier: GPL-3.0-or-later

package breadcrumb

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestBreadcrumb_Init(t *testing.T) {
	t.Run("retained buttons follow navigation state", func(t *testing.T) {
		var visits []int

		w := &Breadcrumb{
			Disabled:   true,
			Path:       []string{"Root", "Leaf"},
			OnNavigate: func(i int) { visits = append(visits, i) },
		}
		s := coretest.New(w, 360, 60)

		defer s.Close()

		home := w.ChildBase(0)

		w.Disabled = false
		w.Redraw()
		s.Frame()
		s.Click(home.Box().X+2, home.Box().Y+2, 0)
		require.Equal(t, []int{0}, visits)

		w.SetEnabled(false)

		panel := &popoverpanel.PopoverPanel{Owner: &w.Base, Body: home}
		s.Ctx.Popups.Open(panel, w, nil)
		require.Same(t, panel, home.ParentWidget())
		w.SetEnabled(true)
		require.True(t, home.Enabled())
		s.Ctx.Popups.CloseAll()
		w.SetPath(w.Path)
		require.Same(t, home, w.ChildBase(0))
	})

	t.Run("redraw updates the path without replacing unchanged buttons", func(t *testing.T) {
		w := &Breadcrumb{Path: []string{"Home", "Work"}}
		s := coretest.New(w, 360, 60)

		defer s.Close()

		s.Frame()

		home := w.Child(0)
		w.Redraw()
		s.Frame()
		require.Same(t, home, w.Child(0))
		require.False(t, rasm.Init(&column.Column{}).Add(home))

		w.Path = []string{"Home", "Work", "Reports"}
		w.Redraw()
		s.Frame()
		require.Equal(t, 5, w.ChildCount())
		require.Nil(t, home.BaseWidget().Parent())

		w.Path[2] = "Notes"

		s.Ctx.Redraw()
		s.Frame()
		require.Equal(t, "Notes", rasm.As[*text.Text](w.Child(4)).String)
	})

	path := []string{"Home", "Work", "Reports"}

	var (
		visits []int
		w      *Breadcrumb
	)

	w = rasm.Init(&Breadcrumb{
		Path: path,
		OnNavigate: func(i int) {
			visits = append(visits, i)
			w.SetPath(path[:i+1])
		},
	})

	s := coretest.New(w, 480, 90)

	defer s.Close()

	s.Frame()

	current := w.ChildBase(4)
	s.Click(current.Box().X+2, current.Box().Y+2, 0)
	require.Empty(t, visits)

	s.Resize(60, 90)
	s.Frame()
	require.False(t, w.ChildBase(0).Visible())
	require.True(t, current.Visible())

	s.Resize(480, 90)
	s.Frame()

	parent := w.ChildBase(2)
	s.Click(parent.Box().X+2, parent.Box().Y+2, 0)
	s.Frame()
	require.Equal(t, []int{1}, visits)
	require.Equal(t, 3, w.ChildCount())
}
