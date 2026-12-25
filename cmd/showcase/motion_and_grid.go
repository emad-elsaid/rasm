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
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/swatch"
)

func tweenColor(from, to string, duration, delay time.Duration) *swatch.Swatch {
	a, _ := colors.ParseHex(from, 1)
	b, _ := colors.ParseHex(to, 1)
	w := swatch.New("", rasm.Color(a), swatch.Opt{})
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
		bar := progress.New(0, progress.Opt{})
		ease, _ := anim.ParseEase(name)
		anim.Setter(bar.SetFactor).
			To(1).
			Duration(1800 * time.Millisecond).
			Ease(ease).
			Repeat(-1).
			Yoyo().
			Play(bar.AnimationPlayer()).
			Release()

		bars = append(bars, column.New(column.Opt{Spacing: new(4)},
			label.New(name, label.Opt{Muted: true}),
			bar,
		))
	}

	easePanel := section("Easing", "The same 0→1 tween, one ease per bar. Each loops forever and reverses.",
		grid.New(grid.Opt{Spacing: new(8), Columns: new(2)}, bars...),
	)

	return easePanel
}

func layoutGrid() rasm.Widget {
	cells := make([]rasm.Widget, 0, 6)
	for i := range 6 {
		cells = append(cells, box.New(box.Opt{Padding: 8},
			label.New(fmt.Sprintf("cell %d", i+1), label.Opt{Muted: true})))
	}

	return section("Grid", "Columns fixes the count; tiles take equal width.",
		grid.New(grid.Opt{Spacing: new(6), Columns: new(3)}, cells...),
	)
}
