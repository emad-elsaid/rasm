// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func trackedGenerator(done chan<- struct{}) func(string, chan<- string, <-chan struct{}) {
	return func(reply string, tokens chan<- string, stop <-chan struct{}) {
		defer close(done)

		generate(reply, tokens, stop)
	}
}

func TestStream(t *testing.T) {
	t.Run("deliver the complete generated reply once", func(t *testing.T) {
		status := text.New("", text.Opt{})
		s := coretest.New(status, 320, 80)

		defer s.Close()

		const reply = "Hello  world\nagain"

		done := make(chan struct{})
		updates := 0
		stop := stream(s.Ctx.Host, reply, trackedGenerator(done), nil, func(batch string, finished bool) {
			require.True(t, finished)
			require.Equal(t, reply, batch)
			status.SetText(batch)

			updates++
		})

		defer stop()

		<-done
		require.Zero(t, updates)
		s.Advance(time.Second / 60)
		s.Frame()
		require.Equal(t, 1, updates)
		s.Advance(time.Second)
		s.Frame()
		require.Equal(t, 1, updates)
	})

	t.Run("cancel before the first UI tick", func(t *testing.T) {
		status := text.New("", text.Opt{})
		s := coretest.New(status, 320, 80)

		defer s.Close()

		done := make(chan struct{})
		stop := stream(s.Ctx.Host, strings.Repeat("word ", 1000), trackedGenerator(done), nil, func(string, bool) {
			t.Fatal("cancelled update reached the UI")
		})
		stop()
		<-done
		s.Advance(time.Second)
		require.NotNil(t, s.Frame())
	})
	t.Run("cancel a callback already queued by the host", func(t *testing.T) {
		s := coretest.New(text.New("", text.Opt{}), 320, 80)
		defer s.Close()

		var queued func()

		host := rasm.HostFuncs{AfterFunc: func(_ time.Duration, f func()) rasm.Timer {
			queued = f

			return rasm.NoHost{}.After(0, nil)
		}}
		stop := stream(host, "cancel", generate, nil, func(string, bool) {
			t.Fatal("queued callback completed a cancelled response")
		})
		stop()
		queued()
		s.Frame()
	})
}
