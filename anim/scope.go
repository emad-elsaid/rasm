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

type scopedOwner interface {
	AnimationPlayer() Scope
}

// TargetLifecycle lets an owner retain external resources for the life of a motion.
type TargetLifecycle interface {
	RetainAnimation()
	ReleaseAnimation()
}

// Player returns the current clock for player-wide operations.
func (s Scope) Player() *Player {
	return s.scope().player
}

func (s Scope) scope() Scope {
	if owner, ok := s.owner.(scopedOwner); ok {
		return owner.AnimationPlayer()
	}

	return s
}
