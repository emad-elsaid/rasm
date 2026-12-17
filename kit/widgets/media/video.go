// Video widget plugin: the "video" class and its transport controls.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package media

import (
	"strconv"

	"github.com/emad-elsaid/bui-go/kit"
)

// Measure is video_measure: the source's size, else 300x150.
func (w *Video) Measure(rd *kit.Renderer) (int, int) {
	n := w.BaseWidget()
	if w, h, ok := n.ImageSize(); ok {
		return w, h
	}

	return kit.IRound(300 * rd.Px()), kit.IRound(150 * rd.Px())
}

// videoControlsRects is video_controls_rects.
func videoControlsRects(n *kit.Node) (button, scrub, sound kit.Rect, ok bool) {
	v := n.Video()
	rd := kit.RendererOf(n)
	uu, pad := rd.Unit(), max(2, rd.Unit()/5)
	if v == nil || !v.ControlsOn() || n.H < uu+2*pad || n.W < 3*uu {
		return button, scrub, sound, false
	}

	y := n.Y + n.H - uu - pad
	sw := 0
	if v.HasAudio() && n.W >= 4*uu {
		sw = uu + pad
	}

	button = kit.R(n.X+pad, y, uu, uu)
	scrub = kit.R(n.X+2*pad+uu, y, n.W-3*pad-uu-sw, uu)
	sound = kit.R(n.X+n.W-pad-uu, y, 0, uu)
	if sw != 0 {
		sound = kit.R(n.X+n.W-pad-uu, y, uu, uu)
	}

	return button, scrub, sound, true
}

// videoFormatTime is video_format_time.
func videoFormatTime(t float64) string {
	s := max(0, int(t))
	sec := s % 60
	if sec < 10 {
		return strconv.Itoa(s/60) + ":0" + strconv.Itoa(sec)
	}

	return strconv.Itoa(s/60) + ":" + strconv.Itoa(sec)
}

// Draw is video_draw.
func (video *Video) Draw(rd *kit.Renderer) {
	n := video.BaseWidget()
	box := [4]float32{float32(n.X), float32(n.Y), float32(n.W), float32(n.H)}
	rd.DrawNodeImageFit(n, n.ImageFit, 0, box, kit.AlphaOr(n, 1, 0.5))
	rb, rs, ra, ok := videoControlsRects(n)
	if !ok {
		return
	}
	v := n.Video()
	state := v.State()
	st := 0
	if !n.Enabled() {
		st = kit.STDisabled
	}
	col := kit.WidgetState(&rd.Theme.Regular, st)
	rd.WidgetBut(&col, rb, 0, kit.CnrAll)
	scrubbing, resume := v.Scrubbing()
	playing := state == kit.VideoPlaying || (scrubbing && resume)
	name := "PLAY"
	if playing {
		name = "PAUSE"
	}
	rd.Icon(kit.IconsLookup(name), float32(rb.Xmin)+float32(rb.W())*0.5,
		float32(rb.Ymin)+float32(rb.H())*0.5, &col.Text, 1, 0)
	dur, t := v.Duration(), v.Time()
	sel := 0
	if scrubbing {
		sel = kit.STSelect
	}
	col = kit.WidgetState(&rd.Theme.Numslider, sel)
	factor := float32(0)
	if dur > 0 {
		factor = float32(kit.ClampD(t/dur, 0, 1))
	}
	rd.WidgetNumslider(&col, &rs, 0, kit.CnrAll, factor)
	rd.TextIn(rs, videoFormatTime(t)+" / "+videoFormatTime(dur), col.Text, kit.AlignCenter, false)
	if ra.W() > 0 {
		col = kit.WidgetState(&rd.Theme.Regular, st)
		rd.WidgetBut(&col, ra, 0, kit.CnrAll)
		icon := "PLAY_SOUND"
		if v.Muted() {
			icon = "MUTE_IPO_ON"
		}
		rd.Icon(kit.IconsLookup(icon), float32(ra.Xmin)+float32(ra.W())*0.5,
			float32(ra.Ymin)+float32(ra.H())*0.5, &col.Text, 1, 0)
	}
}

// videoScrubTo is video_scrub_to.
func videoScrubTo(n *kit.Node, x int) {
	_, rs, _, ok := videoControlsRects(n)
	v := n.Video()
	dur := v.Duration()
	if ok && dur > 0 {
		f := float64(x-rs.Xmin) / float64(max(1, rs.W()))
		v.Seek(kit.ClampD(f, 0, 1) * dur)
	}
}

// videoPress is video_press.
func videoPress(n *kit.Node, e *kit.InputEvent) int {
	v := n.Video()
	rb, rs, ra, ok := videoControlsRects(n)
	if v == nil || !ok || !n.Enabled() {
		return 0
	}
	if ra.W() > 0 && ra.Inside(e.X, e.Y) {
		v.SetMuted(!v.Muted())

		return 1
	}
	if rb.Inside(e.X, e.Y) {
		if v.State() == kit.VideoPlaying {
			v.Pause()
		} else {
			v.Play()
		}

		return 1
	}
	if rs.Inside(e.X, e.Y) {
		v.SetScrubbing(true, v.State() == kit.VideoPlaying)
		v.Pause()
		videoScrubTo(n, e.X)

		return 1
	}

	return 0
}

// Drag is video_drag.
func (w *Video) Drag(e *kit.InputEvent) int {
	n := w.BaseWidget()
	v := n.Video()
	if scrubbing, _ := v.Scrubbing(); v != nil && scrubbing {
		videoScrubTo(n, e.X)
	}

	return 1
}

// Release is video_release.
func (w *Video) Release(_ *kit.InputEvent) int {
	n := w.BaseWidget()
	v := n.Video()
	if scrubbing, resume := v.Scrubbing(); v != nil && scrubbing {
		v.SetScrubbing(false, resume)
		if resume {
			v.Play()
		}
	}

	return 1
}

// videoKey is video_key: Space toggles playback.
func videoKey(n *kit.Node, e *kit.InputEvent) int {
	v := n.Video()
	if v == nil || !v.ControlsOn() || !kit.KeysymIs(e.Keysym, "space") {
		return 0
	}
	if v.State() == kit.VideoPlaying {
		v.Pause()
	} else {
		v.Play()
	}

	return 1
}

// Video shows video frames with optional playback controls.
type Video struct{ kit.Base }

// Press handles play, pause, seek and mute on enabled controls.
func (w *Video) Press(e *kit.InputEvent) int {
	n := w.BaseWidget()

	return videoPress(n, e)
}

// Key toggles playback on Space when controls are shown.
func (w *Video) Key(e *kit.InputEvent) int {
	n := w.BaseWidget()

	return videoKey(n, e)
}

// WidgetInfo exposes the player as interactive video content.
func (*Video) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "video", A11yRole: kit.RoleVideo, Flags: kit.ClsInteractive}
}
