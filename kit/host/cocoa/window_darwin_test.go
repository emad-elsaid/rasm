//go:build integration && !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"os"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	field "github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/stretchr/testify/require"
)

var onMain = make(chan func())

func TestMain(m *testing.M) {
	done := make(chan int)
	go func() { done <- m.Run() }()

	for {
		select {
		case f := <-onMain:
			f()
		case status := <-done:
			os.Exit(status)
		}
	}
}

func TestNewWindow(t *testing.T) {
	mode := os.Getenv(selection.RendererEnv)
	if mode == "" {
		mode = selection.Software
		t.Setenv(selection.RendererEnv, mode)
	}
	done := make(chan struct{})
	var err error
	var opened, presented, resized, moved, vetoed, closed, restored, fired, canceled bool
	var composed, committed, replaced bool
	onMain <- func() {
		defer close(done)
		input := field.New("", "", field.Opt{})
		ctx := kit.NewContext(input)
		defer ctx.Free()
		prev := ctx.Host
		var w *Window
		w, err = NewWindow("AppKit smoke", ctx, 240, 160)
		if err != nil {
			return
		}
		defer pool()()
		defer w.Free()
		w.Show()
		w.RunFor(100 * time.Millisecond)
		opened = w.IsOpen() && w.Handle() != 0 && get[bool](w.id, "isVisible")
		presented = w.Frames() > 0 && w.RendererName() == mode && w.GPUErr() == nil
		if mode == selection.Metal {
			presented = presented && w.raster.SinkAttached() && send(w.metalLayer, "superlayer") == w.layer
		} else {
			presented = presented && send(w.layer, "contents") != 0
		}
		w.SetSize(320, 200)
		w.After(0, func() { canceled = true }).Stop()
		w.After(time.Millisecond, func() { fired = true })
		w.RunFor(100 * time.Millisecond)
		resized = w.raster.Width() == int(320*w.scale) && w.raster.Height() == int(200*w.scale)
		resized = resized && w.RendererName() == mode && w.GPUErr() == nil
		e := send(class("NSEvent"), "mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:",
			5, point{12, 20}, 0, 0.0, int(w.Handle()), 0, 1, 0, float32(0))
		send(w.view, "mouseMoved:", e)
		moved = ctx.PointerX == int(12*w.scale) && ctx.PointerY == int(180*w.scale)-1
		ctx.FocusNode(input)
		send(w.view, "setMarkedText:selectedRange:replacementRange:", str("にほ"), textRange{Location: 2}, textRange{})
		composed = ctx.ImeComposing() && get[textRange](w.view, "markedRange").Length == 2
		send(w.view, "insertText:replacementRange:", str("日本"), textRange{})
		committed = !ctx.ImeComposing() && input.Edit != nil && input.Edit.Text == "日本"
		ctx.Render(w.raster, w.width, w.height, true)
		caret := get[rect](w.view, "firstRectForCharacterRange:actualRange:", textRange{}, 0)
		send(w.view, "insertText:replacementRange:", str("語"), textRange{1, 1})
		replaced = committed && caret.H > 0 && input.Edit.Text == "日語" && get[textRange](w.view, "selectedRange").Location == 2
		w.SetCallbacks(kit.WindowCallbacks{OnClose: func(any, kit.HostWindow) bool { return false }})
		send(w.id, "performClose:", 0)
		vetoed = w.IsOpen()
		w.SetCallbacks(kit.WindowCallbacks{})
		send(w.id, "performClose:", 0)
		closed = !w.IsOpen()
		w.Free()
		restored = ctx.Host == prev
	}
	<-done
	require.NoError(t, err)
	require.True(t, opened, "visible window")
	require.True(t, presented, "layer image")
	require.True(t, resized, "resized framebuffer")
	require.True(t, moved, "native mouse event")
	require.True(t, composed, "marked text")
	require.True(t, committed, "committed text")
	require.True(t, replaced, "IME caret and replacement range")
	require.True(t, vetoed, "close veto")
	require.True(t, closed, "native close")
	require.True(t, restored, "previous host")
	require.True(t, fired, "timer")
	require.False(t, canceled, "stopped timer")
}
