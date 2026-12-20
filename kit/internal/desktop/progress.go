// SPDX-License-Identifier: GPL-3.0-or-later

// Package desktop shares progress states between the shell and native windows.
package desktop

// Progress states follow the HostWindow.SetProgress contract.
const (
	None = iota
	Normal
	Indeterminate
	Paused
	Error
)
