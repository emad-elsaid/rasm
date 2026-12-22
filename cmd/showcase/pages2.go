// SPDX-License-Identifier: GPL-3.0-or-later

// More showcase pages: feedback, data views, editors, motion, layout,
// menus and screens.

package main

import (
	"fmt"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/widgets/box"
	columnw "github.com/emad-elsaid/rasm/widgets/column"
	gridw "github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/label"
	progressw "github.com/emad-elsaid/rasm/widgets/progress"
)

func tweenValue(from, to float64, transition map[string]any) rasm.Opt {
	return rasm.Opt{
		Initial:    map[int]any{rasm.PropFactor: from},
		Animate:    map[int]any{rasm.PropFactor: to},
		Transition: transition,
	}
}

func tweenColor(from, to string, transition map[string]any) rasm.Opt {
	return rasm.Opt{
		Initial:    map[int]any{anim.PropColor: from},
		Animate:    map[int]any{anim.PropColor: to},
		Transition: transition,
	}
}

func easingBars() rasm.Widget {
	eases := []string{"linear", "easeIn", "easeOut", "easeInOut", "backOut", "elasticOut"}

	bars := make([]rasm.Widget, 0, len(eases))
	for _, name := range eases {
		bars = append(bars, columnw.New(columnw.Opt{Spacing: new(4)},
			label.New(name, label.Opt{Fixed: true, Muted: true}),
			progressw.New(0, progressw.Opt{
				Opt: tweenValue(0, 1, map[string]any{
					"duration": 1800 * time.Millisecond, "repeat": -1, "yoyo": true, "ease": name,
				}),
			}),
		))
	}

	easePanel := section("Easing", "The same 0→1 tween, one ease per bar. Each loops forever and reverses.",
		gridw.New(gridw.Opt{Spacing: new(8), Columns: new(2)}, bars...),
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
		gridw.New(gridw.Opt{Spacing: new(6), Columns: new(3)}, cells...),
	)
}
