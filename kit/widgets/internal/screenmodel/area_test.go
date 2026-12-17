// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestAreaEventReachesScreenThenArea(t *testing.T) {
	kit.SetScale(1)
	screen := testScreen().BaseWidget()
	area := testArea("Viewport").BaseWidget()
	screen.Add(area)
	ctx := kit.NewContext(screen)
	var order []string
	screen.On = func(kit.Event) { order = append(order, "screen") }
	area.On = func(kit.Event) { order = append(order, "area") }
	ctx.Deliver(area, kit.AreaEvent{N: area, A: 0, B: AreaWindow})
	require.Equal(t, []string{"screen", "area"}, order)
}
