// SPDX-License-Identifier: GPL-3.0-or-later

package orientationcube

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&OrientationCube{Orientation: View{Yaw: 0.7, Pitch: 0.55}})
	})
}
