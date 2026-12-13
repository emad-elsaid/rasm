//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func runWithTimeout(t *testing.T, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { f(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("AnimTick deadlocked on reentry")
	}
}

func TestAnimTickReentrantUpdateCallback(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	calls := 0
	v.Events = EvMotionUpdate
	v.On = func(m *Motion, ev int, data any) {
		calls++
		AnimTick(0.5)
	}
	require.NotNil(t, Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v))
	runWithTimeout(t, func() {
		AnimTick(0)
		AnimTick(0.5)
	})
	require.Positive(t, calls)
	require.InDelta(t, 5, o.V[0], 1e-6)
}

func TestAnimTickReentrantClassSet(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	cls := testTargetClass()
	set := cls.Set
	cls.Set = func(obj any, prop int, value []float32, n, unit int) {
		set(obj, prop, value, n, unit)
		AnimTick(0.5)
	}
	v := linearVars(1)
	require.NotNil(t, Tween(cls, o, []Track{scalarTrack(PropX, 0, 10)}, &v))
	runWithTimeout(t, func() {
		AnimTick(0)
		AnimTick(0.5)
	})
	require.InDelta(t, 5, o.V[0], 1e-6)
}
