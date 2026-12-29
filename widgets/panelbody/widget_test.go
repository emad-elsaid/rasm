// SPDX-License-Identifier: GPL-3.0-or-later

package panelbody

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestPanelBody_Init(t *testing.T) {
	row := rasm.Init(&text.Text{String: "Value"})
	body := rasm.Init(&PanelBody{Content: []rasm.Widget{row}})
	rd := rasm.NewRenderer()
	rasm.Layout(body, rd, rasm.Tight(200, 100)).At(rd, 0, 0)
	require.Equal(t, rd.Pad(), row.Box().X)
	require.Equal(t, 200-2*rd.Pad(), row.Box().W)
}
