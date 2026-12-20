// SPDX-License-Identifier: GPL-3.0-or-later

package taginput

import "github.com/emad-elsaid/bui-go/kit"

// Opt sets the editor hint and receives a snapshot after each tag change.
type Opt struct {
	kit.Opt
	Placeholder string
	OnChange    func(tags []string)
}
