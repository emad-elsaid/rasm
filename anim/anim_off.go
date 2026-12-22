//go:build noanim

// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"sync/atomic"
	"time"
)

// Ease kinds.
const (
	EaseKindLinear = iota
	EaseKindPower
	EaseKindSine
	EaseKindExpo
	EaseKindCirc
	EaseKindBack
	EaseKindElastic
	EaseKindBounce
	EaseKindBezier
	EaseKindSteps
	EaseKindTable
	EaseKindSlow
	EaseKindExpoScale
	EaseKindAnticipate
	EaseKindRough
)

// How the base curve is used.
const (
	EaseIn = iota
	EaseOut
	EaseInOut
	EaseAsIs
)

// Step positions.
const (
	StepsEnd = iota
	StepsStart
	StepsNone
	StepsBoth
)

// Ease describes a curve that maps progress to an interpolated fraction.
type Ease struct {
	Kind uint8
	Mode uint8
	P    [4]float32
}

// Spring describes a damped spring and its settling thresholds.
type Spring struct {
	Stiffness float32
	Damping   float32
	Mass      float32
	Velocity  float32
	RestDelta float32
	RestSpeed float32
}

// Inertia configures velocity decay and optional spring bounds.
type Inertia struct {
	Velocity        float32
	Power           float32
	TimeConstant    time.Duration
	Min, Max        float32
	BounceStiffness float32
	BounceDamping   float32
	RestDelta       float32
}

// Units.
const (
	UnitNone = iota
	UnitPx
	UnitPercent
	UnitEm
	UnitRem
	UnitVw
	UnitVh
	UnitDeg
	UnitRad
	UnitTurn
	UnitColor
)

// Fixed property ids.
const (
	PropX = 1 + iota
	PropY
	PropZ
	PropScale
	PropScaleX
	PropScaleY
	PropRotate
	PropRotateX
	PropRotateY
	PropSkewX
	PropSkewY
	PropOpacity
	PropWidth
	PropHeight
	PropColor
	PropBackgroundColor
	PropValue
	PropFixed
)

// Motion kinds.
const (
	MotionTweenKind = iota
	MotionSpringKind
	MotionInertiaKind
)

// Overwrite modes.
const (
	OverwriteNone = iota
	OverwriteAuto
	OverwriteAll
)

// Motion events.
const (
	EvMotionStart = 1 << iota
	EvMotionUpdate
	EvMotionComplete
	EvMotionRepeat
	EvMotionReverseComplete
	EvMotionInterrupt
)

// MotionFn receives a motion and the event it triggered.
type MotionFn func(m *Motion, event int)

// Motion is an inert playback handle in noanim builds.
type Motion struct{}

// MotionVars configures playback, interpolation and callbacks for a motion.
type MotionVars struct {
	Duration    time.Duration
	Delay       time.Duration
	Repeat      int
	RepeatDelay time.Duration
	Yoyo        bool
	TimeScale   float64
	Paused      bool
	Reversed    bool
	Ease        Ease
	Kind        int
	Spring      Spring
	Inertia     Inertia
	Overwrite   int
	Immediate   bool
	On          MotionFn
	Events      int
	Cleanup     func()
}

// Track holds the keyframes and interpolation settings for one property.
type Track struct {
	Prop    int
	N       int
	NKeys   int
	Values  []float32
	Current []uint8
	Rel     []int8
	Times   []float32
	Eases   []Ease
	Unit    int
	From    bool
}

// Stagger controls how start delays are distributed across targets.
type Stagger struct {
	Each      time.Duration
	Amount    time.Duration
	From      string
	FromIndex int
	GridRows  int
	GridCols  int
	Axis      string
	Ease      Ease
}

// Available reports false in builds without the animation engine.
func Available() bool {
	return false
}

// ParseEase reports that named curves are unavailable.
func ParseEase(name string) (ease Ease, ok bool) {
	ease = Ease{}

	return ease, false
}

// Eval passes progress through unchanged.
func (e *Ease) Eval(t float32) float32 {
	return t
}

// EaseBezier returns linear easing when animations are disabled.
func EaseBezier(x1, y1, x2, y2 float32) Ease {
	return Ease{}
}

// EasePoints reports that sampled curves are unavailable.
func EasePoints(xy [][2]float32) (ease Ease, ok bool) {
	ease = Ease{}

	return ease, false
}

// EasePath reports that path curves are unavailable.
func EasePath(path string) (ease Ease, ok bool) {
	ease = Ease{}

	return ease, false
}

// EaseParser disables curve parsing when animations are disabled.
type EaseParser struct{}

// Register returns false because curve registration is disabled.
func (p *EaseParser) Register(name string, e Ease) bool {
	return false
}

// Parse reports that named curves are unavailable.
func (p *EaseParser) Parse(name string) (Ease, bool) {
	return Ease{}, false
}

// DefaultSpring returns a zero spring that settles immediately.
func DefaultSpring() Spring {
	return Spring{}
}

// SpringBounce ignores bounce and returns an immediately settled spring.
func SpringBounce(bounce float32, visualDuration time.Duration) Spring {
	return DefaultSpring()
}

// SpringDuration ignores duration and returns an immediately settled spring.
func SpringDuration(duration time.Duration, bounce, velocity, mass float32) Spring {
	return DefaultSpring()
}

// Eval returns the target position with zero velocity.
func (s *Spring) Eval(from, to float32, t time.Duration) (pos, vel float32) {
	return to, 0
}

// Settle returns zero because the spring reaches its target immediately.
func (s *Spring) Settle(from, to float32) time.Duration {
	return 0
}

// DefaultInertia stores only the initial velocity.
func DefaultInertia(velocity float32) Inertia {
	return Inertia{Velocity: velocity}
}

// Properties disables property lookup in noanim builds.
type Properties struct{}

// Prop returns zero because property lookup is disabled.
func (p *Properties) Prop(name string) int {
	return 0
}

// PropName returns an empty string for every property.
func (p *Properties) PropName(prop int) string {
	return ""
}

// ParseValue reports that animation value parsing is unavailable.
func ParseValue(text string) (value [4]float32, unit, relative int, ok bool) {
	unit = UnitNone

	return value, unit, relative, false
}

// DefaultMotionVars returns zero settings in noanim builds.
func DefaultMotionVars() MotionVars {
	return MotionVars{}
}

// ClampRepeat returns zero because playback is disabled.
func ClampRepeat(repeat float64) int {
	return 0
}

// Normalize accepts all settings without changing them.
func (v *MotionVars) Normalize() bool {
	return true
}

// MotionDefaults returns zero duration and linear easing.
func MotionDefaults(nkeys int, custom bool) (duration time.Duration, ease Ease) {
	return 0, Ease{}
}

// Add returns zero without scheduling a child.
func (tl *Motion) Add(child *Motion, pos string) time.Duration {
	return 0
}

// Label returns zero without storing a label.
func (tl *Motion) Label(name, pos string) time.Duration {
	return 0
}

// Call runs cleanup without scheduling the callback.
func (tl *Motion) Call(fn MotionFn, cleanup func(), pos string) time.Duration {
	if cleanup != nil {
		cleanup()
	}

	return 0
}

// LabelTime returns -1 because no labels are stored.
func (tl *Motion) LabelTime(name string) time.Duration {
	return -1
}

// StaggerOffsets returns zero delays for all targets.
func StaggerOffsets(s *Stagger, count int) []time.Duration {
	if count <= 0 {
		return nil
	}

	return make([]time.Duration, count)
}

// Play has no effect in noanim builds.
func (m *Motion) Play() {}

// Pause has no effect in noanim builds.
func (m *Motion) Pause() {}

// Resume has no effect in noanim builds.
func (m *Motion) Resume() {}

// Reverse has no effect in noanim builds.
func (m *Motion) Reverse() {}

// Restart has no effect in noanim builds.
func (m *Motion) Restart() {}

// Seek returns true in noanim builds.
func (m *Motion) Seek(at time.Duration) bool {
	return true
}

// SetProgress returns true in noanim builds.
func (m *Motion) SetProgress(progress float64) bool {
	return true
}

// SetTotalProgress returns true in noanim builds.
func (m *Motion) SetTotalProgress(progress float64) bool {
	return true
}

// SetTimeScale returns true in noanim builds.
func (m *Motion) SetTimeScale(scale float64) bool {
	return true
}

// Complete has no effect in noanim builds.
func (m *Motion) Complete() {}

// Kill has no effect in noanim builds.
func (m *Motion) Kill() {}

// Active returns false in noanim builds.
func (m *Motion) Active() bool {
	return false
}

// Paused returns false in noanim builds.
func (m *Motion) Paused() bool {
	return false
}

// Reversed returns false in noanim builds.
func (m *Motion) Reversed() bool {
	return false
}

// Time returns 0 in noanim builds.
func (m *Motion) Time() time.Duration {
	return 0
}

// TotalTime returns 0 in noanim builds.
func (m *Motion) TotalTime() time.Duration {
	return 0
}

// Duration returns 0 in noanim builds.
func (m *Motion) Duration() time.Duration {
	return 0
}

// TotalDuration returns 0 in noanim builds.
func (m *Motion) TotalDuration() time.Duration {
	return 0
}

// Progress returns 1.0 in noanim builds.
func (m *Motion) Progress() float64 {
	return 1.0
}

// TimeScale returns 1.0 in noanim builds.
func (m *Motion) TimeScale() float64 {
	return 1.0
}

// Velocity returns 0.0 in noanim builds.
func (m *Motion) Velocity(prop int) float32 {
	return 0.0
}

// Retain has no effect in noanim builds.
func (m *Motion) Retain() {}

// Release has no effect in noanim builds.
func (m *Motion) Release() {}

// Player is inert in noanim builds.
type Player struct{ reduced atomic.Bool }

// NewPlayer returns an inert player.
func NewPlayer() *Player {
	return &Player{}
}

// Timeline runs cleanup immediately and returns nil.
func (*Player) Timeline(vars *MotionVars) *Motion {
	if vars != nil && vars.Cleanup != nil {
		vars.Cleanup()
	}

	return nil
}

// Tick reports no playback.
func (*Player) Tick(time.Duration) bool {
	return false
}

// Active reports no playback.
func (*Player) Active() bool {
	return false
}

// ActiveFor returns false in noanim builds.
func (*Player) ActiveFor(func(Target) bool) bool {
	return false
}

// SetTimeScale ignores playback speed.
func (*Player) SetTimeScale(float64) {}

// SetLagSmoothing ignores clock adjustments.
func (*Player) SetLagSmoothing(time.Duration, time.Duration) {}

// SetHostClock ignores host timing.
func (*Player) SetHostClock(bool) {}

// HostClock reports no host timing.
func (*Player) HostClock() bool {
	return false
}

// SetClock ignores the clock.
func (*Player) SetClock(func() time.Duration) {}

// SetWake ignores wake requests.
func (*Player) SetWake(func()) {}

// Reset has no effect without playback.
func (*Player) Reset() {}

// Adopt has no effect without playback.
func (*Player) Adopt(*Player) {}

// Tween animates properties of a comparable target on this player.
func (p *Player) Tween(obj Target, tracks []Track, vars *MotionVars) *Motion {
	return p.startTween(targetOwner(obj), tracks, vars)
}

// KillTarget stops this player's tracks even after a target moves to another player.
func (p *Player) KillTarget(obj Target, prop int) {
	p.stopTracks(targetOwner(obj), prop)
}

// SetReducedMotion requests reduced motion for this player's targets.
func (p *Player) SetReducedMotion(on bool) {
	p.reduced.Store(on)
}

// ReducedMotion reports whether this player requests reduced motion.
func (p *Player) ReducedMotion() bool {
	return p.reduced.Load()
}

func (p *Player) startTween(_ Target, _ []Track, vars *MotionVars) *Motion {
	return p.Timeline(vars)
}

func (*Player) stopTracks(Target, int) {}
