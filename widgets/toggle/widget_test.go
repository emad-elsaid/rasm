// SPDX-License-Identifier: GPL-3.0-or-later

package toggle

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestToggle_DrawTree(t *testing.T) {
	t.Run("partial repaint includes a protruding icon", func(t *testing.T) {
		w := &Toggle{Flat: true, Icon: icons.Checkmark(), Label: text.Text{String: "Open"}}
		root := rasm.Init(&frame.Frame{Content: []rasm.Widget{w}})
		root.SetChildLayout(w, frame.Item{Manager: frame.GeomPlace, Width: 4, Height: 24})

		ctx := rasm.NewContext(root)

		defer ctx.Free()

		r := gpu.NewRaster(100, 40)
		_, err := ctx.Render(r, 100, 40, true)
		require.NoError(t, err)

		full := slices.Clone(r.Pixels())

		ctx.DirtyRect(image.Rect(12, 0, 24, 24))

		_, err = ctx.Render(r, 100, 40, false)
		require.NoError(t, err)
		require.Equal(t, full, r.Pixels())
	})

	t.Run("changing switch mode matches a fresh toggle", func(t *testing.T) {
		w := rasm.Init(&Toggle{Label: text.Text{String: "Label"}})
		s := coretest.New(w, 200, 30)

		defer s.Close()

		s.Frame()

		for _, mode := range []bool{true, false} {
			w.Switch = mode
			w.Redraw()

			fresh := coretest.New(&Toggle{Switch: mode, Label: text.Text{String: "Label"}}, 200, 30)
			require.Equal(t, fresh.Frame().Pixels(), s.Frame().Pixels())
			fresh.Close()
		}
	})

	t.Run("flat toggle selects the active icon", func(t *testing.T) {
		draw := func(on bool, w Toggle) []uint32 {
			if on {
				w.Value = 1
			}

			w.Init()

			s := coretest.New(&w, 40, 30)

			defer s.Close()

			return s.Frame().Pixels()
		}
		pair := Toggle{Flat: true, Icon: icons.Add(), IconOn: icons.Remove()}
		require.Equal(t, draw(false, Toggle{Flat: true, Icon: icons.Add()}), draw(false, pair))
		require.Equal(t, draw(true, Toggle{Flat: true, Icon: icons.Remove()}), draw(true, pair))
		require.NotEqual(t, draw(true, Toggle{Flat: true, Icon: icons.Add()}), draw(true, pair))
		require.NotEqual(t, draw(false, Toggle{Icon: icons.Add()}), draw(false, pair))
	})

	t.Run("switch changes immediately and slides between frames", func(t *testing.T) {
		calls := 0
		sw := rasm.Init(&Toggle{Switch: true, OnChange: func(bool) { calls++ }})
		s := coretest.New(sw, 100, 30)

		defer s.Close()

		initial := s.Frame().Pixels()
		require.False(t, s.Ctx.Animating())
		s.Click(5, 5, 0)
		require.Equal(t, 1, calls)
		require.InDelta(t, 1.0, sw.Value, 0)

		start := s.Frame().Pixels()
		s.Advance(80 * time.Millisecond)

		middle := s.Frame().Pixels()
		s.Advance(80 * time.Millisecond)

		end := s.Frame().Pixels()
		require.NotEqual(t, initial, end)

		require.Equal(t, initial, start)
		require.NotEqual(t, start, middle)
		require.NotEqual(t, middle, end)

		require.False(t, s.Ctx.Animating())
		require.Equal(t, 1, calls)
	})

	tg := rasm.Init(&Toggle{Label: text.Text{String: "Bold"}, Value: 1})
	ctx := rasm.NewContext(tg)

	var now time.Time

	ctx.SetAnimationClock(func() time.Time { return now })

	defer ctx.Free()

	r := gpu.NewRaster(240, 24)
	draw := func() uint32 {
		_, drawErr := ctx.Render(r, 240, 24, true)
		require.NoError(t, drawErr)

		return r.Pixels()[(tg.Box().Y+tg.Box().H/2)*r.Width()+tg.Box().X+tg.Box().W-4]
	}
	sel := draw()

	tg.SetValue(0)
	draw()

	now = now.Add(120 * time.Millisecond)

	unsel := draw()
	// Selected toggles use the selected fill color, blue in the dark theme.
	require.NotEqual(t, sel, unsel)
}

func TestToggle_SetIconOn(t *testing.T) {
	n := rasm.Init(&Toggle{Icon: icons.Add()})
	n.SetIconOn(icons.Remove())
	require.Equal(t, icons.Remove(), n.IconOn)
	n.SetIconOn(icons.Icon{})
	require.True(t, n.IconOn.IsZero())
	require.Equal(t, icons.Add(), n.Icon)
}

func TestToggle_Init(t *testing.T) {
	t.Run("ValueCallback", func(t *testing.T) {
		var toggled bool

		tg := rasm.Init(
			&Toggle{
				Label:    text.Text{String: "Toggle"},
				Icon:     icons.Checkmark(),
				OnChange: func(v bool) { toggled = v },
			},
		)
		ctx := coretest.Bind(tg)

		defer ctx.Free()

		tg.SetValue(1)
		require.True(t, toggled)
		require.Equal(t, icons.Checkmark(), tg.Icon)
	})
}
