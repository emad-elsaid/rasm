// SPDX-License-Identifier: GPL-3.0-or-later

package graphnode_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/nodeeditor"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&nodeeditor.NodeEditor{
			Nodes: []*graphnode.GraphNode{
				rasm.Init(
					&graphnode.GraphNode{
						Label:   text.Text{String: "Source"},
						Content: rasm.Init(&text.Text{String: "Scene"}),
					},
				),
			},
		})
	})
}
