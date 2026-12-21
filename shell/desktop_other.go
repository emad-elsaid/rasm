//go:build (!linux && !windows && !darwin) || android || ios

// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import "errors"

func desktopFeatures() int {
	return 0
}

func notifyDesktop(string, string, string, string) int {
	return 0
}

func addRecentFile(string, string) bool {
	return false
}

func openTray(*Tray) (trayDriver, error) {
	return nil, errors.New("no desktop tray on this platform")
}
