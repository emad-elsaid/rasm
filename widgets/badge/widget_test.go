// SPDX-License-Identifier: GPL-3.0-or-later
package badge_test

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
	"github.com/stretchr/testify/require"
)

func rgb(c colors.Color) uint32 {
	r := uint32(c[0]*255 + 0.5)
	g := uint32(c[1]*255 + 0.5)
	b := uint32(c[2]*255 + 0.5)

	return r<<16 | g<<8 | b
}

func TestBadge_SetBG(t *testing.T) {
	b := rasm.Init(&badge.Badge{Text: "ready"})
	bg := [4]float32{2, 0, 0, 1}
	b.SetBG(bg)
	require.True(t, b.HasBG)
	require.Equal(t, bg, b.BG)

	b.SetBG([4]float32{})
	require.False(t, b.HasBG)
}

func TestBadge_Draw(t *testing.T) {
	t.Run("BadgeRendersThroughUI", func(t *testing.T) {
		accent := colors.Color{0.18, 0.55, 0.32, 1}
		textColor := colors.Color{0.9, 0.9, 0.85, 1}
		b := rasm.Init(&badge.Badge{
			Text:         "ready",
			Tooltip:      tooltip.Text("last build"),
			BG:           accent,
			HasBG:        true,
			TextColor:    textColor,
			HasTextColor: true,
		})
		require.NotNil(t, b)
		require.Equal(t, "badge", b.Type())
		require.Equal(t, "last build", b.TooltipText())
		require.IsType(t, &text.Text{}, b.Child(0))

		require.True(t, b.HasTextColor)
		require.Equal(t, textColor, b.TextColor)
		require.True(t, b.HasBG)

		root := rasm.Init(&column.Column{Content: []rasm.Widget{b}})
		ctx := rasm.NewContext(root)
		a11y.Install(ctx)

		defer ctx.Free()

		r := gpu.NewRaster(160, 60)
		_, drawErr := ctx.Render(r, 160, 60, true)
		require.NoError(t, drawErr)
		require.Positive(t, b.W)
		require.Positive(t, b.H)

		px := func(x, y int) uint32 { return r.Pixels()[y*r.Width()+x] }
		bg := px(159, 59)
		got := px(b.X+b.H/4, b.Y+b.H/2)
		require.Equal(t, rgb(accent), got, "the badge uses the requested color")
		require.NotEqual(t, bg, got, "the badge covered the region background")

		before := append([]uint32(nil), r.Pixels()...)

		b.SetTextColorF(colors.Color{1, 0, 0, 1})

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
		render := func(disabled bool) (uint32, uint32) {
			b := rasm.Init(&badge.Badge{Text: "ready", Disabled: disabled, BG: accent, HasBG: true})
			ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{b}}))

			defer ctx.Free()

			r := gpu.NewRaster(160, 60)
			_, drawErr := ctx.Render(r, 160, 60, true)
			require.NoError(t, drawErr)

			px := func(x, y int) uint32 { return r.Pixels()[y*r.Width()+x] }

			return px(b.X+b.H/4, b.Y+b.H/2), px(159, 59)
		}

		enabled, _ := render(false)
		disabled, bg := render(true)
		require.NotEqual(t, enabled, disabled, "the disabled pill is dimmed")
		require.NotEqual(t, bg, disabled, "the disabled pill is still visible")
	})
}

func TestBadge_Init(t *testing.T) {
	t.Run("BadgeSharedOptions", func(t *testing.T) {
		disabled := rasm.Init(&badge.Badge{Text: "disabled", Disabled: true})
		hidden := rasm.Init(&badge.Badge{Text: "hidden", Hidden: true})
		events := rasm.Init(&badge.Badge{Text: "events", Events: true, ViewEvents: true})

		require.False(t, disabled.Enabled())
		require.False(t, hidden.Visible())
		require.NotZero(t, events.EventsEnabled())
		require.NotZero(t, events.ViewEventsEnabled())
	})

	t.Run("BadgeHeightAnimation", func(t *testing.T) {
		animated := rasm.Init(&badge.Badge{Text: "animated"})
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
