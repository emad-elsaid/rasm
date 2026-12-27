// SPDX-License-Identifier: GPL-3.0-or-later

// Package desktop shares progress states between the shell and native windows.
package desktop

// Progress states match shell.WindowSetProgress.
const (
	None = iota
	Normal
	Indeterminate
	Paused
	Error
)
