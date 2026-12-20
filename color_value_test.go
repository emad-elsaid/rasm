// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/stretchr/testify/require"
)

func TestColor3(t *testing.T) {
	require.Equal(t, rasm.Color{0.1, 0.2, 0.3, 1}, rasm.Color3(0.1, 0.2, 0.3))
}
