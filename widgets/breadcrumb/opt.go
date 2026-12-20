// SPDX-License-Identifier: GPL-3.0-or-later

package breadcrumb

import "github.com/emad-elsaid/rasm"

// Opt configures navigation to a zero-based ancestor index.
type Opt struct {
	rasm.Opt
	OnNavigate func(index int)
}
