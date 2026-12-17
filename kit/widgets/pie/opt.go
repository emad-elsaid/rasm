// SPDX-License-Identifier: GPL-3.0-or-later

package pie

// Opt configures the title and center of a pie menu; nil At uses the pointer.
type Opt struct {
	Title string
	At    *[2]int
}
