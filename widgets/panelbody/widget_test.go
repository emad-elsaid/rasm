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
	rasm.Arrange(body, 0, 0, 200, 100, rd)
	require.Equal(t, rd.Pad(), row.X)
	require.Equal(t, 200-2*rd.Pad(), row.W)
}
