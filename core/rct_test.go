// Tests for the rect port, against the C behavior.
// SPDX-License-Identifier: GPL-3.0-or-later
package core

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewRctiSanitizes(t *testing.T) {
	r := NewRcti(10, 2, 0, 5)
	require.Equal(t, Rcti{Xmin: 2, Xmax: 10, Ymin: 0, Ymax: 5}, r)
	require.True(t, r.IsValid())
	require.Equal(t, Rctf{Xmin: 1, Xmax: 4, Ymin: 2, Ymax: 3}, NewRctf(4, 1, 3, 2))
}

func TestRctiEmptyAndValid(t *testing.T) {
	require.True(t, Rcti{0, 0, 0, 0}.IsEmpty())
	require.True(t, Rcti{5, 2, 0, 9}.IsEmpty())
	require.False(t, Rcti{0, 1, 0, 1}.IsEmpty())
	require.False(t, Rcti{5, 2, 0, 9}.IsValid())
}

func TestMinmaxGrow(t *testing.T) {
	r := InitMinmaxRcti()
	r.DoMinmax(3, 7)
	r.DoMinmax(5, -2)
	r.DoMinmax(1, 4)
	require.Equal(t, Rcti{Xmin: 1, Xmax: 5, Ymin: -2, Ymax: 7}, r)
}

func TestRctiIsect(t *testing.T) {
	a := NewRcti(0, 10, 0, 10)
	isect, ok := a.Isect(NewRcti(5, 15, 5, 15))
	require.True(t, ok)
	require.Equal(t, Rcti{5, 10, 5, 10}, isect)
	_, ok = a.Isect(NewRcti(20, 30, 20, 30))
	require.False(t, ok)
	// touching counts
	_, ok = a.Isect(NewRcti(10, 20, 10, 20))
	require.True(t, ok)
}

func TestRctiTranslateResizeUnion(t *testing.T) {
	r := NewRcti(0, 10, 0, 10)
	r.Translate(5, -5)
	require.Equal(t, NewRcti(5, 15, -5, 5), r)
	r.Resize(4, 2)
	require.Equal(t, NewRcti(8, 12, -1, 1), r)
	r.Union(NewRcti(0, 1, -10, -9))
	require.Equal(t, NewRcti(0, 12, -10, 1), r)
}

func TestRctiIsectPtInclusiveBounds(t *testing.T) {
	r := NewRcti(2, 8, 2, 8)
	require.True(t, r.IsectPt(2, 2))
	require.True(t, r.IsectPt(8, 8))
	require.False(t, r.IsectPt(1, 5))
	require.False(t, r.IsectPt(9, 5))
}

func TestRctfIsectSegment(t *testing.T) {
	r := NewRctf(0, 10, 0, 10)
	require.True(t, r.IsectSegment([2]float32{-5, 5}, [2]float32{15, 5}))    // crosses
	require.True(t, r.IsectSegment([2]float32{5, 5}, [2]float32{20, 20}))    // endpoint inside
	require.True(t, r.IsectSegment([2]float32{0, 5}, [2]float32{10, 5}))     // co-linear
	require.False(t, r.IsectSegment([2]float32{-5, -5}, [2]float32{15, -1})) // both below
	require.False(t, r.IsectSegment([2]float32{-1, -1}, [2]float32{-5, -5})) // both left
}
