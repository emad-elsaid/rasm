// SPDX-License-Identifier: GPL-3.0-or-later

package codeview

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures a read-only code listing.
type Opt struct {
	kit.Opt
	Language    string // Chroma lexer name or alias; unknown names display plain text.
	LineNumbers bool
	MaxLines    int // Natural height limit; zero defaults to twelve lines.
}
