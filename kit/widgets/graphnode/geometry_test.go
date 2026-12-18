// SPDX-License-Identifier: GPL-3.0-or-later

package graphnode

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSockParse(t *testing.T) {
	name := strings.Repeat("n", 62) + "é"
	kind := strings.Repeat("t", 22) + "é"
	value := strings.Repeat("v", 30) + "é"
	got, ok := sockParse("i|" + name + "|" + kind + "|" + value + "|ignored")
	require.True(t, ok)
	require.Equal(t, Sock{Input: true, Name: name, Type: kind, Value: value}, got)
}
