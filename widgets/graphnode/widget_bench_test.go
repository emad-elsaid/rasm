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
		return nodeeditor.New(
			nodeeditor.Opt{},
			graphnode.New("Source", graphnode.Opt{Body: text.New("Scene", text.Opt{})}),
		)
	})
}
