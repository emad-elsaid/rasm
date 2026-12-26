// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

// State holds a window's publisher and lazily allocated reader.
type State struct {
	Publisher Publisher
	reader    *a11yCtx
}
