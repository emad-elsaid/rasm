// SPDX-License-Identifier: GPL-3.0-or-later

package app

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/theme"
)

// Opts configures a window; nil pointers preserve the defaults.
type Opts struct {
	DisableVSync bool               // request unpaced rendering for new windows where supported
	Images       *rasm.ImageCache   // caller-owned cache shared with child windows
	Theme        *theme.Theme       // nil uses the context default
	Padding      *int               // root padding in px; nil uses 0.4 units
	Spacing      *int               // root spacing in px; nil uses 0.3 units
	Header       rasm.Widget        // a header column above the root
	A11y         rasm.A11yPublisher // accessibility publisher; nil disables publishing
	A11yHooks    rasm.A11yHooks     // a complete set replaces the standard hooks
}
