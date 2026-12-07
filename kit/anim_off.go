//go:build noanim

// The animation API without the engine (noanim): present but inert (port of anim/anim_off.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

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
type MotionFn func(m *Motion, event int, data any)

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
	Data        any
	FreeData    func(any)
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

// AnimClass is BKAnimClass.
type AnimClass struct {
	Get     func(obj any, prop int, value *[4]float32, unit *int) int
	Set     func(obj any, prop int, value []float32, n, unit int)
	Retain  func(obj any)
	Release func(obj any)
}

// AnimAvailable is BK_anim_available.
func AnimAvailable() bool { return false }

// EaseParse is BK_ease_parse.
func EaseParse(name string, rEase *Ease) bool {
	*rEase = Ease{}
	return false
}

// EaseEval is BK_ease_eval.
func EaseEval(e *Ease, t float32) float32 { return t }

// EaseKindBezier is BK_ease_bezier.
func EaseBezier(x1, y1, x2, y2 float32) Ease { return Ease{} }

// EasePoints is BK_ease_points.
func EasePoints(xy [][2]float32, rEase *Ease) bool {
	*rEase = Ease{}
	return false
}

// EasePath is BK_ease_path.
func EasePath(path string, rEase *Ease) bool {
	*rEase = Ease{}
	return false
}

// EaseRegister is BK_ease_register.
func EaseRegister(name string, e *Ease) bool { return false }

// SpringDefault is BK_spring_default.
func SpringDefault() Spring { return Spring{} }

// SpringBounce is BK_spring_bounce.
func SpringBounce(bounce, visualDuration float32) Spring { return SpringDefault() }

// SpringDuration is BK_spring_duration.
func SpringDuration(duration, bounce, velocity, mass float32) Spring { return SpringDefault() }

// SpringEval is BK_spring_eval.
func SpringEval(s *Spring, from, to float32, t float64, rPos, rVel *float32) {
	if rPos != nil {
		*rPos = to
	}
	if rVel != nil {
		*rVel = 0.0
	}
}

// SpringSettle is BK_spring_settle.
func SpringSettle(s *Spring, from, to float32) float64 { return 0.0 }

// InertiaDefault is BK_inertia_default.
func InertiaDefault(velocity float32) Inertia { return Inertia{Velocity: velocity} }

// AnimProp is BK_anim_prop.
func AnimProp(name string) int { return 0 }

// AnimPropName is BK_anim_prop_name.
func AnimPropName(prop int) string { return "" }

// AnimParseValue is BK_anim_parse_value.
func AnimParseValue(text string, rValue *[4]float32, rUnit, rRel *int) int {
	*rUnit = UnitNone
	*rRel = 0
	return 0
}

// MotionVarsDefault is BK_motion_vars_default.
func MotionVarsDefault() MotionVars { return MotionVars{} }

// MotionClampRepeat is BK_motion_clamp_repeat.
func MotionClampRepeat(repeat float64) int { return 0 }

// MotionVarsCheck is BK_motion_vars_check.
func MotionVarsCheck(v *MotionVars) bool { return true }

// MotionVarsMotionDefaults is BK_motion_vars_motion_defaults.
func MotionVarsMotionDefaults(nkeys int, custom bool, rDuration *float64, rEase *Ease) {
	*rDuration = 0.0
	*rEase = Ease{}
}

// Tween is BK_tween.
func Tween(cls *AnimClass, obj any, tracks []Track, vars *MotionVars) *Motion {
	if vars != nil && vars.FreeData != nil && vars.Data != nil {
		vars.FreeData(vars.Data)
	}
	return nil
}

// Timeline is BK_timeline.
func Timeline(vars *MotionVars) *Motion {
	if vars != nil && vars.FreeData != nil && vars.Data != nil {
		vars.FreeData(vars.Data)
	}
	return nil
}

// TimelineAdd is BK_timeline_add.
func TimelineAdd(tl, child *Motion, pos string) float64 { return 0.0 }

// TimelineLabel is BK_timeline_label.
func TimelineLabel(tl *Motion, name, pos string) float64 { return 0.0 }

// TimelineCall is BK_timeline_call.
func TimelineCall(tl *Motion, fn MotionFn, data any, freeData func(any), pos string) float64 {
	if freeData != nil && data != nil {
		freeData(data)
	}
	return 0.0
}

// TimelineLabelTime is BK_timeline_label_time.
func TimelineLabelTime(tl *Motion, name string) float64 { return -1.0 }

// StaggerOffsets is BK_stagger.
func StaggerOffsets(s *Stagger, count int) []float64 {
	if count <= 0 {
		return nil
	}
	return make([]float64, count)
}

// MotionPlay is BK_motion_play.
func MotionPlay(m *Motion) {}

// MotionPause is BK_motion_pause.
func MotionPause(m *Motion) {}

// MotionResume is BK_motion_resume.
func MotionResume(m *Motion) {}

// MotionReverse is BK_motion_reverse.
func MotionReverse(m *Motion) {}

// MotionRestart is BK_motion_restart.
func MotionRestart(m *Motion) {}

// MotionSeek is BK_motion_seek.
func MotionSeek(m *Motion, time float64) bool { return true }

// MotionSetProgress is BK_motion_set_progress.
func MotionSetProgress(m *Motion, progress float64) bool { return true }

// MotionSetTotalProgress is BK_motion_set_total_progress.
func MotionSetTotalProgress(m *Motion, progress float64) bool { return true }

// MotionSetTimeScale is BK_motion_set_time_scale.
func MotionSetTimeScale(m *Motion, scale float64) bool { return true }

// MotionComplete is BK_motion_complete.
func MotionComplete(m *Motion) {}

// MotionKill is BK_motion_kill.
func MotionKill(m *Motion) {}

// MotionIsActive is BK_motion_is_active.
func MotionIsActive(m *Motion) bool { return false }

// MotionPaused is BK_motion_paused.
func MotionPaused(m *Motion) bool { return false }

// MotionReversed is BK_motion_reversed.
func MotionReversed(m *Motion) bool { return false }

// MotionTime is BK_motion_time.
func MotionTime(m *Motion) float64 { return 0.0 }

// MotionTotalTime is BK_motion_total_time.
func MotionTotalTime(m *Motion) float64 { return 0.0 }

// MotionDuration is BK_motion_duration.
func MotionDuration(m *Motion) float64 { return 0.0 }

// MotionTotalDuration is BK_motion_total_duration.
func MotionTotalDuration(m *Motion) float64 { return 0.0 }

// MotionProgress is BK_motion_progress.
func MotionProgress(m *Motion) float64 { return 1.0 }

// MotionTimeScale is BK_motion_time_scale.
func MotionTimeScale(m *Motion) float64 { return 1.0 }

// MotionVelocity is BK_motion_velocity.
func MotionVelocity(m *Motion, prop int) float32 { return 0.0 }

// MotionRetain is BK_motion_retain.
func MotionRetain(m *Motion) {}

// MotionRelease is BK_motion_release.
func MotionRelease(m *Motion) {}

// AnimTick is BK_anim_tick.
func AnimTick(now float64) bool { return false }

// AnimActive is BK_anim_active.
func AnimActive() bool { return false }

// AnimSetReducedMotion is BK_anim_set_reduced_motion.
func AnimSetReducedMotion(on bool) {}

// AnimReducedMotion is BK_anim_reduced_motion.
func AnimReducedMotion() bool { return false }

// AnimSetTimeScale is BK_anim_set_time_scale.
func AnimSetTimeScale(scale float64) {}

// AnimSetLagSmoothing is BK_anim_set_lag_smoothing.
func AnimSetLagSmoothing(threshold, adjusted float64) {}

// AnimKillTarget is BK_anim_kill_target.
func AnimKillTarget(obj any, prop int) {}

// AnimSetHostClock is BK_anim_set_host_clock.
func AnimSetHostClock(on bool) {}

// AnimSetClock is BK_anim_set_clock.
func AnimSetClock(now func() float64) {}

// AnimHostClock is BK_anim_host_clock.
func AnimHostClock() bool { return false }

// AnimSetWake is BK_anim_set_wake.
func AnimSetWake(wake func(any), data any) {}

// AnimExit is BK_anim_exit.
func AnimExit() {}

// AnimNode is BK_anim_node.
var AnimNode = AnimClass{}

// AnimNodeHas is BK_anim_node_has.
func AnimNodeHas(node *Node, prop, n int) bool { return false }
