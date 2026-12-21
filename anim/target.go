// SPDX-License-Identifier: GPL-3.0-or-later

package anim

// Target exposes animated properties and must be comparable, typically a pointer.
type Target interface {
	AnimationValue(prop int) (value [4]float32, unit int, ok bool)
	SetAnimationValue(prop int, value []float32, unit int)
}

// PlaybackTarget selects the player that drives its animations.
type PlaybackTarget interface {
	Target
	AnimationPlayer() *Player
}

// Tween animates a target on its own player.
func Tween(obj PlaybackTarget, tracks []Track, vars *MotionVars) *Motion {
	player, owner := playbackOwner(obj)

	return player.startTween(owner, tracks, vars)
}

// KillTarget stops matching tracks on the target's current player.
func KillTarget(obj PlaybackTarget, prop int) {
	if obj != nil {
		player, owner := playbackOwner(obj)
		player.stopTracks(owner, prop)
	}
}

func targetOwner(obj Target) Target {
	if proxy, ok := obj.(interface{ AnimationTarget() Target }); ok {
		return proxy.AnimationTarget()
	}

	return obj
}

func playbackOwner(obj PlaybackTarget) (*Player, Target) {
	owner := targetOwner(obj)
	if bound, ok := owner.(PlaybackTarget); ok {
		return bound.AnimationPlayer(), owner
	}

	return obj.AnimationPlayer(), owner
}

// Tween animates properties of a comparable target on this player.
func (p *Player) Tween(obj Target, tracks []Track, vars *MotionVars) *Motion {
	return p.startTween(targetOwner(obj), tracks, vars)
}

// KillTarget stops this player's tracks even after a target moves to another player.
func (p *Player) KillTarget(obj Target, prop int) {
	p.stopTracks(targetOwner(obj), prop)
}

// TargetLifecycle is optional for targets that own resources outside Go.
type TargetLifecycle interface {
	RetainAnimation()
	ReleaseAnimation()
}

// SetReducedMotion requests reduced motion for this player's targets.
func (p *Player) SetReducedMotion(on bool) {
	p.reduced.Store(on)
}

// ReducedMotion reports whether this player requests reduced motion.
func (p *Player) ReducedMotion() bool {
	return p.reduced.Load()
}
