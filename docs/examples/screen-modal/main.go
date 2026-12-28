// SPDX-License-Identifier: GPL-3.0-or-later

// Command screen-modal previews a split position until the user confirms it.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/screenmodal"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// #region screen-modal
type preview struct {
	panes *split.Split
	saved float32
}

func (p *preview) PointerMove(e *input.Event) int {
	fraction := float32(e.X-p.panes.X) / float32(p.panes.W)
	p.panes.SetSplit(min(max(fraction, 0.15), 0.85))

	return 1
}

func (p *preview) Press(e *input.Event) int {
	p.PointerMove(e)

	p.saved = p.panes.Factor()
	p.panes.Ctx().EndModal()

	return 1
}

func (p *preview) Destroy() {
	p.panes.SetSplit(p.saved)
}

func main() {
	left := rasm.Init(&text.Text{Text: "Left pane"})
	right := rasm.Init(&text.Text{Text: "Right pane"})
	panes := rasm.Init(&split.Split{Left: left, Right: right})
	start := rasm.Init(&button.Button{
		Caption: text.Text{Text: "Move divider"},
		OnClick: func() {
			host := &preview{panes: panes, saved: panes.Factor()}
			panes.Ctx().BeginModal(rasm.Init(&screenmodal.ScreenModal{Host: host}))
		},
	})
	example.Show("Screen modal", 520, 140, start, panes)
}

// #endregion screen-modal
