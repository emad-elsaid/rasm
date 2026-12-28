// SPDX-License-Identifier: GPL-3.0-or-later

package area_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&area.Area{
			EditorName: "Scene", Body: &text.Text{String: "Scene"},
			Regions: []*area.Region{{Content: &text.Text{String: "Tools"}, Type: area.RgnUI, Size: 180}},
		})
	})
}
