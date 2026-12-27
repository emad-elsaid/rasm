// SPDX-License-Identifier: GPL-3.0-or-later

package breadcrumb

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/stretchr/testify/require"
)

func TestBreadcrumb_Init(t *testing.T) {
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

	current := w.Kids[4]
	s.Click(current.X+2, current.Y+2, 0)
	require.Empty(t, visits)

	s.Resize(60, 90)
	s.Frame()
	require.False(t, w.Kids[0].Visible())
	require.True(t, current.Visible())

	s.Resize(480, 90)
	s.Frame()

	parent := w.Kids[2]
	s.Click(parent.X+2, parent.Y+2, 0)
	s.Frame()
	require.Equal(t, []int{1}, visits)
	require.Len(t, w.Kids, 3)
}
