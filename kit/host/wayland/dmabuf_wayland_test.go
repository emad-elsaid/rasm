//go:build linux && !js

// linux-dmabuf tests: wire encoding, feedback parsing, and a live udmabuf buffer.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"encoding/binary"
	"math/rand"
	"testing"
	"time"
	"unsafe"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

var dmaLE = binary.LittleEndian

func dmaWords(b []byte) []uint32 {
	out := make([]uint32, len(b)/4)
	for i := range out {
		out[i] = dmaLE.Uint32(b[i*4:])
	}

	return out
}

func TestEncodeDmabufCreateParams(t *testing.T) {
	require.Equal(t, []uint32{5, 12<<16 | 1, 9}, dmaWords(encodeDmabufCreateParams(5, 9)))
	mod := uint64(0x0123456789abcdef)
	add := encodeDmabufAdd(9, 2, dmabufPlane{FD: 7, Offset: 64, Stride: 256}, mod)
	require.Equal(t, []uint32{9, 28<<16 | 1, 2, 64, 256, 0x01234567, 0x89abcdef}, dmaWords(add))
	imm := encodeDmabufCreateImmed(9, 11, 64, 48, drmFormatARGB8888, 0)
	require.Equal(t, []uint32{9, 28<<16 | 3, 11, 64, 48, 0x34325241, 0}, dmaWords(imm))
}

func dmaArr(b []byte) []byte {
	out := make([]byte, 4, 4+len(b)+3)
	dmaLE.PutUint32(out, uint32(len(b)))

	out = append(out, b...)
	for len(out)%4 != 0 {
		out = append(out, 0)
	}

	return out
}

func dmaTableFD(t *testing.T, entries []dmabufTableEntry, trunc int) (int, uint32) {
	t.Helper()
	fd, err := unix.MemfdCreate("table", unix.MFD_CLOEXEC)
	require.NoError(t, err)

	b := make([]byte, len(entries)*16)
	for i, e := range entries {
		binary.NativeEndian.PutUint32(b[i*16:], e.Fourcc)
		binary.NativeEndian.PutUint64(b[i*16+8:], e.Modifier)
	}
	size := uint32(len(b))
	if trunc >= 0 {
		b = b[:trunc]
	}
	_, err = unix.Write(fd, b)
	require.NoError(t, err)

	return fd, size
}

func dmaFdClosed(fd int) bool {
	_, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0)

	return err == unix.EBADF
}

func dmaU32(v uint32) []byte {
	return dmaLE.AppendUint32(nil, v)
}

func dmaIdx(i ...uint16) []byte {
	b := make([]byte, 2*len(i))
	for k, v := range i {
		binary.NativeEndian.PutUint16(b[k*2:], v)
	}

	return dmaArr(b)
}

func dmaDev(v uint64) []byte {
	return dmaArr(binary.NativeEndian.AppendUint64(nil, v))
}

func TestHostState_DmabufFormats(t *testing.T) {
	t.Run("DmabufFormatsFiltered", func(t *testing.T) {
		h := &hostState{dmabuf: &dmabufGlobal{version: 4, feedback: newDmabufFeedback(nil)}}
		fb := h.dmabuf.feedback
		fd, size := dmaTableFD(t, []dmabufTableEntry{{0x3231564e, 0}, {drmFormatXRGB8888, 2}}, -1)

		fb.Dispatch(1, fd, dmaU32(size))
		fb.Dispatch(5, -1, dmaIdx(0, 1))
		fb.Dispatch(3, -1, nil)
		fb.Dispatch(0, -1, nil)

		require.Equal(t, []dmabufFormat{{drmFormatXRGB8888, []uint64{2}}}, h.dmabufFormats())
		_, ok := h.dmabufMainDevice()
		require.True(t, ok)
		require.Nil(t, (&hostState{}).dmabufFormats())
	})

	t.Run("DmabufV3Modifiers", func(t *testing.T) {
		d := &dmabufGlobal{version: 3}
		ev := func(f uint32, hi, lo uint32) []byte { return append(append(dmaU32(f), dmaU32(hi)...), dmaU32(lo)...) }
		d.Dispatch(0, -1, dmaU32(drmFormatARGB8888))
		d.Dispatch(1, -1, ev(drmFormatARGB8888, 0, 0))
		d.Dispatch(1, -1, ev(drmFormatARGB8888, 0x01000000, 1))
		d.Dispatch(1, -1, ev(drmFormatARGB8888, 0, 0))
		d.Dispatch(1, -1, ev(drmFormatXRGB8888, 0x00ffffff, 0xffffffff))
		h := &hostState{dmabuf: d}
		require.Equal(t, []dmabufFormat{
			{drmFormatARGB8888, []uint64{0, 0x0100000000000001}},
			{drmFormatXRGB8888, []uint64{drmModInvalid}},
		}, h.dmabufFormats())

		d2 := &dmabufGlobal{version: 2}
		d2.Dispatch(0, -1, dmaU32(drmFormatXRGB8888))
		require.Equal(
			t,
			[]dmabufFormat{{drmFormatXRGB8888, []uint64{drmModInvalid}}},
			(&hostState{dmabuf: d2}).dmabufFormats(),
		)
	})

	t.Run("WaylandDmabufDiscoveryLive", func(t *testing.T) {
		liveHost(t)
		win := liveDmabufWindow(t)
		h := win.host
		if h.dmabuf == nil {
			t.Skip("no zwp_linux_dmabuf_v1")
		}
		fm := h.dmabufFormats()
		devn, ok := h.dmabufMainDevice()
		t.Logf("dmabuf v%d main device %#x (%v) formats %+v", h.dmabuf.version, devn, ok, fm)
		require.NotEmpty(t, fm)

		for _, f := range fm {
			require.NotEmpty(t, f.Modifiers)
		}
		if h.dmabuf.version >= 4 {
			require.True(t, ok)
			require.NotEmpty(t, h.dmabuf.feedback.trancheList())
		}
		require.NoError(t, h.err())
	})
}

func TestDmabufGlobal_Dispatch(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	objs := []wl.Dispatcher{
		&dmabufGlobal{version: 3},
		&dmabufGlobal{version: 4},
		newDmabufFeedback(nil),
		&dmabufParams{h: &hostState{}},
	}

	for range 2000 {
		data := make([]byte, rng.Intn(40))
		rng.Read(data)
		if len(data) >= 4 && rng.Intn(2) == 0 {
			dmaLE.PutUint32(data, uint32(rng.Intn(24)))
		}
		fd, err := unix.MemfdCreate("fuzz", unix.MFD_CLOEXEC)
		require.NoError(t, err)
		_, _ = unix.Write(fd, make([]byte, rng.Intn(64)))
		o := objs[rng.Intn(len(objs))]
		op := uint32(rng.Intn(9))
		require.NotPanics(t, func() { o.Dispatch(op, fd, data) })
		_, isFB := o.(*dmabufFeedback)
		if isFB && op == 1 {
			require.True(t, dmaFdClosed(fd))
		} else {
			_ = unix.Close(fd)
		}
	}
}

func TestHostState_DmabufCreate(t *testing.T) {
	t.Run("DmabufCreateNoGlobal", func(t *testing.T) {
		for _, modifier := range []uint64{drmModLinear, drmModInvalid} {
			_, err := (&hostState{}).dmabufCreate(8, 8, drmFormatARGB8888, modifier, []dmabufPlane{{FD: 3}})
			require.Error(t, err)
		}

		h := &hostState{dmabuf: &dmabufGlobal{}}
		_, err := h.dmabufCreate(0, 8, drmFormatARGB8888, 0, []dmabufPlane{{FD: 3}})
		require.Error(t, err)
		_, err = h.dmabufCreate(8, 8, drmFormatARGB8888, 0, nil)
		require.Error(t, err)
	})

	t.Run("WaylandDmabufBufferLive", func(t *testing.T) {
		liveHost(t)
		win := liveDmabufWindow(t)
		h := win.host
		if h.dmabuf == nil {
			t.Skip("no zwp_linux_dmabuf_v1")
		}
		const w, hgt = 64, 64
		var bufs [2]*wl.Buffer
		var released [2]bool

		for i := range bufs {
			fd := udmabuf(t, w*hgt*4)
			defer func() { _ = unix.Close(fd) }()
			b, err := h.dmabufCreate(w, hgt, drmFormatXRGB8888, drmModLinear, []dmabufPlane{{FD: fd, Stride: w * 4}})
			require.NoError(t, err)
			bufs[i] = b
			b.SetReleaseHandler(func(wl.BufferReleaseEvent) { released[i] = true })
		}
		pump := func(what string, cond func() bool) {
			t.Helper()
			deadline := time.Now().Add(liveWait)

			for !cond() {
				require.NoError(t, h.err(), what)
				require.True(t, time.Now().Before(deadline), "timeout: "+what)
				win.Pump()
				time.Sleep(2 * time.Millisecond)
			}
		}

		for i, b := range bufs {
			framed := false
			cb, err := win.surface.Frame()
			require.NoError(t, err)
			cb.SetDoneHandler(func(wl.CallbackDoneEvent) { framed = true })
			require.NoError(t, win.surface.Attach(b, 0, 0))
			require.NoError(t, win.surface.DamageBuffer(0, 0, w, hgt))
			require.NoError(t, win.surface.Commit())
			pump("frame callback", func() bool { return framed })
			if i == 1 {
				pump("release of the replaced buffer", func() bool { return released[0] })
			}
		}
		require.NoError(t, h.err())
	})
}

type udmabufCreate struct {
	memfd, flags uint32
	offset, size uint64
}

const udmabufCreateIoctl = 0x40187542

// udmabuf makes a linear dmabuf of size bytes, or skips when /dev/udmabuf is unusable.
func udmabuf(t *testing.T, size int) int {
	t.Helper()
	dfd, err := unix.Open("/dev/udmabuf", unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		t.Skipf("udmabuf unusable: %v", err)
	}
	defer func() { _ = unix.Close(dfd) }()
	mfd, err := unix.MemfdCreate("udma", unix.MFD_CLOEXEC|unix.MFD_ALLOW_SEALING)
	require.NoError(t, err)
	defer func() { _ = unix.Close(mfd) }()
	require.NoError(t, unix.Ftruncate(mfd, int64(size)))
	_, err = unix.FcntlInt(uintptr(mfd), unix.F_ADD_SEALS, unix.F_SEAL_SHRINK)
	require.NoError(t, err)

	c := udmabufCreate{memfd: uint32(mfd), size: uint64(size)}
	r, _, e := unix.Syscall(unix.SYS_IOCTL, uintptr(dfd), udmabufCreateIoctl, uintptr(unsafe.Pointer(&c)))
	if e != 0 {
		t.Skipf("UDMABUF_CREATE: %v", e)
	}

	return int(r)
}

func liveDmabufWindow(t *testing.T) *Window {
	t.Helper()
	t.Setenv("BUI_UI_SCALE", "1")
	win, err := NewWindow("dmabuf test", kit.NewContext(column.New(column.Opt{})), 64, 64)
	require.NoError(t, err)
	t.Cleanup(win.Free)
	win.Show()
	win.RenderNow()

	return win
}

func TestDmabufParams_Dispatch(t *testing.T) {
	h := &hostState{}
	var got *wl.Buffer
	var ok, called bool
	p := &dmabufParams{h: h, done: func(b *wl.Buffer, k bool) { got, ok, called = b, k, true }}

	p.Dispatch(0, -1, dmaU32(0xff000001))
	require.True(t, called)
	require.True(t, ok)
	require.Equal(t, uint32(0xff000001), got.ID())
	require.Same(t, got, h.srvBufs[0xff000001])

	h.dmabufBufDestroy(got)
	require.Empty(t, h.srvBufs)

	called = false
	p = &dmabufParams{h: h, done: func(b *wl.Buffer, k bool) { got, ok, called = b, k, true }}
	p.Dispatch(1, -1, nil)
	require.True(t, called)
	require.False(t, ok)
	require.Nil(t, got)
	require.NoError(t, h.err(), "an async failed is not a display error")

	p = &dmabufParams{h: h, done: func(*wl.Buffer, bool) { t.Fatal("short created must not complete") }}
	p.Dispatch(0, -1, []byte{1})
	imm := &dmabufParams{h: h}
	imm.Dispatch(1, -1, nil)
	require.Error(t, h.err(), "create_immed failed stays a display error")
}

func TestEncodeDmabufCreate(t *testing.T) {
	require.Equal(
		t,
		[]uint32{9, 24<<16 | 2, 64, 48, 0x34325241, 0},
		dmaWords(encodeDmabufCreate(9, 64, 48, drmFormatARGB8888, 0)),
	)
}
