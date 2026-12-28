// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(
			&NodeEditor{
				Nodes: []*graphnode.GraphNode{rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "Source"}})},
			},
		)
	})
}
