//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Primary selection state and its separation from the clipboard.

package wayland

import (
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/rajveermalviya/go-wayland/wayland/client"
	primary_selection "github.com/rajveermalviya/go-wayland/wayland/unstable/primary-selection-v1"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestHostState_PrimaryAcceptMime(t *testing.T) {
	h := &hostState{}
	a := &primaryOffer{h: h}
	h.primaryAttachOffer(a)
	require.Same(t, a, h.primaryPending)

	h.primaryAcceptMime(a, "image/png")
	require.Empty(t, h.primaryMime)
	h.primaryAcceptMime(a, "UTF8_STRING")
	require.Equal(t, "UTF8_STRING", h.primaryMime)
	h.primaryAcceptMime(a, "text/plain")
	require.Equal(t, "UTF8_STRING", h.primaryMime, "the first text mime wins, as the clipboard")

	h.primarySelectOffer(a)
	require.Same(t, a, h.primaryOffer)
	require.Nil(t, h.offer, "the regular clipboard offer is untouched")
	require.Empty(t, h.offerMime)
	h.primarySelectOffer(nil)
	require.Nil(t, h.primaryOffer)
}

func TestHostState_PrimaryAttachOffer(t *testing.T) {
	h := &hostState{}
	a := &primaryOffer{h: h}
	b := &primaryOffer{h: h}
	h.primaryAttachOffer(a)
	h.primaryAcceptMime(a, "text/plain")
	h.primaryAttachOffer(b)
	require.Same(t, b, h.primaryPending)
	require.Empty(t, h.primaryMime, "a new offer drops the old mime")
}

func TestPrimaryOffer_Dispatch(t *testing.T) {
	h := &hostState{syncMode: true}
	o := &primaryOffer{h: h}
	h.primaryAttachOffer(o)

	buf := make([]byte, 16)

	const mime = "text/plain"

	client.PutUint32(buf[0:], uint32(len(mime)+1))
	copy(buf[4:], mime+"\x00")
	o.Dispatch(0, -1, buf)
	require.Equal(t, mime, h.primaryMime)
}

func TestHostState_PrimarySet(t *testing.T) {
	h := &hostState{}
	h.primarySet("ignored")
	require.Empty(t, h.primaryText)
}

func TestHostState_PrimaryPaste(t *testing.T) {
	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)

	rasm.Layout(root, ctx.RD, rasm.Tight(200, 100)).At(ctx.RD, 0, 0)

	n := rasm.Init(&textfield.TextField{})

	n.Text = "ab"
	root.Add(n)

	rasm.Layout(n, ctx.RD, rasm.Tight(200, 20)).At(ctx.RD, 0, 0)

	ctx.Configure(200, 100)

	win := &Window{ctx: ctx, open: true, rscale: 1, w: 200, h: 100}
	ctx.FocusNode(n)

	n.Edit.Anchor = -1
	n.Edit.Caret = len(n.Edit.Text)

	h := &hostState{primarySource: &primary_selection.PrimarySelectionSource{}, primaryText: "日本"}

	win.SetClipboardBudget(5)
	h.primaryPaste(win, 5, 5)
	require.Equal(t, "ab", n.Edit.Text)

	win.SetClipboardBudget(6)
	h.primaryPaste(win, 5, 5)
	require.Equal(t, "ab日本", n.Edit.Text)

	h.primaryText = ""
	h.primaryPaste(win, 5, 5)
	require.Equal(t, "ab日本", n.Edit.Text, "an empty primary selection inserts nothing")
}

func TestHostState_PrimarySendHandler(t *testing.T) {
	big := strings.Repeat("x", 1<<20)

	t.Run("primary", func(t *testing.T) {
		h := &hostState{primaryText: big}
		fd := stalledPipe(t)
		returnsPromptly(
			t,
			func() {
				h.primarySendHandler(primary_selection.PrimarySelectionSourceSendEvent{Fd: fd, MimeType: "text/plain"})
			},
		)
	})
	t.Run("drag", func(t *testing.T) {
		h := &hostState{dragText: big}
		fd := stalledPipe(t)
		returnsPromptly(t, func() { h.dragSendHandler(client.DataSourceSendEvent{Fd: fd, MimeType: "text/plain"}) })
	})
}

// stalledPipe returns a write end whose reader never drains it.
func stalledPipe(t *testing.T) int {
	t.Helper()

	var fds [2]int

	require.NoError(t, unix.Pipe(fds[:]))
	t.Cleanup(func() { _ = unix.Close(fds[0]) })

	return fds[1]
}

func returnsPromptly(t *testing.T, fn func()) {
	t.Helper()

	done := make(chan struct{})

	go func() {
		fn()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("send handler blocked on a reader that never drains")
	}
}
