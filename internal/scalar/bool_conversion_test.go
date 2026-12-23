// SPDX-License-Identifier: GPL-3.0-or-later

package scalar

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBtof(t *testing.T) {
	require.InDelta(t, 1.0, Btof(true), 0)
	require.InDelta(t, 0.0, Btof(false), 0)
}
