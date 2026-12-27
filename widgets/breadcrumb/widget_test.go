// SPDX-License-Identifier: GPL-3.0-or-later

package breadcrumb

import (
	"testing"

	"github.com/emad-elsaid/rasm/coretest"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	path := []string{"Home", "Work", "Reports"}

	var (
		visits []int
		w      *Breadcrumb
	)

	w = New(path, Opt{OnNavigate: func(i int) {
		visits = append(visits, i)
		w.SetPath(path[:i+1])
	}})

	s := coretest.New(w, 480, 90)

	defer s.Close()

	s.Frame()

	current := w.ChildBase(4)
	s.Click(current.X+2, current.Y+2, 0)
	require.Empty(t, visits)

	s.Resize(60, 90)
	s.Frame()
	require.False(t, w.ChildBase(0).Visible())
	require.True(t, current.Visible())

	s.Resize(480, 90)
	s.Frame()

	parent := w.ChildBase(2)
	s.Click(parent.X+2, parent.Y+2, 0)
	s.Frame()
	require.Equal(t, []int{1}, visits)
	require.Equal(t, 3, w.ChildCount())
}
