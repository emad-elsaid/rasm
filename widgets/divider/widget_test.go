// SPDX-License-Identifier: GPL-3.0-or-later

package divider

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/stretchr/testify/require"
)

func TestDivider_Drag(t *testing.T) {
	var offsets []int

	d := rasm.Init(&Divider{OnDrag: func(dx int) { offsets = append(offsets, dx) }})
	s := coretest.New(d, 10, 100)

	defer s.Close()

	s.Press(5, 30, 0)
	s.Motion(45, 30, 0)
	s.Motion(25, 30, 0)
	s.Key("", "Escape", 0)
	s.Motion(55, 30, 0)
	s.Release(55, 30, 0)
	require.Equal(t, []int{40, 20, 0}, offsets)
}
