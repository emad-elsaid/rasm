// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"

	"github.com/stretchr/testify/require"
)

func TestOnOff(t *testing.T) {
	require.InDelta(t, 1.0, rasm.OnOff(true), 0)
	require.InDelta(t, 0.0, rasm.OnOff(false), 0)
}
