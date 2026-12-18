// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"math"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu/backends/internal/frame"
	"github.com/stretchr/testify/require"
)

func TestClip(t *testing.T) {
	for _, tc := range []struct {
		name string
		box  [4]int
		want scissor
	}{
		{"unclipped", [4]int{}, scissor{0, 0, 80, 60}},
		{"top left", [4]int{-2, -3, 10, 20}, scissor{0, 0, 8, 17}},
		{"bottom right", [4]int{74, 55, math.MaxInt, 10}, scissor{74, 55, 6, 5}},
		{"outside", [4]int{80, 3, 9, 1}, scissor{}},
		{"negative edge", [4]int{-10, 3, 10, 1}, scissor{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := clip(frame.Draw{Scissor: tc.box}, 80, 60)
			require.Equal(t, tc.want, got)
			require.Equal(t, tc.want.Width > 0, ok)
		})
	}
}
