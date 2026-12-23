// SPDX-License-Identifier: GPL-3.0-or-later

package selection

// HostOption is one host candidate and its availability.
type HostOption struct {
	Name      string
	Available bool
	Detail    string
}
