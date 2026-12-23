// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOnOff(t *testing.T) {
	require.InDelta(t, 1.0, OnOff(true), 0)
	require.InDelta(t, 0.0, OnOff(false), 0)
}
