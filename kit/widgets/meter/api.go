// SPDX-License-Identifier: GPL-3.0-or-later

package meter

import "github.com/emad-elsaid/bui-go/kit"

// NewProgress creates a Progress node.
func NewProgress() *Progress {
	w := &Progress{}
	kit.InitBase(w)

	return w
}

// NewMeter creates a Meter node.
func NewMeter() *Meter {
	w := &Meter{}
	kit.InitBase(w)
	w.Vmin, w.Vmax = 0, 1
	w.Flags |= kit.NFHasMin | kit.NFHasMax

	return w
}
