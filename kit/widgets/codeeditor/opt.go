// SPDX-License-Identifier: GPL-3.0-or-later

package codeeditor

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
)

// Diagnostic marks a half-open byte range and explains the problem.
type Diagnostic struct {
	Start, End int
	Message    string
}

// Opt configures synchronous language services; highlighting defaults to Go tokens.
type Opt struct {
	kit.Opt
	Rows      int
	Highlight func(source string) []textarea.TextSpan
	Diagnose  func(source string) []Diagnostic
	Complete  func(source string, caret int) []string
	OnChange  func(source string)
}
