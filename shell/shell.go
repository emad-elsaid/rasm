// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/desktop"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

type trayDriver interface {
	updateIcon(icon string) bool
	updateTooltip(tooltip string) bool
	updateMenu(items []rasm.MenuItem) bool
	close()
}

// Desktop integration features.
const (
	ShellFeatureTray = 1 << iota
	ShellFeatureNotify
	ShellFeatureProgress
	ShellFeatureRecent
)

// Taskbar progress states.
const (
	ProgressNone          = desktop.None
	ProgressNormal        = desktop.Normal
	ProgressIndeterminate = desktop.Indeterminate
	ProgressPaused        = desktop.Paused
	ProgressError         = desktop.Error
)

// MaxRecentFiles is the default number of paths retained in memory.
const MaxRecentFiles = 10

// Features reports available desktop transports, independently of in-memory history.
func Features() int {
	return desktopFeatures()
}

// TraySetIcon reports whether the desktop accepted the icon update.
func TraySetIcon(t *Tray, icon string) bool {
	if t == nil {
		return false
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.driver == nil || !t.driver.updateIcon(icon) {
		return false
	}

	t.icon = icon

	return true
}

// TraySetTooltip updates the text shown when hovering over the item.
func TraySetTooltip(t *Tray, tooltip string) bool {
	if t == nil {
		return false
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.driver == nil || !t.driver.updateTooltip(tooltip) {
		return false
	}

	t.tooltip = tooltip

	return true
}

// TraySetMenu snapshots the menu, including submenus; nil clears it.
func TraySetMenu(t *Tray, items []rasm.MenuItem) bool {
	if t == nil {
		return false
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	return t.driver != nil && t.driver.updateMenu(rasm.MenuSpecCopy(items))
}

// WindowSetProgress clamps progress to [0, 1] and reports whether the host accepted it.
func WindowSetProgress(win rasm.Host, state int, value float32) bool {
	progress, ok := win.(interface {
		SetProgress(state int, value float32) bool
	})
	if !ok || state < ProgressNone || state > ProgressError {
		return false
	}

	if value != value { // Treat NaN as zero.
		value = 0
	}

	value = scalar.Clamp(value, 0, 1)

	return progress.SetProgress(state, value)
}
