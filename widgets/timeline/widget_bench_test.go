// SPDX-License-Identifier: GPL-3.0-or-later

package timeline_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/timeline"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		w := rasm.Init(&timeline.Timeline{Rows: 2})
		w.SetEvents([]timeline.Event{{Start: 0.1, Duration: 0.5, Label: "Clip"}, {Track: 1, Start: 0.4}})
		w.SetCursor(0.3)

		return w
	})
}
