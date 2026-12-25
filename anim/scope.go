// SPDX-License-Identifier: GPL-3.0-or-later

package anim

// Clock selects either a player or an owner on that player.
type Clock interface {
	scope() Scope
}

// Scope groups playback by owner for visibility and cancellation.
type Scope struct {
	player *Player
	owner  any
}

// ClockOwner supplies the current player for a movable owner.
type ClockOwner interface {
	AnimationClock() *Player
}

// TargetLifecycle lets an owner retain external resources for the life of a motion.
type TargetLifecycle interface {
	RetainAnimation()
	ReleaseAnimation()
}

// Follow resolves the owner's current player each time the scope is used.
func Follow(owner ClockOwner) Scope {
	return Scope{owner: owner}
}

// Player returns the current clock for player-wide operations.
func (s Scope) Player() *Player {
	return s.scope().player
}

// CancelKey cancels matching motions of a non-nil owner, including retained handles.
func (s Scope) CancelKey(key any) {
	s = s.scope()
	if s.player != nil && key != nil {
		s.player.cancelOwned(s.owner, key)
	}
}

func (s Scope) scope() Scope {
	if s.player == nil {
		if owner, ok := s.owner.(ClockOwner); ok {
			return owner.AnimationClock().For(owner)
		}
	}

	return s
}
