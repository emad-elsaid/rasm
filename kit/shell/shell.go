// The desktop shell's API and bookkeeping; no tray/notify/progress transport.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"slices"
	"sync"

	"github.com/emad-elsaid/bui-go/kit"
)

// Desktop integration features.
const (
	ShellFeatureTray = 1 << iota
	ShellFeatureNotify
	ShellFeatureProgress
	ShellFeatureRecent
)

// Taskbar progress states.
const (
	ProgressNone = iota
	ProgressNormal
	ProgressIndeterminate
	ProgressPaused
	ProgressError
)

// MaxRecentFiles is the default number of paths retained in memory.
const MaxRecentFiles = 10

// ShellCallbacks receives events from all desktop integrations.
type ShellCallbacks struct {
	Data any
	Emit func(data any, tray *Tray, kind int, ref any, a, b float64)
}

// Tray holds the icon, tooltip and menu for one tray item.
type Tray struct {
	icon    string
	tooltip string
	menu    []kit.MenuItem
}

var shellMu sync.Mutex

var shellState = struct {
	appID       string
	cb          ShellCallbacks
	recent      []string
	recentLimit int
}{recentLimit: MaxRecentFiles}

// ShellFeatures returns zero because no desktop transport is available.
func ShellFeatures() int {
	return 0
}

// ShellSetAppID sets the application ID, ignoring empty strings.
func ShellSetAppID(id string) {
	if id == "" {
		return
	}
	shellMu.Lock()
	shellState.appID = id
	shellMu.Unlock()
}

// ShellAppID returns the application ID or an empty string if unset.
func ShellAppID() string {
	shellMu.Lock()
	defer shellMu.Unlock()

	return shellState.appID
}

// ShellSetCallbacks copies the callbacks or clears them if cb is nil.
func ShellSetCallbacks(cb *ShellCallbacks) {
	shellMu.Lock()
	defer shellMu.Unlock()
	if cb == nil {
		shellState.cb = ShellCallbacks{}

		return
	}
	shellState.cb = *cb
}

func shellEmit(tray *Tray, kind int, ref any, a, b float64) {
	shellMu.Lock()
	cb := shellState.cb
	shellMu.Unlock()
	if cb.Emit != nil {
		cb.Emit(cb.Data, tray, kind, ref, a, b)
	}
}

// NewTray returns nil because no tray transport is available.
func NewTray(icon, tooltip string) *Tray {
	return nil
}

// TraySetIcon stores the icon and returns false because it cannot be displayed.
func TraySetIcon(t *Tray, icon string) bool {
	if t == nil {
		return false
	}
	t.icon = icon

	return false
}

// TraySetTooltip stores the tooltip and returns false because it cannot be displayed.
func TraySetTooltip(t *Tray, tooltip string) bool {
	if t == nil {
		return false
	}
	t.tooltip = tooltip

	return false
}

// TraySetMenu copies the menu and returns false because it cannot be displayed.
func TraySetMenu(t *Tray, items []kit.MenuItem) bool {
	if t == nil {
		return false
	}
	kit.MenuSpecFree(t.menu)
	t.menu = kit.MenuSpecCopy(items)

	return false
}

// ShellNotify returns zero when desktop notifications are unavailable.
func ShellNotify(title, body, icon string) int {
	if ShellFeatures()&ShellFeatureNotify == 0 {
		return 0
	}
	if title == "" && body == "" {
		return 0
	}

	return 0
}

// WindowSetProgress clamps progress to [0, 1] and reports whether the host accepted it.
func WindowSetProgress(win kit.HostWindow, state int, value float32) bool {
	if win == nil || state < ProgressNone || state > ProgressError {
		return false
	}
	if value != value { // Treat NaN as zero.
		value = 0
	}
	value = kit.ClampF(value, 0, 1)
	if ShellFeatures()&ShellFeatureProgress == 0 {
		return false
	}

	return win.SetProgress(state, value)
}

// SetRecentLimit sets the number of paths to retain; nonpositive values keep all paths.
func SetRecentLimit(limit int) {
	shellMu.Lock()
	shellState.recentLimit = limit
	if limit > 0 && len(shellState.recent) > limit {
		shellState.recent = slices.Delete(shellState.recent, limit, len(shellState.recent))
	}
	shellMu.Unlock()
}

// ShellAddRecent records the path in memory and returns zero without desktop integration.
func ShellAddRecent(path string) int {
	if path == "" {
		return 0
	}
	shellMu.Lock()
	defer shellMu.Unlock()

	for i, p := range shellState.recent {
		if p == path {
			shellState.recent = append(shellState.recent[:i], shellState.recent[i+1:]...)
			break
		}
	}
	shellState.recent = slices.Insert(shellState.recent, 0, path)
	if limit := shellState.recentLimit; limit > 0 && len(shellState.recent) > limit {
		shellState.recent = slices.Delete(shellState.recent, limit, len(shellState.recent))
	}

	return 0
}

// RecentFiles is a copy of the in-memory recent list, newest first.
func RecentFiles() []string {
	shellMu.Lock()
	defer shellMu.Unlock()

	return append([]string(nil), shellState.recent...)
}

// ClearRecentFiles empties the in-memory recent list.
func ClearRecentFiles() {
	shellMu.Lock()
	shellState.recent = nil
	shellMu.Unlock()
}
