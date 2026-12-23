// SPDX-License-Identifier: GPL-3.0-or-later

// Command screen-modal previews a split position until the user confirms it.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/screenmodal"
	"github.com/emad-elsaid/rasm/widgets/split"
)

// #region screen-modal
type preview struct {
	panes *split.Split
	saved float32
}

func (p *preview) PointerMove(e *rasm.InputEvent) int {
	fraction := float32(e.X-p.panes.X) / float32(p.panes.W)
	p.panes.SetSplit(core.ClampF(fraction, 0.15, 0.85))

	return 1
}

func (p *preview) Press(e *rasm.InputEvent) int {
	p.PointerMove(e)

	p.saved = p.panes.Split
	p.panes.Ctx().EndModal()

	return 1
}

func (p *preview) Destroy() {
	p.panes.SetSplit(p.saved)
}

func main() {
	left := label.New("Left pane", label.Opt{})
	right := label.New("Right pane", label.Opt{})
	panes := split.New(left, right, split.Opt{})
	start := button.New("Move divider", button.Opt{OnClick: func() {
		host := &preview{panes: panes, saved: panes.Split}
		panes.Ctx().BeginModal(screenmodal.New(host))
	}})
	example.Show("Screen modal", 520, 140, start, panes)
}

// #endregion screen-modal
