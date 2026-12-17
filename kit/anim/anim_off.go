//go:build noanim

// The animation API without the engine (noanim): present but inert (port of anim/anim_off.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package anim

// Ease kinds (BK_EASE_*).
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
)

// How the base curve is used (BK_EASE_*).
const (
	EaseIn = iota
	EaseOut
	EaseInOut
	EaseAsIs
)

// Step positions (BK_STEPS_*).
const (
	StepsEnd = iota
	StepsStart
	StepsNone
	StepsBoth
)

// EasePoolMax is BK_EASE_POOL_MAX.
const EasePoolMax = 65535

// Ease is BKEase.
type Ease struct {
	Kind  uint8
	Mode  uint8
	Table uint16
	P     [4]float32
}

// Spring is BKSpring.
type Spring struct {
	Stiffness float32
	Damping   float32
	Mass      float32
	Velocity  float32
	RestDelta float32
	RestSpeed float32
}

// Inertia is BKInertia.
type Inertia struct {
	Velocity        float32
	Power           float32
	TimeConstant    float32
	Min, Max        float32
	BounceStiffness float32
	BounceDamping   float32
	RestDelta       float32
}

// Units (BK_UNIT_*).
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

// Fixed property ids (BK_PROP_*).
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

// Motion kinds (BK_MOTION_*_KIND).
const (
	MotionTweenKind = iota
	MotionSpringKind
	MotionInertiaKind
)

// Overwrite modes (BK_OVERWRITE_*).
const (
	OverwriteNone = iota
	OverwriteAuto
	OverwriteAll
)

// Motion events (BK_EV_MOTION_*).
const (
	EvMotionStart = 1 << iota
	EvMotionUpdate
	EvMotionComplete
	EvMotionRepeat
	EvMotionReverseComplete
	EvMotionInterrupt
)

// MaxMotionRepeat is BK_MOTION_MAX_REPEAT.
const MaxMotionRepeat = 1000000

// MaxMotionTime is BK_MOTION_MAX_TIME.
const MaxMotionTime = 1e9

// MotionFn is BKMotionFn.
type MotionFn func(m *Motion, event int)

// Motion is BKMotion; without the engine there are none.
type Motion struct{}

// MotionVars is BKMotionVars.
type MotionVars struct {
	Duration    float64
	Delay       float64
	Repeat      int
	RepeatDelay float64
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

// Track is BKTrack.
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

// Stagger is BKStagger.
type Stagger struct {
	Each      float64
	Amount    float64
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

// EasePoints is BK_ease_points.
func EasePoints(xy [][2]float32) (ease Ease, ok bool) {
	ease = Ease{}

	return ease, false
}

// EasePath is BK_ease_path.
func EasePath(path string) (ease Ease, ok bool) {
	ease = Ease{}

	return ease, false
}

// EaseRegister is BK_ease_register.
func EaseRegister(name string, e *Ease) bool {
	return false
}

// DefaultSpring is BK_spring_default.
func DefaultSpring() Spring {
	return Spring{}
}

// SpringBounce is BK_spring_bounce.
func SpringBounce(bounce, visualDuration float32) Spring {
	return DefaultSpring()
}

// SpringDuration is BK_spring_duration.
func SpringDuration(duration, bounce, velocity, mass float32) Spring {
	return DefaultSpring()
}

// Eval returns the target position with zero velocity.
func (s *Spring) Eval(from, to float32, t float64) (pos, vel float32) {
	return to, 0
}

// Settle returns zero because the spring reaches its target immediately.
func (s *Spring) Settle(from, to float32) float64 {
	return 0.0
}

// DefaultInertia is BK_inertia_default.
func DefaultInertia(velocity float32) Inertia {
	return Inertia{Velocity: velocity}
}

// Prop is BK_anim_prop.
func Prop(name string) int {
	return 0
}

// PropName is BK_anim_prop_name.
func PropName(prop int) string {
	return ""
}

// ParseValue is BK_anim_parse_value.
func ParseValue(text string) (value [4]float32, unit, relative int, ok bool) {
	unit = UnitNone

	return value, unit, relative, false
}

// DefaultMotionVars is BK_motion_vars_default.
func DefaultMotionVars() MotionVars {
	return MotionVars{}
}

// ClampRepeat is BK_motion_clamp_repeat.
func ClampRepeat(repeat float64) int {
	return 0
}

// Normalize is BK_motion_vars_check.
func (v *MotionVars) Normalize() bool {
	return true
}

// MotionDefaults is BK_motion_vars_motion_defaults.
func MotionDefaults(nkeys int, custom bool) (duration float64, ease Ease) {
	return 0, Ease{}
}

// Tween runs cleanup immediately and returns nil.
func Tween(obj Target, tracks []Track, vars *MotionVars) *Motion {
	if vars != nil && vars.Cleanup != nil {
		vars.Cleanup()
	}

	return nil
}

// Timeline runs cleanup immediately and returns nil.
func Timeline(vars *MotionVars) *Motion {
	if vars != nil && vars.Cleanup != nil {
		vars.Cleanup()
	}

	return nil
}

// Add is BK_timeline_add.
func (tl *Motion) Add(child *Motion, pos string) float64 {
	return 0.0
}

// Label is BK_timeline_label.
func (tl *Motion) Label(name, pos string) float64 {
	return 0.0
}

// Call runs cleanup without scheduling the callback.
func (tl *Motion) Call(fn MotionFn, cleanup func(), pos string) float64 {
	if cleanup != nil {
		cleanup()
	}

	return 0.0
}

// LabelTime is BK_timeline_label_time.
func (tl *Motion) LabelTime(name string) float64 {
	return -1.0
}

// StaggerOffsets returns zero delays for all targets.
func StaggerOffsets(s *Stagger, count int) []float64 {
	if count <= 0 {
		return nil
	}

	return make([]float64, count)
}

// Play is BK_motion_play.
func (m *Motion) Play() {}

// Pause is BK_motion_pause.
func (m *Motion) Pause() {}

// Resume is BK_motion_resume.
func (m *Motion) Resume() {}

// Reverse is BK_motion_reverse.
func (m *Motion) Reverse() {}

// Restart is BK_motion_restart.
func (m *Motion) Restart() {}

// Seek is BK_motion_seek.
func (m *Motion) Seek(time float64) bool {
	return true
}

// SetProgress is BK_motion_set_progress.
func (m *Motion) SetProgress(progress float64) bool {
	return true
}

// SetTotalProgress is BK_motion_set_total_progress.
func (m *Motion) SetTotalProgress(progress float64) bool {
	return true
}

// SetTimeScale is BK_motion_set_time_scale.
func (m *Motion) SetTimeScale(scale float64) bool {
	return true
}

// Complete is BK_motion_complete.
func (m *Motion) Complete() {}

// Kill is BK_motion_kill.
func (m *Motion) Kill() {}

// Active is BK_motion_is_active.
func (m *Motion) Active() bool {
	return false
}

// Paused is BK_motion_paused.
func (m *Motion) Paused() bool {
	return false
}

// Reversed is BK_motion_reversed.
func (m *Motion) Reversed() bool {
	return false
}

// Time is BK_motion_time.
func (m *Motion) Time() float64 {
	return 0.0
}

// TotalTime is BK_motion_total_time.
func (m *Motion) TotalTime() float64 {
	return 0.0
}

// Duration is BK_motion_duration.
func (m *Motion) Duration() float64 {
	return 0.0
}

// TotalDuration is BK_motion_total_duration.
func (m *Motion) TotalDuration() float64 {
	return 0.0
}

// Progress is BK_motion_progress.
func (m *Motion) Progress() float64 {
	return 1.0
}

// TimeScale is BK_motion_time_scale.
func (m *Motion) TimeScale() float64 {
	return 1.0
}

// Velocity is BK_motion_velocity.
func (m *Motion) Velocity(prop int) float32 {
	return 0.0
}

// Retain is BK_motion_retain.
func (m *Motion) Retain() {}

// Release is BK_motion_release.
func (m *Motion) Release() {}

// Tick is BK_anim_tick.
func Tick(now float64) bool {
	return false
}

// Active is BK_anim_active.
func Active() bool {
	return false
}

// SetReducedMotion is BK_anim_set_reduced_motion.
func SetReducedMotion(on bool) {}

// ReducedMotion is BK_anim_reduced_motion.
func ReducedMotion() bool {
	return false
}

// SetTimeScale is BK_anim_set_time_scale.
func SetTimeScale(scale float64) {}

// SetLagSmoothing is BK_anim_set_lag_smoothing.
func SetLagSmoothing(threshold, adjusted float64) {}

// KillTarget is BK_anim_kill_target.
func KillTarget(obj Target, prop int) {}

// SetHostClock is BK_anim_set_host_clock.
func SetHostClock(on bool) {}

// SetClock is BK_anim_set_clock.
func SetClock(now func() float64) {}

// HostClock is BK_anim_host_clock.
func HostClock() bool {
	return false
}

// SetWake is BK_anim_set_wake.
func SetWake(wake func()) {}

// Exit is BK_anim_exit.
func Exit() {}
