// SPDX-License-Identifier: GPL-3.0-or-later

package frame

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/label"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		w := New(label.New("Scene", label.Opt{}))

		w.Text = "Scene"

		return w
	})
}
