// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestStream(t *testing.T) {
	t.Run("cancel before the first UI tick", func(t *testing.T) {
		status := label.New("", label.Opt{})
		s := coretest.New(status, 320, 80)
		defer s.Close()
		stop := stream(s.Ctx.Host, strings.Repeat("word ", 1000), nil, func(string, bool) {
			t.Fatal("cancelled update reached the UI")
		})
		stop()
		s.Advance(time.Second)
		require.NotNil(t, s.Frame())
	})
	t.Run("cancel a callback already queued by the host", func(t *testing.T) {
		s := coretest.New(label.New("", label.Opt{}), 320, 80)
		defer s.Close()
		var queued func()
		host := kit.HostFuncs{AfterFunc: func(_ time.Duration, f func()) kit.Timer {
			queued = f

			return kit.NoHost{}.After(0, nil)
		}}
		stop := stream(host, "cancel", nil, func(string, bool) {
			t.Fatal("queued callback completed a cancelled response")
		})
		stop()
		queued()
		s.Frame()
	})
}
