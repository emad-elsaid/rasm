// SPDX-License-Identifier: GPL-3.0-or-later
package badge_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/a11y"
	"github.com/emad-elsaid/bui-go/ui/core"
	"github.com/emad-elsaid/bui-go/ui/widgets/badge"
	"github.com/stretchr/testify/require"
)

func rgb(c core.Color) uint32 {
	r := uint32(c[0]*255 + 0.5)
	g := uint32(c[1]*255 + 0.5)
	b := uint32(c[2]*255 + 0.5)
	return r<<16 | g<<8 | b
}

func TestBadgeRendersThroughUI(t *testing.T) {
	accent := core.Color{0.18, 0.55, 0.32, 1}
	textColor := core.Color{0.9, 0.9, 0.85, 1}
	b := badge.Badge("ready", badge.Opts{
		Opts:      core.Opts{Desc: "last build"},
		Color:     &accent,
		TextColor: &textColor,
	})
	require.NotNil(t, b)
	require.Equal(t, "badge", b.Type())
	require.NotNil(t, kit.ClassFind("badge"), "the plugin registered its class")
	require.Equal(t, "last build", b.Desc)
	require.True(t, b.HasColorText)

	root := core.Column(core.StackOpts{}, b)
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

func TestBadgeRegister(t *testing.T) {
	reg := kit.NewRegistry()
	badge.Register(reg)
	badge.Register(nil)
	require.NotNil(t, reg.Class("badge"))
	require.NotNil(t, reg.NewNode("badge"))
}

func TestBadgeSharedOptions(t *testing.T) {
	fixed := badge.Badge("fixed", badge.Opts{Opts: core.Opts{Fixed: true}})
	weighted := badge.Badge("weighted", badge.Opts{Opts: core.Opts{Weight: 2}})
	filled := badge.Badge("filled", badge.Opts{Opts: core.Opts{Fill: true}})
	disabled := badge.Badge("disabled", badge.Opts{Opts: core.Opts{Disabled: true}})
	hidden := badge.Badge("hidden", badge.Opts{Opts: core.Opts{Hidden: true}})
	events := badge.Badge("events", badge.Opts{Opts: core.Opts{Events: true, ViewEvents: true}})
	animated := badge.Badge("animated", badge.Opts{Opts: core.Opts{
		Initial:    map[string]any{"factor": 0.0},
		Animate:    map[string]any{"factor": 1.0},
		Transition: map[string]any{"duration": 1.0},
	}})

	require.Zero(t, fixed.Weight)
	require.Equal(t, float32(2), weighted.Weight)
	require.Equal(t, 1, filled.Fill)
	require.False(t, disabled.Enabled())
	require.False(t, hidden.Visible())
	require.NotZero(t, events.Flags&kit.NFEvents)
	require.NotZero(t, events.Flags&kit.NFViewEvents)
	require.NotNil(t, core.MotionOf(animated))
}

func TestBadgeDisabledDimsPill(t *testing.T) {
	accent := core.Color{0.18, 0.55, 0.32, 1}
	render := func(o core.Opts) (uint32, uint32) {
		b := badge.Badge("ready", badge.Opts{Opts: o, Color: &accent})
		ctx := kit.NewContext(core.Column(core.StackOpts{}, b))
		defer ctx.Free()
		r := gpu.NewRaster(160, 60)
		ctx.Render(r, 160, 60, true)
		px := func(x, y int) uint32 { return r.Pixels()[y*r.Width()+x] }
		return px(b.X+b.H/4, b.Y+b.H/2), px(159, 59)
	}

	enabled, _ := render(core.Opts{})
	disabled, bg := render(core.Opts{Disabled: true})
	require.NotEqual(t, enabled, disabled, "the disabled pill is dimmed")
	require.NotEqual(t, bg, disabled, "the disabled pill is still visible")
}
