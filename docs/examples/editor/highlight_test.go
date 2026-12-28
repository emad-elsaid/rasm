// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHighlight(t *testing.T) {
	src := `var π = "hello // 世界" // note`
	_, spans := highlight(".go", src)

	tokens := make([]string, 0, len(spans))

	for _, s := range spans {
		tokens = append(tokens, src[s.Start:s.End])
	}

	require.Equal(t, []string{"var", `"hello // 世界"`, "// note"}, tokens)
	require.NotEqual(t, spans[0].Color, spans[1].Color)
	require.NotEqual(t, spans[1].Color, spans[2].Color)
}
