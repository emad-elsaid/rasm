// SPDX-License-Identifier: GPL-3.0-or-later

package shell

// Callbacks receives tray activation and menu clicks on the owning host.
type Callbacks struct {
	Data any
	Emit func(data any, tray *Tray, kind int, ref any, a, b float64)
}
