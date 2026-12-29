// SPDX-License-Identifier: GPL-3.0-or-later
package badge_test

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
	"github.com/stretchr/testify/require"
)

func TestBadge_SetBackgroundColor(t *testing.T) {
	b := rasm.Init(&badge.Badge{})
	bg := &colors.Color{2, 0, 0, 1}
	b.SetBackgroundColor(bg)
	require.Equal(t, bg, b.BackgroundColor)

	rd := rasm.NewRenderer()

	b.W, b.H = 40, 20

	r := coretest.Frame(rd, b.W, b.H)
	before := coretest.Pixel(r, 20, 10)

	b.SetBackgroundColor(&colors.Color{})
	b.Draw(rd)
	require.Equal(t, before, coretest.Pixel(r, 20, 10))

	b.SetBackgroundColor(nil)
	b.Draw(rd)
	require.Equal(t, rgb(rd.Theme.Progress.Item), coretest.Pixel(r, 20, 10))
}

func TestBadge_Layout(t *testing.T) {
	b := rasm.Init(&badge.Badge{String: "Ready"})
	rd := rasm.NewRenderer()
	coretest.Frame(rd, 200, 80)
	b.SetTextAlign(rasm.AlignRight)
	rasm.NaturalAtWidth(b, rd, 120)
	require.Equal(t, rasm.AlignRight, b.Align)
	require.Zero(t, b.Padding)

	rasm.Arrange(b, 10, 5, 120, 32, rd)

	pad := rd.LayoutPad()
	require.Equal(t, rasm.R(10+pad, 5, 120-2*pad, 32), b.Text.LayoutRect)
	require.Equal(t, rasm.AlignRight, b.Align)
}

func TestBadge_Draw(t *testing.T) {
	t.Run("BadgeRendersThroughUI", func(t *testing.T) {
		accent := colors.Color{0.18, 0.55, 0.32, 1}
		textColor := colors.Color{0.9, 0.9, 0.85, 1}
		b := rasm.Init(&badge.Badge{
			String: "ready", Color: &textColor,
			Tooltip:         tooltip.Text("last build"),
			BackgroundColor: &accent,
		})
		require.NotNil(t, b)
		require.Equal(t, "badge", b.Type())
		require.Equal(t, "last build", b.TooltipText())
		require.Same(t, &b.Text, b.Child(0))

		root := rasm.Init(&column.Column{Content: []rasm.Widget{b}})
		ctx := rasm.NewContext(root)
		a11y.Install(ctx)

		defer ctx.Free()

		r := gpu.NewRaster(160, 60)
		_, drawErr := ctx.Render(r, 160, 60, true)
		require.NoError(t, drawErr)
		require.Positive(t, b.W)
		require.Positive(t, b.H)

		bg := coretest.Pixel(r, 159, 59)
		got := coretest.Pixel(r, b.X+b.H/4, b.Y+b.H/2)
		require.Equal(t, rgb(accent.Bytes()), got, "the badge uses the requested color")
		require.NotEqual(t, bg, got, "the badge covered the region background")

		before := append([]uint32(nil), r.Pixels()...)

		b.SetColor(colors.Color{1, 0, 0, 1})

		_, drawErr = ctx.Render(r, 160, 60, false)
		require.NoError(t, drawErr)
		require.NotEqual(t, before, r.Pixels(), "a foreground change redraws the badge")

		nodes, _ := a11y.Tree(ctx, "Window")
		found := false

		for _, n := range nodes {
			if n.Name == "ready" {
				require.Equal(t, uint16(a11y.RoleStatus), n.Role)

				found = true
			}
		}

		require.True(t, found, "the badge is in the accessibility tree")
	})

	t.Run("BadgeDisabledDimsPill", func(t *testing.T) {
		accent := colors.Color{0.18, 0.55, 0.32, 1}
		render := func(disabled bool) (uint32, uint32, uint32) {
			b := rasm.Init(&badge.Badge{
				String: "ready", Color: &colors.Color{1, 0, 0, 1},
				Disabled:        disabled,
				BackgroundColor: &accent,
			})
			ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{b}}))

			defer ctx.Free()

			r := gpu.NewRaster(160, 60)
			_, drawErr := ctx.Render(r, 160, 60, true)
			require.NoError(t, drawErr)

			var red uint32

			for _, px := range r.Pixels() {
				red = max(red, px>>16&0xff)
			}

			return coretest.Pixel(r, b.X+b.H/4, b.Y+b.H/2), coretest.Pixel(r, 159, 59), red
		}

		enabled, _, red := render(false)
		disabled, bg, dimRed := render(true)
		require.NotEqual(t, enabled, disabled, "the disabled pill is dimmed")
		require.NotEqual(t, bg, disabled, "the disabled pill is still visible")
		require.Less(t, dimRed, red, "the custom caption color is dimmed")
	})
}

func TestBadge_Init(t *testing.T) {
	t.Run("BadgeSharedOptions", func(t *testing.T) {
		disabled := rasm.Init(&badge.Badge{Disabled: true})
		hidden := rasm.Init(&badge.Badge{Hidden: true})
		events := rasm.Init(&badge.Badge{Events: true, ViewEvents: true})

		require.False(t, disabled.Enabled())
		require.False(t, hidden.Visible())
		require.NotZero(t, events.EventsEnabled())
		require.NotZero(t, events.ViewEventsEnabled())
	})

	t.Run("BadgeHeightAnimation", func(t *testing.T) {
		animated := rasm.Init(&badge.Badge{})
		anim.Setter(animated.SetHeight).
			From(0).
			To(2).
			Duration(time.Second).
			Ease(anim.Linear).
			Play(animated.AnimationPlayer()).
			Release()
		animated.AnimationPlayer().Player().Tick(time.Time{})
		animated.AnimationPlayer().Player().Tick(time.Time{}.Add(250 * time.Millisecond))

		require.InDelta(t, 0.5, animated.HeightUnits, 1e-4)
	})
}

func rgb(c [4]uint8) uint32 {
	return uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])
}
