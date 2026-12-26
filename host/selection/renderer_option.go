// SPDX-License-Identifier: GPL-3.0-or-later

package selection

import "github.com/emad-elsaid/rasm/gpu"

// RendererOption is one renderer candidate and its availability.
type RendererOption struct {
	Name      string
	Available bool
	Detail    string
	Driver    gpu.Driver `json:"-"`
}
