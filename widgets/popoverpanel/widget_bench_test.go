// SPDX-License-Identifier: GPL-3.0-or-later

package popoverpanel

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/label"
)

func BenchmarkWidget(b *testing.B) {
	content := func() *label.Label { return label.New("Scene", label.Opt{}) }

	coretest.MeasureWidget(b, func() rasm.Widget {
		return New(&content().Base, &content().Base)
	})
}
