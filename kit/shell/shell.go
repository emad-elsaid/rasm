// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"errors"
	"slices"
	"sync"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/internal/desktop"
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
	ProgressNone          = desktop.None
	ProgressNormal        = desktop.Normal
	ProgressIndeterminate = desktop.Indeterminate
	ProgressPaused        = desktop.Paused
	ProgressError         = desktop.Error
)

// MaxRecentFiles is the default number of paths retained in memory.
const MaxRecentFiles = 10

// ShellCallbacks receives tray activation and menu clicks on the owning host.
type ShellCallbacks struct {
	Data any
	Emit func(data any, tray *Tray, kind int, ref any, a, b float64)
}

// Tray holds the icon, tooltip and menu for one tray item.
type Tray struct {
	mu      sync.Mutex
	owner   kit.Host
	driver  trayDriver
	closed  bool
	icon    string
	tooltip string
	menu    []kit.MenuItem
}

type trayDriver interface {
	updateIcon(string) bool
	updateTooltip(string) bool
	updateMenu([]kit.MenuItem) bool
	close()
}

// shared: guards process-wide desktop preferences and callbacks.
var shellMu sync.Mutex

// shared: applications have one desktop identity and recent-file list.
var shellState = struct {
	appID       string
	cb          ShellCallbacks
	recent      []string
	recentLimit int
}{recentLimit: MaxRecentFiles}

// ShellFeatures reports available desktop transports, independently of in-memory history.
func ShellFeatures() int {
	return desktopFeatures()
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

// NewTray registers a desktop item and schedules its callbacks on the owning host.
func NewTray(owner kit.Host, icon, tooltip string) (*Tray, error) {
	if owner == nil || !owner.CanSchedule() {
		return nil, errors.New("tray requires a scheduling host")
	}
	t := &Tray{owner: owner, icon: icon, tooltip: tooltip}
	driver, err := openTray(t)
	if err != nil {
		return nil, err
	}
	t.driver = driver

	return t, nil
}

// Close unregisters the tray and discards pending callbacks before its host closes.
func (t *Tray) Close() {
	if t == nil {
		return
	}
	t.mu.Lock()
	driver := t.driver
	t.driver, t.menu, t.closed = nil, nil, true
	t.mu.Unlock()
	if driver != nil {
		driver.close()
	}
}

func (t *Tray) enqueue(fn func()) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return
	}
	t.owner.After(0, func() {
		if !t.isClosed() {
			fn()
		}
	})
}

func (t *Tray) isClosed() bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.closed
}

func (t *Tray) selectItem(item kit.MenuItem) {
	if item.Enabled == 0 || item.Text == "-" || len(item.Sub) != 0 {
		return
	}
	t.enqueue(func() {
		if item.Fn != nil {
			item.Fn(item.Data)
		}
		if !t.isClosed() {
			shellEmit(t, kit.EvClick, item.Ref, 0, 0)
		}
	})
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
func TraySetMenu(t *Tray, items []kit.MenuItem) bool {
	if t == nil {
		return false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	menu := kit.MenuSpecCopy(items)
	if t.driver == nil || !t.driver.updateMenu(menu) {
		return false
	}
	t.menu = menu

	return true
}

// ShellNotify returns zero when desktop notifications are unavailable.
func ShellNotify(title, body, icon string) int {
	if title == "" && body == "" {
		return 0
	}

	return notify(title, body, icon)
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

// ShellAddRecent records the path in memory and returns one on successful desktop registration.
func ShellAddRecent(path string) int {
	if path == "" {
		return 0
	}
	remember(path)
	if addRecent(path) {
		return 1
	}

	return 0
}

func remember(path string) {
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
