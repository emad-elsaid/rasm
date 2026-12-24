// SPDX-License-Identifier: GPL-3.0-or-later

package idselector

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt configures the data-block icon, fake-user state and selection callbacks.
type Opt struct {
	rasm.Opt
	Align    bool
	Spacing  *int
	Padding  int
	Icon     icons.Icon // data-block icon; empty keeps no icon
	FakeUser bool
	OnChange func(name string)
	OnNew    func(name string)
	OnUnlink func()
}
