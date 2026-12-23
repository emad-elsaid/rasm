// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"fmt"
)

// ParseError is a parse failure with the byte offset where it stopped.
type ParseError struct {
	Input  string
	Offset int
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("%s at offset %d: %q", ErrInvalidExpression, e.Offset, e.Input)
}

func (e *ParseError) Unwrap() error {
	return ErrInvalidExpression
}
