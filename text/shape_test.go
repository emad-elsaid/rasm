// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParagraph_ClusterFace(t *testing.T) {
	line := fontsIn(t.TempDir()).Layout("", 0, 32, "1\u064e")
	require.Len(t, line.layout, 2)
	require.Same(t, line.layout[0].face, line.layout[1].face)

	for _, g := range line.layout {
		require.NotZero(t, g.shape.id)
	}
}

func TestVisualRuns(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		flags      int
		order      []int
	}{
		{"numeric punctuation", "(א) 1*2", FontLTR, []int{0, 1, 2, 3, 6, 5, 4}},
		{"nested isolate", "a(b\u2067אf\u2069ד)ו", FontRTL, []int{9, 8, 7, 6, 5, 4, 3, 2, 1, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var order []int

			for _, run := range visualRuns([]rune(tc.text), tc.flags) {
				for i := run.Start; i < run.End; i++ {
					at := i
					if !run.IsLeftToRight() {
						at = run.End - 1 - (i - run.Start)
					}

					order = append(order, at)
				}
			}

			require.Equal(t, tc.order, order)
		})
	}
}
