// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"testing"

	"github.com/emad-elsaid/rasm/anim"
)

func BenchmarkBase_AnimationPlayer(b *testing.B) {
	root, child := InitBase(new(Base)), InitBase(new(Base))
	ctx := NewContext(root)

	defer ctx.Free()

	scope := child.AnimationPlayer()
	preset := anim.Setter(child.SetHeight).To(10).Repeat(-1)

	for b.Loop() {
		preset.Play(scope).Release()
		root.Add(child)
		root.Remove(child)
	}
}
