// The coretest package: holds helpers shared by the widget tests.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package coretest

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Bind creates a context for root and connects UI event handlers.
func Bind(root kit.Widget) *kit.Context {
	ctx := kit.NewContext(root)
	kit.Bind(ctx)

	return ctx
}
