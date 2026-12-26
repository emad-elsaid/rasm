// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

// Request describes a screen reader action on a tree node.
type Request struct {
	ID     ID
	Action int     // Click ...
	Num    float64 // SetValue's number
	Text   *string // SetValue's text; nil: Num
}
