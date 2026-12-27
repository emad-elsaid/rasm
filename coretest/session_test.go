// SPDX-License-Identifier: GPL-3.0-or-later

package coretest_test

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestSession_Advance(t *testing.T) {
	s := coretest.New(rasm.Init(&column.Column{}), 100, 80)
	defer s.Close()

	start := s.Now()
	host := s.Ctx.Host

	var calls []string

	host.After(3*time.Second, func() { calls = append(calls, "last") })

	cancelled := host.After(time.Second, func() { t.Fatal("cancelled timer fired") })
	host.After(time.Second, func() {
		require.Equal(t, start.Add(time.Second), s.Ctx.Now())

		calls = append(calls, "first")

		host.After(time.Second, func() { calls = append(calls, "nested") })
	})
	host.After(time.Second, func() { calls = append(calls, "second") })
	cancelled.Stop()
	s.Advance(2 * time.Second)

	require.Equal(t, []string{"first", "second", "nested"}, calls)
	s.Advance(time.Second)
	require.Equal(t, []string{"first", "second", "nested", "last"}, calls)
	s.Frame()
	require.Equal(t, start.Add(3*time.Second), s.Now())
}
