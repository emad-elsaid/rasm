// SPDX-License-Identifier: GPL-3.0-or-later

package idselector

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures the data-block icon, fake-user state and selection callbacks.
type Opt struct {
	kit.StackOpt
	Icon     string // data-block icon; empty keeps no icon
	FakeUser bool
	OnChange func(name string)
	OnNew    func(name string)
	OnUnlink func()
}
