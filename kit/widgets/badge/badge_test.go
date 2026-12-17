// SPDX-License-Identifier: GPL-3.0-or-later
package badge_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/a11y"
	"github.com/emad-elsaid/bui-go/kit/anim"
	"github.com/emad-elsaid/bui-go/kit/widgets/badge"
	"github.com/stretchr/testify/require"
)

func rgb(c kit.Color) uint32 {
	r := uint32(c[0]*255 + 0.5)
	g := uint32(c[1]*255 + 0.5)
	b := uint32(c[2]*255 + 0.5)

	return r<<16 | g<<8 | b
}

func init() {
	a11y.Install()
}

func TestBadgeRendersThroughUI(t *testing.T) {
	accent := kit.Color{0.18, 0.55, 0.32, 1}
	textColor := kit.Color{0.9, 0.9, 0.85, 1}
	b := badge.NewBadge("ready", badge.Opts{
		Desc:      "last build",
		Color:     &accent,
		TextColor: &textColor,
	})
	require.NotNil(t, b)
	require.Equal(t, "badge", b.Type())
	require.Equal(t, "last build", b.Desc)
	require.True(t, b.HasColorText)
	require.True(t, b.HasBG)

	root := kit.NewColumn(b)
	ctx := kit.NewContext(root)
	defer ctx.Free()

	r := gpu.NewRaster(160, 60)
	ctx.Render(r, 160, 60, true)
	require.Positive(t, b.W)
	require.Positive(t, b.H)

	px := func(x, y int) uint32 { return r.Pixels()[y*r.Width()+x] }
	bg := px(159, 59)
	got := px(b.X+b.H/4, b.Y+b.H/2)
	require.Equal(t, rgb(accent), got, "the badge uses the requested color")
	require.NotEqual(t, bg, got, "the badge covered the region background")

	nodes, _ := a11y.Tree(ctx, "Window")
	found := false

	for _, n := range nodes {
		if n.Name == "ready" {
			require.Equal(t, uint16(kit.RoleStatus), n.Role)
			found = true
		}
	}
	require.True(t, found, "the badge is in the accessibility tree")
}

func TestBadgeSharedOptions(t *testing.T) {
	fixed := badge.NewBadge("fixed", badge.Opts{Fixed: true})
	weighted := badge.NewBadge("weighted", badge.Opts{Weight: 2})
	filled := badge.NewBadge("filled", badge.Opts{Fill: true})
	disabled := badge.NewBadge("disabled", badge.Opts{Disabled: true})
	hidden := badge.NewBadge("hidden", badge.Opts{Hidden: true})
	events := badge.NewBadge("events", badge.Opts{Events: true, ViewEvents: true})

	require.Zero(t, fixed.Weight)
	require.Equal(t, float32(2), weighted.Weight)
	require.Equal(t, 1, filled.Fill)
	require.False(t, disabled.Enabled())
	require.False(t, hidden.Visible())
	require.NotZero(t, events.EventsEnabled())
	require.NotZero(t, events.ViewEventsEnabled())
}

func TestBadgeWeightAnimation(t *testing.T) {
	if !anim.Available() {
		t.Skip("the noanim build has no engine")
	}
	anim.Exit()
	t.Cleanup(anim.Exit)
	animated := badge.NewBadge("animated", badge.Opts{
		Initial:    map[int]any{kit.PropWeight: 0.0},
		Animate:    map[int]any{kit.PropWeight: 2.0},
		Transition: map[string]any{"duration": 1.0, "ease": "linear"},
	})
	anim.Tick(0)
	anim.Tick(0.25)
	require.InDelta(t, 0.5, animated.Weight, 1e-4)
}

func TestBadgeDisabledDimsPill(t *testing.T) {
	accent := kit.Color{0.18, 0.55, 0.32, 1}
	render := func(o kit.Opts) (uint32, uint32) {
		b := badge.NewBadge("ready", badge.Opts{Opts: o, Color: &accent})
		ctx := kit.NewContext(kit.NewColumn(b))
		defer ctx.Free()
		r := gpu.NewRaster(160, 60)
		ctx.Render(r, 160, 60, true)
		px := func(x, y int) uint32 { return r.Pixels()[y*r.Width()+x] }

		return px(b.X+b.H/4, b.Y+b.H/2), px(159, 59)
	}

	enabled, _ := render(kit.Opts{})
	disabled, bg := render(kit.Opts{Disabled: true})
	require.NotEqual(t, enabled, disabled, "the disabled pill is dimmed")
	require.NotEqual(t, bg, disabled, "the disabled pill is still visible")
}
