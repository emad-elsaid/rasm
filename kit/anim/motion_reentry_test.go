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
	go func() {
		f()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Tick deadlocked on reentry")
	}
}

func TestAnimTickReentrantUpdateCallback(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	calls := 0
	v.Events = EvMotionUpdate
	v.On = func(m *Motion, ev int) {
		calls++
		Tick(0.5)
	}
	require.NotNil(t, Tween(o, []Track{scalarTrack(PropX, 0, 10)}, &v))
	runWithTimeout(t, func() {
		Tick(0)
		Tick(0.5)
	})
	require.Positive(t, calls)
	require.InDelta(t, 5, o.V[0], 1e-6)
}

type reentrantTarget struct{ testTarget }

func (o *reentrantTarget) SetAnimationValue(prop int, value []float32, unit int) {
	o.testTarget.SetAnimationValue(prop, value, unit)
	Tick(0.5)
}

func TestAnimTickReentrantTargetSet(t *testing.T) {
	resetAnimEngine()
	o := &reentrantTarget{}
	v := linearVars(1)
	require.NotNil(t, Tween(o, []Track{scalarTrack(PropX, 0, 10)}, &v))
	runWithTimeout(t, func() {
		Tick(0)
		Tick(0.5)
	})
	require.InDelta(t, 5, o.V[0], 1e-6)
}
