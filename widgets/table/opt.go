// SPDX-License-Identifier: GPL-3.0-or-later

package table

import "github.com/emad-elsaid/rasm"

// Opt sets the natural row count and reports user selections by source index.
type Opt struct {
	rasm.Opt
	Rows     int
	OnChange func(index int)
}

// Column formats one field; sorting defaults to lexical order of the displayed text.
type Column[T any] struct {
	Title      string
	Text       func(T) string
	Compare    func(a, b T) int
	Align      int
	Weight     float64
	Descending bool
}
