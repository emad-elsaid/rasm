// The coretest package: holds helpers shared by the widget tests.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package coretest

import (
	"github.com/emad-elsaid/rasm"
)

// Bind creates a context for root and connects UI event handlers.
func Bind(root rasm.Widget) *rasm.Context {
	ctx := rasm.NewContext(root)
	rasm.Bind(ctx)

	return ctx
}
