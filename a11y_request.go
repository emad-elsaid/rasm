// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// A11yRequest describes a screen reader action on a tree node.
type A11yRequest struct {
	ID     A11yID
	Action int     // A11yClick ...
	Num    float64 // A11ySetValue's number
	Text   *string // A11ySetValue's text; nil: Num
}
