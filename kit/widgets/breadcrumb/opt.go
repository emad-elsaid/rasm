// SPDX-License-Identifier: GPL-3.0-or-later

package breadcrumb

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures navigation to a zero-based ancestor index.
type Opt struct {
	kit.Opt
	OnNavigate func(index int)
}
