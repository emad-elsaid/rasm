// SPDX-License-Identifier: GPL-3.0-or-later

package grapheditor_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/grapheditor"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		w := rasm.Init(&grapheditor.GraphEditor{})
		w.SetKeys([]grapheditor.Keyframe{{Time: 0.1, Value: 0.2}, {Time: 0.9, Value: 0.8}})

		return w
	})
}
