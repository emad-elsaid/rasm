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
	if w, h, ok := kit.NodeImageSize(n); ok {
		return w, h
	}
	return kit.IRound(300 * rd.Px()), kit.IRound(150 * rd.Px())
}

// videoControlsRects is video_controls_rects.
func videoControlsRects(n *kit.Node) (button, scrub, sound kit.Rect, ok bool) {
	v := kit.NodeVideo(n)
	rd := kit.RendererOf(n)
	uu, pad := rd.Unit(), max(2, rd.Unit()/5)
	if v == nil || !kit.VideoControlsOn(v) || n.H < uu+2*pad || n.W < 3*uu {
		return button, scrub, sound, false
	}
	y := n.Y + n.H - uu - pad
	sw := 0
	if kit.VideoHasAudio(v) && n.W >= 4*uu {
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
	v := kit.NodeVideo(n)
	state := kit.VideoState(v)
	st := 0
	if !n.Enabled() {
		st = kit.STDisabled
	}
	var col kit.WCol
	kit.WidgetState(&col, &rd.Theme.Regular, st)
	rd.WidgetBut(&col, rb, 0, kit.CnrAll)
	scrubbing, resume := kit.VideoScrubbing(v)
	playing := state == kit.VideoPlaying || (scrubbing && resume)
	name := "PLAY"
	if playing {
		name = "PAUSE"
	}
	rd.Icon(kit.IconsLookup(name), float32(rb.Xmin)+float32(rb.W())*0.5,
		float32(rb.Ymin)+float32(rb.H())*0.5, &col.Text, 1, 0)
	dur, t := kit.VideoDuration(v), kit.VideoTime(v)
	sel := 0
	if scrubbing {
		sel = kit.STSelect
	}
	kit.WidgetState(&col, &rd.Theme.Numslider, sel)
	factor := float32(0)
	if dur > 0 {
		factor = float32(kit.ClampD(t/dur, 0, 1))
	}
	rd.WidgetNumslider(&col, &rs, 0, kit.CnrAll, factor)
	rd.TextIn(rs, videoFormatTime(t)+" / "+videoFormatTime(dur), col.Text, kit.AlignCenter, false)
	if ra.W() > 0 {
		kit.WidgetState(&col, &rd.Theme.Regular, st)
		rd.WidgetBut(&col, ra, 0, kit.CnrAll)
		icon := "PLAY_SOUND"
		if kit.VideoMuted(v) {
			icon = "MUTE_IPO_ON"
		}
		rd.Icon(kit.IconsLookup(icon), float32(ra.Xmin)+float32(ra.W())*0.5,
			float32(ra.Ymin)+float32(ra.H())*0.5, &col.Text, 1, 0)
	}
}

// videoScrubTo is video_scrub_to.
func videoScrubTo(n *kit.Node, x int) {
	_, rs, _, ok := videoControlsRects(n)
	v := kit.NodeVideo(n)
	dur := kit.VideoDuration(v)
	if ok && dur > 0 {
		f := float64(x-rs.Xmin) / float64(max(1, rs.W()))
		kit.VideoSeek(v, kit.ClampD(f, 0, 1)*dur)
	}
}

// videoPress is video_press.
func videoPress(n *kit.Node, e *kit.InputEvent) int {
	v := kit.NodeVideo(n)
	rb, rs, ra, ok := videoControlsRects(n)
	if v == nil || !ok || !n.Enabled() {
		return 0
	}
	if ra.W() > 0 && ra.Inside(e.X, e.Y) {
		kit.VideoSetMuted(v, !kit.VideoMuted(v))
		return 1
	}
	if rb.Inside(e.X, e.Y) {
		if kit.VideoState(v) == kit.VideoPlaying {
			kit.VideoPause(v)
		} else {
			kit.VideoPlay(v)
		}
		return 1
	}
	if rs.Inside(e.X, e.Y) {
		kit.VideoSetScrubbing(v, true, kit.VideoState(v) == kit.VideoPlaying)
		kit.VideoPause(v)
		videoScrubTo(n, e.X)
		return 1
	}
	return 0
}

// Drag is video_drag.
func (w *Video) Drag(e *kit.InputEvent) int {
	n := w.BaseWidget()
	v := kit.NodeVideo(n)
	if scrubbing, _ := kit.VideoScrubbing(v); v != nil && scrubbing {
		videoScrubTo(n, e.X)
	}
	return 1
}

// Release is video_release.
func (w *Video) Release(_ *kit.InputEvent) int {
	n := w.BaseWidget()
	v := kit.NodeVideo(n)
	if scrubbing, resume := kit.VideoScrubbing(v); v != nil && scrubbing {
		kit.VideoSetScrubbing(v, false, resume)
		if resume {
			kit.VideoPlay(v)
		}
	}
	return 1
}

// videoKey is video_key: Space toggles playback.
func videoKey(n *kit.Node, e *kit.InputEvent) int {
	v := kit.NodeVideo(n)
	if v == nil || !kit.VideoControlsOn(v) || !kit.KeysymIs(e.Keysym, "space") {
		return 0
	}
	if kit.VideoState(v) == kit.VideoPlaying {
		kit.VideoPause(v)
	} else {
		kit.VideoPlay(v)
	}
	return 1
}

type Video struct{ kit.Base }

func (w *Video) Press(e *kit.InputEvent) int {
	n := w.BaseWidget()
	return videoPress(n, e)
}
func (w *Video) Key(e *kit.InputEvent) int {
	n := w.BaseWidget()
	return videoKey(n, e)
}

func (*Video) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "video", A11yRole: kit.RoleVideo, Flags: kit.ClsInteractive}
}
