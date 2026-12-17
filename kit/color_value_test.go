// SPDX-License-Identifier: GPL-3.0-or-later

package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestColor3(t *testing.T) {
	require.Equal(t, kit.Color{0.1, 0.2, 0.3, 1}, kit.Color3(0.1, 0.2, 0.3))
}
