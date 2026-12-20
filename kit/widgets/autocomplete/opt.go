// SPDX-License-Identifier: GPL-3.0-or-later

package autocomplete

import "github.com/emad-elsaid/bui-go/kit/widgets/textarea"

// Opt configures the multiline editor and its synchronous completion source.
type Opt struct {
	textarea.Opt
	Suggest func(trigger rune, query string) []string // Return bare names without @ or /.
	OnPick  func(trigger rune, name string)           // Called after insertion and change notification.
}
