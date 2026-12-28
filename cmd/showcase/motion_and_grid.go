// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func tweenColor(from, to string, duration, delay time.Duration) *swatch.Swatch {
	a, _ := colors.ParseHex(from, 1)
	b, _ := colors.ParseHex(to, 1)
	w := rasm.Init(&swatch.Swatch{Color: colors.Color(a)})
	set := func(t float32) {
		var c [4]float32

		for i := range c {
			c[i] = a[i] + (b[i]-a[i])*t
		}

		w.SetColor(c)
	}
	ease, _ := anim.ParseEase("easeInOut")
	anim.Setter(set).
		To(1).
		Duration(duration).
		Delay(delay).
		Ease(ease).
		Repeat(-1).
		Yoyo().
		Essential().
		Play(w.AnimationPlayer()).
		Release()

	return w
}

func easingBars() rasm.Widget {
	eases := []string{"linear", "easeIn", "easeOut", "easeInOut", "backOut", "elasticOut"}

	bars := make([]rasm.Widget, 0, len(eases))
	for _, name := range eases {
		bar := rasm.Init(&progress.Progress{})
		ease, _ := anim.ParseEase(name)
		anim.Setter(bar.SetFactor).
			To(1).
			Duration(1800 * time.Millisecond).
			Ease(ease).
			Repeat(-1).
			Yoyo().
			Play(bar.AnimationPlayer()).
			Release()

		bars = append(
			bars,
			rasm.Init(
				&column.Column{Spacing: 4, Content: []rasm.Widget{rasm.Init(&text.Text{Text: name, Muted: true}), bar}},
			),
		)
	}

	easePanel := section("Easing", "The same 0→1 tween, one ease per bar. Each loops forever and reverses.",
		rasm.Init(&grid.Grid{Spacing: 8, Columns: 2, Content: bars}),
	)

	return easePanel
}

func layoutGrid() rasm.Widget {
	cells := make([]rasm.Widget, 0, 6)
	for i := range 6 {
		cells = append(cells, rasm.Init(&box.Box{
			Padding: 8,
			Content: []rasm.Widget{rasm.Init(&text.Text{Text: fmt.Sprintf("cell %d", i+1), Muted: true})},
		}))
	}

	return section("Grid", "Columns fixes the count; tiles take equal width.",
		rasm.Init(&grid.Grid{Spacing: 6, Columns: 3, Content: cells}),
	)
}
