// SPDX-License-Identifier: GPL-3.0-or-later

package reorderable

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestReorderable_Release(t *testing.T) {
	for _, action := range []string{"drop", "cancel", "outside"} {
		t.Run(action, func(t *testing.T) {
			var moves [][2]int
			first := checkbox.New("Bevel", true, checkbox.Opt{})
			last := label.New("Smooth", label.Opt{})
			w := New(
				Opt{OnMove: func(from, to int) { moves = append(moves, [2]int{from, to}) }},
				first,
				label.New("Mirror", label.Opt{}),
				last,
			)
			s := coretest.New(w, 320, 180)
			defer s.Close()
			s.Frame()
			x, y := first.X/2, last.Y+last.H/2
			s.Press(x, first.Y+first.H/2, 0)
			s.Motion(x, y, 0)
			s.Frame()
			require.Same(t, &first.Base, w.Kids[0])
			require.Empty(t, moves)

			switch action {
			case "cancel":
				s.Cancel(0)
			case "outside":
				s.Release(-1, y, 0)
			case "drop":
				s.Release(x, y, 0)
				s.Frame()
				require.Same(t, &first.Base, w.Kids[2])
				require.Greater(t, first.Y, last.Y)
				require.Equal(t, [][2]int{{0, 2}}, moves)
				s.Click(first.X+5, first.Y+first.H/2, 0)
				require.Zero(t, first.Value)
				w.Move(2, 0)
				require.Equal(t, [][2]int{{0, 2}, {2, 0}}, moves)

				return
			}
			require.Empty(t, moves)
			require.Same(t, &first.Base, w.Kids[0])
		})
	}
}
