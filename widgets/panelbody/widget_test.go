// SPDX-License-Identifier: GPL-3.0-or-later

package panelbody

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestPanelBody_Arrange(t *testing.T) {
	row := label.New("Value", label.Opt{})
	body := New(row)
	rd := rasm.NewRenderer()
	rasm.Arrange(body, 0, 0, 200, 100, rd)
	require.Equal(t, body.Padding, row.X)
	require.Equal(t, 200-2*body.Padding, row.W)
}
