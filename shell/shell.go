// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"errors"
	"slices"
	"sync"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/desktop"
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

// Callbacks receives tray activation and menu clicks on the owning host.
type Callbacks struct {
	Data any
	Emit func(data any, tray *Tray, kind int, ref any, a, b float64)
}

// Tray holds the icon, tooltip and menu for one tray item.
type Tray struct {
	mu      sync.Mutex
	session *Session
	owner   rasm.Host
	driver  trayDriver
	closed  bool
	icon    string
	tooltip string
	menu    []rasm.MenuItem
}

type trayDriver interface {
	updateIcon(string) bool
	updateTooltip(string) bool
	updateMenu([]rasm.MenuItem) bool
	close()
}

// Session owns an application's desktop identity, tray callbacks and history; its zero value is ready to use.
type Session struct {
	mu          sync.Mutex
	appID       string
	cb          Callbacks
	recent      []string
	recentLimit int
}

// Features reports available desktop transports, independently of in-memory history.
func Features() int {
	return desktopFeatures()
}

// SetAppID sets the application ID, ignoring empty strings.
func (s *Session) SetAppID(id string) {
	if id == "" {
		return
	}

	s.mu.Lock()

	s.appID = id
	s.mu.Unlock()
}

// AppID returns the application ID or an empty string if unset.
func (s *Session) AppID() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.appID
}

// SetCallbacks copies the callbacks or clears them if cb is nil.
func (s *Session) SetCallbacks(cb *Callbacks) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if cb == nil {
		s.cb = Callbacks{}

		return
	}

	s.cb = *cb
}

// NewTray registers a desktop item and schedules its callbacks on the owning host.
func (s *Session) NewTray(owner rasm.Host, icon, tooltip string) (*Tray, error) {
	if owner == nil || !owner.CanSchedule() {
		return nil, errors.New("tray requires a scheduling host")
	}

	t := &Tray{session: s, owner: owner, icon: icon, tooltip: tooltip}

	driver, err := openTray(t)
	if err != nil {
		t.Close()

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

func (t *Tray) emit(kind int, ref any, a, b float64) {
	t.session.mu.Lock()

	cb := t.session.cb
	t.session.mu.Unlock()

	if cb.Emit != nil {
		cb.Emit(cb.Data, t, kind, ref, a, b)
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

func (t *Tray) selectItem(item rasm.MenuItem) {
	if item.Enabled == 0 || item.Text == "-" || len(item.Sub) != 0 {
		return
	}

	t.enqueue(func() {
		if item.Fn != nil {
			item.Fn(item.Data)
		}

		if !t.isClosed() {
			t.emit(rasm.EvClick, item.Ref, 0, 0)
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
func TraySetMenu(t *Tray, items []rasm.MenuItem) bool {
	if t == nil {
		return false
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	menu := rasm.MenuSpecCopy(items)
	if t.driver == nil || !t.driver.updateMenu(menu) {
		return false
	}

	t.menu = menu

	return true
}

// Notify returns zero when desktop notifications are unavailable.
func (s *Session) Notify(title, body, icon string) int {
	if title == "" && body == "" {
		return 0
	}

	return notifyDesktop(s.AppID(), title, body, icon)
}

// WindowSetProgress clamps progress to [0, 1] and reports whether the host accepted it.
func WindowSetProgress(win rasm.HostWindow, state int, value float32) bool {
	if win == nil || state < ProgressNone || state > ProgressError {
		return false
	}

	if value != value { // Treat NaN as zero.
		value = 0
	}

	value = rasm.ClampF(value, 0, 1)

	return win.SetProgress(state, value)
}

// SetRecentLimit sets the number of paths to retain; nonpositive values keep all paths.
func (s *Session) SetRecentLimit(limit int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if limit <= 0 {
		limit = -1
	}

	s.recentLimit = limit
	s.trimRecent()
}

// AddRecent records the path in memory and returns one on successful desktop registration.
func (s *Session) AddRecent(path string) int {
	if path == "" {
		return 0
	}

	s.remember(path)

	if addRecentFile(s.AppID(), path) {
		return 1
	}

	return 0
}

// RecentFiles returns a copy of the in-memory recent list, newest first.
func (s *Session) RecentFiles() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.recent)
}

// ClearRecentFiles empties the in-memory recent list.
func (s *Session) ClearRecentFiles() {
	s.mu.Lock()

	s.recent = nil
	s.mu.Unlock()
}

func (s *Session) remember(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if i := slices.Index(s.recent, path); i >= 0 {
		s.recent = slices.Delete(s.recent, i, i+1)
	}

	s.recent = slices.Insert(s.recent, 0, path)
	s.trimRecent()
}

func (s *Session) trimRecent() {
	limit := s.recentLimit
	if limit == 0 {
		limit = MaxRecentFiles
	}

	if limit > 0 && len(s.recent) > limit {
		s.recent = slices.Delete(s.recent, limit, len(s.recent))
	}
}
