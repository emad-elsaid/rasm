// SPDX-License-Identifier: GPL-3.0-or-later

package markdown

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures Markdown and its embedded code listings.
type Opt struct {
	kit.Opt
	OnLink       func(string) // Receives the destination without opening it.
	LineNumbers  bool
	MaxCodeLines int // Zero uses codeview's default height limit.
}
