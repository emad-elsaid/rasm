// The desktop shell's API and bookkeeping; no tray/notify/progress transport.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"sync"

	"github.com/emad-elsaid/bui-go/kit"
)

// Shell feature bits, BK_SHELL_*.
const (
	ShellFeatureTray = 1 << iota
	ShellFeatureNotify
	ShellFeatureProgress
	ShellFeatureRecent
)

// Taskbar progress states, BK_PROGRESS_*.
const (
	ProgressNone = iota
	ProgressNormal
	ProgressIndeterminate
	ProgressPaused
	ProgressError
)

// MaxRecentFiles caps the in-memory recent list.
const MaxRecentFiles = 10

// ShellCallbacks is BKShellCallbacks: one listener for every shell event.
type ShellCallbacks struct {
	Data any
	Emit func(data any, tray *Tray, kind int, ref any, a, b float64)
}

// Tray is BKTray: one tray icon. There is no transport, so NewTray is nil.
type Tray struct {
	icon    string
	tooltip string
	menu    []kit.MenuItem
}

var shellMu sync.Mutex

var shellState = struct {
	appID  string
	cb     ShellCallbacks
	recent []string
}{}

// ShellFeatures is BK_shell_features: no desktop transport is compiled in.
func ShellFeatures() int {
	return 0
}

// ShellSetAppID is BK_shell_set_app_id: an empty id is ignored.
func ShellSetAppID(id string) {
	if id == "" {
		return
	}
	shellMu.Lock()
	shellState.appID = id
	shellMu.Unlock()
}

// ShellAppID is bk_shell_app_id: "" before it is set.
func ShellAppID() string {
	shellMu.Lock()
	defer shellMu.Unlock()

	return shellState.appID
}

// ShellSetCallbacks is BK_shell_set_callbacks: copied, nil clears.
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

// NewTray is BK_tray_new: nil without a tray transport.
func NewTray(icon, tooltip string) *Tray {
	return nil
}

// TraySetIcon is BK_tray_set_icon: bookkeeping, but false (not shown).
func TraySetIcon(t *Tray, icon string) bool {
	if t == nil {
		return false
	}
	t.icon = icon

	return false
}

// TraySetTooltip is BK_tray_set_tooltip: bookkeeping, but false.
func TraySetTooltip(t *Tray, tooltip string) bool {
	if t == nil {
		return false
	}
	t.tooltip = tooltip

	return false
}

// TraySetMenu is BK_tray_set_menu: copied as the C does, but false.
func TraySetMenu(t *Tray, items []kit.MenuItem) bool {
	if t == nil {
		return false
	}
	kit.MenuSpecFree(t.menu)
	t.menu = kit.MenuSpecCopy(items)

	return false
}

// ShellNotify is BK_notify: 0 without a notification transport.
func ShellNotify(title, body, icon string) int {
	if ShellFeatures()&ShellFeatureNotify == 0 {
		return 0
	}
	if title == "" && body == "" {
		return 0
	}

	return 0
}

// WindowSetProgress is BK_window_set_progress; SetProgress is the host seam.
func WindowSetProgress(win kit.HostWindow, state int, value float32) bool {
	if win == nil || state < ProgressNone || state > ProgressError {
		return false
	}
	if value != value { // NaN: 0, as the C
		value = 0
	}
	value = kit.ClampF(value, 0, 1)
	if ShellFeatures()&ShellFeatureProgress == 0 {
		return false
	}

	return win.SetProgress(state, value)
}

// ShellAddRecent is BK_shell_add_recent: 0, but records the in-memory list.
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
	shellState.recent = append([]string{path}, shellState.recent...)
	if len(shellState.recent) > MaxRecentFiles {
		shellState.recent = shellState.recent[:MaxRecentFiles]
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
