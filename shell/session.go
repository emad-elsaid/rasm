// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"errors"
	"slices"
	"sync"

	"github.com/emad-elsaid/rasm"
)

// Session owns an application's desktop identity, tray callbacks and history; its zero value is ready to use.
type Session struct {
	mu          sync.Mutex
	appID       string
	cb          Callbacks
	recent      []string
	recentLimit int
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

// Notify returns zero when desktop notifications are unavailable.
func (s *Session) Notify(title, body, icon string) int {
	if title == "" && body == "" {
		return 0
	}

	return notifyDesktop(s.AppID(), title, body, icon)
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
