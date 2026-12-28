//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// linux-dmabuf tests: wire encoding, feedback parsing, and a live udmabuf buffer.

package wayland

import (
	"encoding/binary"
	"errors"
	"math"
	"math/rand/v2"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

type udmabufCreate struct {
	memfd, flags uint32
	offset, size uint64
}

// dmaFake is a presenter with dmabuf methods that fail on demand.
type dmaFake struct {
	fakeSource

	err error
}

const udmabufCreateIoctl = 0x40187542

const modXTiled = 0x100000000000001

func TestEncodeDmabufCreateParams(t *testing.T) {
	require.Equal(t, []uint32{5, 12<<16 | 1, 9}, dmaWords(encodeDmabufCreateParams(5, 9)))

	mod := uint64(0x0123456789abcdef)
	add := encodeDmabufAdd(9, 2, dmabufPlane{FD: 7, Offset: 64, Stride: 256}, mod)
	require.Equal(t, []uint32{9, 28<<16 | 1, 2, 64, 256, 0x01234567, 0x89abcdef}, dmaWords(add))

	imm := encodeDmabufCreateImmed(9, 11, 64, 48, drmFormatARGB8888, 0)
	require.Equal(t, []uint32{9, 28<<16 | 3, 11, 64, 48, 0x34325241, 0}, dmaWords(imm))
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

		require.True(t, h.dmabufOffer().HasMain)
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

	if !coretest.Live {
		return
	}

	t.Run("WaylandDmabufDiscoveryLive", func(t *testing.T) {
		liveHost(t)

		win := liveDmabufWindow(t)
		h := win.host

		if h.dmabuf == nil {
			t.Fatal("no zwp_linux_dmabuf_v1")
		}

		fm := h.dmabufFormats()
		offer := h.dmabufOffer()
		t.Logf("dmabuf v%d main device %#x (%v) formats %+v", h.dmabuf.version, offer.Main, offer.HasMain, fm)
		require.NotEmpty(t, fm)

		for _, f := range fm {
			require.NotEmpty(t, f.Modifiers)
		}

		if h.dmabuf.version >= 4 {
			require.True(t, offer.HasMain)
			require.NotEmpty(t, offer.Tranches)
		}

		require.NoError(t, h.err())
	})
}

func TestDmabufGlobal_Dispatch(t *testing.T) {
	rng := rand.NewChaCha8([32]byte{1})
	objs := []client.Dispatcher{
		&dmabufGlobal{version: 3},
		&dmabufGlobal{version: 4},
		newDmabufFeedback(nil),
		&dmabufParams{h: &hostState{}},
	}

	for range 2000 {
		data := make([]byte, rng.Uint64()%40)
		_, err := rng.Read(data)
		require.NoError(t, err)

		if len(data) >= 4 && rng.Uint64()%2 == 0 {
			binary.LittleEndian.PutUint32(data, uint32(rng.Uint64()%24))
		}

		fd, err := unix.MemfdCreate("fuzz", unix.MFD_CLOEXEC)
		require.NoError(t, err)

		_, _ = unix.Write(fd, make([]byte, rng.Uint64()%64))

		o := objs[rng.Uint64()%uint64(len(objs))]
		op := uint32(rng.Uint64() % 9)

		require.NotPanics(t, func() { o.Dispatch(op, fd, data) })

		_, isFB := o.(*dmabufFeedback)
		if isFB && op == 1 {
			require.True(t, dmaFdClosed(fd))
		} else {
			_ = unix.Close(fd)
		}
	}
}

func TestHostState_DmabufCreateAsync(t *testing.T) {
	t.Run("DmabufCreateNoGlobal", func(t *testing.T) {
		probe := &dmabufSet{w: 8, h: 8}
		planes := []dmabufPlane{{FD: 3}}

		for _, modifier := range []uint64{drmModLinear, drmModInvalid} {
			err := (&hostState{}).dmabufCreateAsync(probe, drmFormatARGB8888, modifier, planes, nil)
			require.Error(t, err)
		}

		h := &hostState{dmabuf: &dmabufGlobal{}}
		require.Error(t, h.dmabufCreateAsync(probe, drmFormatARGB8888, 0, nil, nil))

		probe.w = 0
		require.Error(t, h.dmabufCreateAsync(probe, drmFormatARGB8888, 0, planes, nil))
	})

	if !coretest.Live {
		return
	}

	t.Run("WaylandDmabufBufferLive", func(t *testing.T) {
		liveHost(t)

		win := liveDmabufWindow(t)
		h := win.host

		if h.dmabuf == nil {
			t.Fatal("no zwp_linux_dmabuf_v1")
		}

		const w, hgt = 64, 64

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

		plane := func() dmabufPlane {
			fd := udmabuf(t, w*hgt*4)
			t.Cleanup(func() { _ = unix.Close(fd) })

			return dmabufPlane{FD: fd, Stride: w * 4}
		}
		probe := &dmabufSet{w: w, h: hgt}

		var first *client.Buffer

		created, accepted, released := false, false, false
		done := func(b *client.Buffer, ok bool) {
			first, accepted, created = b, ok, true
		}
		require.NoError(t, h.dmabufCreateAsync(probe, drmFormatXRGB8888, drmModLinear, []dmabufPlane{plane()}, done))
		pump("buffer creation", func() bool { return created })
		require.True(t, accepted)
		require.NotNil(t, first)

		defer h.dmabufBufDestroy(first)

		first.SetReleaseHandler(func(client.BufferReleaseEvent) { released = true })

		second := immediateBuffer(t, h, w, hgt, plane())
		defer func() { _ = second.Destroy() }()

		for _, b := range []*client.Buffer{first, second} {
			framed := false
			cb, err := win.surface.Frame()
			require.NoError(t, err)
			cb.SetDoneHandler(func(client.CallbackDoneEvent) { framed = true })
			require.NoError(t, win.surface.Attach(b, 0, 0))
			require.NoError(t, win.surface.DamageBuffer(0, 0, w, hgt))
			require.NoError(t, win.surface.Commit())
			pump("frame callback", func() bool { return framed })
		}

		pump("release of the replaced buffer", func() bool { return released })
		require.NoError(t, h.err())
	})
}

func TestDmabufParams_Dispatch(t *testing.T) {
	h := &hostState{}

	var (
		got        *client.Buffer
		ok, called bool
	)

	p := &dmabufParams{h: h, done: func(b *client.Buffer, k bool) { got, ok, called = b, k, true }}

	p.Dispatch(0, -1, dmaU32(0xff000001))
	require.True(t, called)
	require.True(t, ok)
	require.Equal(t, uint32(0xff000001), got.ID())
	require.Same(t, got, h.srvBufs[0xff000001])

	h.dmabufBufDestroy(got)
	require.Empty(t, h.srvBufs)

	called = false
	p = &dmabufParams{h: h, done: func(b *client.Buffer, k bool) { got, ok, called = b, k, true }}
	p.Dispatch(1, -1, nil)
	require.True(t, called)
	require.False(t, ok)
	require.Nil(t, got)
	require.NoError(t, h.err(), "an async failed is not a display error")

	p = &dmabufParams{h: h, done: func(*client.Buffer, bool) { t.Fatal("short created must not complete") }}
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

func TestDmabufNegotiate(t *testing.T) {
	const igpu, dgpu = 0xe280, 0x2280

	feedback := func(main uint64, tr ...dmabufTranche) dmabufOffer {
		return dmabufOffer{Main: main, HasMain: true, Tranches: tr}
	}

	tests := []struct {
		name  string
		offer dmabufOffer
		vk    []gpu.DmabufFormat
		devs  []uint64
		mods  []uint64
		match string
		err   error
	}{
		{
			"tiled before linear in tranche order",
			feedback(igpu, dmabufTranche{Device: igpu, Formats: dmaFmts(drmModLinear, modXTiled, 7)}),
			vkFmts(modXTiled, drmModLinear, 9),
			[]uint64{igpu},
			[]uint64{modXTiled, drmModLinear},
			"main", nil,
		},
		{
			"two tranches keep order",
			feedback(
				igpu,
				dmabufTranche{Device: igpu, Formats: dmaFmts(7)},
				dmabufTranche{Device: igpu, Formats: dmaFmts(modXTiled)},
			),
			vkFmts(modXTiled, 7),
			[]uint64{igpu},
			[]uint64{7, modXTiled},
			"main",
			nil,
		},
		{
			"linear only",
			feedback(igpu, dmabufTranche{Device: igpu, Formats: dmaFmts(drmModLinear)}),
			vkFmts(drmModLinear, modXTiled),
			[]uint64{igpu},
			[]uint64{drmModLinear},
			"main", nil,
		},
		{
			"empty intersection",
			feedback(igpu, dmabufTranche{Device: igpu, Formats: dmaFmts(5)}),
			vkFmts(modXTiled),
			[]uint64{igpu},
			nil, "", errNoCommonMod,
		},
		{
			"invalid modifier is not usable",
			dmabufOffer{Tranches: []dmabufTranche{{Formats: dmaFmts(drmModInvalid)}}},
			vkFmts(drmModInvalid, modXTiled), nil, nil, "", errNoCommonMod,
		},

		{
			"hybrid: only a tranche on the Vulkan device",
			feedback(igpu,
				dmabufTranche{Device: igpu, Formats: dmaFmts(modXTiled)},
				dmabufTranche{Device: dgpu, Formats: dmaFmts(modXTiled, 3)}),
			vkFmts(3, modXTiled),
			[]uint64{dgpu},
			[]uint64{modXTiled, 3},
			"tranche", nil,
		},
		{
			"hybrid mismatch without a matching tranche",
			feedback(igpu, dmabufTranche{Device: igpu, Formats: dmaFmts(modXTiled)}),
			vkFmts(modXTiled),
			[]uint64{dgpu},
			nil, "", errDeviceMismatch,
		},
		{
			"primary node matches too",
			feedback(igpu, dmabufTranche{Device: igpu, Formats: dmaFmts(modXTiled)}),
			vkFmts(modXTiled),
			[]uint64{0xe200, igpu},
			[]uint64{modXTiled},
			"main", nil,
		},
		{
			"no feedback and unknown Vulkan devices",
			dmabufOffer{Tranches: []dmabufTranche{{Formats: dmaFmts(modXTiled)}}},
			vkFmts(modXTiled), nil,
			[]uint64{modXTiled},
			"unknown", nil,
		},

		{
			"compositor has no ARGB8888",
			feedback(
				igpu,
				dmabufTranche{
					Device:  igpu,
					Formats: []dmabufFormat{{Fourcc: drmFormatXRGB8888, Modifiers: []uint64{modXTiled}}},
				},
			),
			vkFmts(modXTiled),
			[]uint64{igpu},
			nil,
			"",
			errNoCompDmabuf,
		},
		{
			"Vulkan has no ARGB8888", feedback(igpu, dmabufTranche{Device: igpu, Formats: dmaFmts(modXTiled)}),
			[]gpu.DmabufFormat{{Fourcc: drmFormatXRGB8888, Modifiers: []uint64{modXTiled}}},
			[]uint64{igpu},
			nil, "", errNoExport,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mods, match, err := dmabufNegotiate(tc.offer, tc.vk, tc.devs)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.mods, mods)
			require.Equal(t, tc.match, match)
		})
	}

	t.Run("linear-only offer", func(t *testing.T) {
		o := feedback(igpu, dmabufTranche{Device: igpu, Formats: dmaFmts(drmModLinear)})
		mods, _, err := dmabufNegotiate(o, vkFmts(modXTiled, drmModLinear), []uint64{igpu})
		require.NoError(t, err)
		require.Equal(t, []uint64{drmModLinear}, mods)

		_, _, err = dmabufNegotiate(o, vkFmts(modXTiled), []uint64{igpu})
		require.ErrorIs(t, err, errNoCommonMod)
	})
}

func TestDmabufSet_RecordDamage(t *testing.T) {
	s := &dmabufSet{}
	s.recordDamage(0, rasm.Pixels(0, 0, 100, 100))
	s.recordDamage(1, rasm.Pixels(2, 3, 5, 4))
	s.recordDamage(2, rasm.Pixels(20, 10, 2, 3))
	require.Equal(t, rasm.Pixels(2, 3, 20, 10), s.missed[0])
	require.Equal(t, rasm.Pixels(20, 10, 2, 3), s.missed[1])
	require.Empty(t, s.missed[2])
}

func TestDmabufSet_Acquire(t *testing.T) {
	a, b, c := &client.Buffer{}, &client.Buffer{}, &client.Buffer{}
	s := &dmabufSet{bufs: []*client.Buffer{a, b, c}, busy: make([]bool, 3), last: -1}
	win := &Window{dma: s}
	h := &hostState{syncMode: true}

	order := make([]int, 0, 3)

	for range 3 {
		i := s.acquire()

		order = append(order, i)
		s.busy[i], s.last = true, i
	}

	require.Equal(t, []int{0, 1, 2}, order)
	require.Equal(t, -1, s.acquire())
	h.bufferRelease(win, b)
	require.Equal(t, []bool{true, false, true}, s.busy)
	require.Equal(t, 1, s.acquire())
}

func TestHostState_DmaEnsure(t *testing.T) {
	t.Run("SinkWithoutDamageHookUsesReadback", func(t *testing.T) {
		h := &hostState{dmabuf: &dmabufGlobal{}}
		win := &Window{host: h, raster: gpu.NewRaster(8, 8)}
		src := &dmaFake{}

		src.sink = gpu.NewCommandBuffer()
		win.attachGPU("custom", src)

		defer win.teardownGPU()

		require.True(t, win.dmaOff)
		require.Nil(t, h.dmaEnsure(win, 8, 8))
		require.True(t, win.raster.SinkAttached())
	})

	t.Run("FirstFrameTimeoutDefersCallbacksAndFallsBack", func(t *testing.T) {
		t.Setenv(dmabufEnv, "1")

		h := &hostState{dmabuf: &dmabufGlobal{}, queue: make(chan queuedEvent, 2)}
		src := &dmaFake{}
		probe := &dmabufSet{w: 8, h: 8, pending: 1, bufs: make([]*client.Buffer, 1)}
		win := &Window{host: h, backend: src, dma: probe}

		order := make([]int, 0, 3)

		h.post(func() { order = append(order, 1) })
		h.post(func() { order = append(order, 2) })

		start := time.Now()

		require.Nil(t, h.dmaEnsure(win, 8, 8))
		require.GreaterOrEqual(t, time.Since(start), 3*time.Second)
		require.Empty(t, order)
		require.Same(t, probe, win.dma)
		require.False(t, win.GPUZeroCopy())

		win.frames = 1
		h.dmaCreated(win, src, probe, 0, &client.Buffer{}, true)
		require.True(t, win.GPUZeroCopy())
		require.True(t, win.renderPending)

		h.post(func() { order = append(order, 3) })
		h.processQueue()
		require.Equal(t, []int{1, 2, 3}, order)
	})

	t.Run("DmaEnsureWithoutGlobalReadsBack", func(t *testing.T) {
		win := &Window{host: &hostState{}, backend: &dmaFake{}}
		require.Nil(t, win.host.dmaEnsure(win, 8, 8))
		require.True(t, win.dmaOff)
		require.False(t, win.GPUZeroCopy())
		require.Contains(t, win.dmaInfo, errNoDmabufGlobal.Error())
		require.Contains(t, win.GPUInfo(), "readback")
	})

	t.Run("DmaEnsureEnvDisables", func(t *testing.T) {
		t.Setenv(dmabufEnv, "0")

		win := &Window{host: &hostState{dmabuf: &dmabufGlobal{}}, backend: &dmaFake{}}
		require.Nil(t, win.host.dmaEnsure(win, 8, 8))
		require.Contains(t, win.dmaInfo, errDmabufDisabled.Error())
	})
}

func TestHostState_DmaDemote(t *testing.T) {
	boom := errors.New("device lost")
	win := &Window{host: &hostState{}, backend: &dmaFake{}, zeroCopy: true}
	win.host.dmaDemote(win, boom)
	require.False(t, win.GPUZeroCopy())
	require.Contains(t, win.GPUInfo(), boom.Error())
	require.True(t, win.full)
	require.True(t, win.dmaOff)
	require.True(t, win.renderPending)
}

func TestHostState_PresentDmabuf(t *testing.T) {
	t.Run("PresentDmabufAfterTeardownSkips", func(t *testing.T) {
		win := &Window{host: &hostState{}}
		require.NoError(t, win.host.presentDmabuf(win, &dmabufSet{}, 0))
	})

	t.Run("DmabufPresentCloseStress", func(t *testing.T) {
		win := &Window{host: &hostState{}, backend: &dmaFake{}}

		var wg sync.WaitGroup

		wg.Add(2)

		go func() {
			defer wg.Done()

			for range 1000 {
				if err := win.host.presentDmabuf(win, &dmabufSet{}, 0); err != nil {
					t.Error(err)

					return
				}
			}
		}()
		go func() {
			defer wg.Done()

			for range 1000 {
				win.mu.Lock()

				win.backend = nil
				win.mu.Unlock()
				win.mu.Lock()

				win.backend = &dmaFake{}
				win.mu.Unlock()
			}
		}()

		wg.Wait()
	})
}

func dmaWords(b []byte) []uint32 {
	out := make([]uint32, len(b)/4)
	for i := range out {
		out[i] = binary.LittleEndian.Uint32(b[i*4:])
	}

	return out
}

func encodeDmabufCreateImmed(paramsID, bufferID uint32, w, h int, fourcc, flags uint32) []byte {
	return encode(paramsID, 3, bufferID, coordinate(w), coordinate(h), fourcc, flags)
}

func dmaArr(b []byte) []byte {
	n := len(b)
	if n > math.MaxUint16 {
		panic("oversized Wayland array")
	}

	out := make([]byte, 4, 4+len(b)+3)
	binary.LittleEndian.PutUint32(out, uint32(n))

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

	n := len(b)
	if int64(n) > math.MaxUint32 {
		t.Fatal("oversized DMA table")

		return -1, 0
	}

	size := uint32(n)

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
	return binary.LittleEndian.AppendUint32(nil, v)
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

func immediateBuffer(t *testing.T, h *hostState, w, height int, plane dmabufPlane) *client.Buffer {
	t.Helper()

	ctx := h.dmabuf.Context()
	p := &dmabufParams{h: h}
	ctx.Register(p)

	defer func() {
		_ = writeIDs(p, 0)
		ctx.Unregister(p)
	}()

	require.NoError(t, ctx.WriteMsg(encodeDmabufCreateParams(h.dmabuf.ID(), p.ID()), nil))
	require.NoError(t, ctx.WriteMsg(encodeDmabufAdd(p.ID(), 0, plane, drmModLinear), unix.UnixRights(plane.FD)))

	buf := client.NewBuffer(ctx)
	msg := encodeDmabufCreateImmed(p.ID(), buf.ID(), w, height, drmFormatXRGB8888, 0)
	require.NoError(t, ctx.WriteMsg(msg, nil))

	return buf
}

// udmabuf makes a linear DMA-BUF using /dev/udmabuf.
func udmabuf(t *testing.T, size int) int {
	t.Helper()

	dfd, err := unix.Open("/dev/udmabuf", unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		t.Fatalf("udmabuf unusable: %v", err)
	}

	defer func() { _ = unix.Close(dfd) }()

	mfd, err := unix.MemfdCreate("udma", unix.MFD_CLOEXEC|unix.MFD_ALLOW_SEALING)
	require.NoError(t, err)

	defer func() { _ = unix.Close(mfd) }()

	require.NoError(t, unix.Ftruncate(mfd, int64(size)))

	_, err = unix.FcntlInt(uintptr(mfd), unix.F_ADD_SEALS, unix.F_SEAL_SHRINK)
	require.NoError(t, err)

	if mfd < 0 || mfd > math.MaxInt32 || size <= 0 {
		t.Fatal("invalid udmabuf parameters")

		return -1
	}

	c := udmabufCreate{memfd: uint32(mfd), size: uint64(size)}
	r, _, e := unix.Syscall(unix.SYS_IOCTL, uintptr(dfd), udmabufCreateIoctl, uintptr(unsafe.Pointer(&c)))

	if e != 0 {
		t.Fatalf("UDMABUF_CREATE: %v", e)
	}

	return int(r)
}

func liveDmabufWindow(t *testing.T) *Window {
	t.Helper()
	t.Setenv("RASM_UI_SCALE", "1")

	win, err := NewWindow("dmabuf test", rasm.NewContext(rasm.Init(&column.Column{})), 64, 64)
	require.NoError(t, err)
	t.Cleanup(win.Free)
	win.Show()
	require.NoError(t, win.RenderNow())

	return win
}

func dmaFmts(mods ...uint64) []dmabufFormat {
	return []dmabufFormat{{Fourcc: drmFormatARGB8888, Modifiers: mods}}
}

func vkFmts(mods ...uint64) []gpu.DmabufFormat {
	return []gpu.DmabufFormat{{Fourcc: drmFormatARGB8888, Modifiers: mods}}
}

func (f *dmaFake) DrmDevices() (primary, render uint64, ok bool) {
	return 0, 0, false
}

func (f *dmaFake) DmabufFormats() []gpu.DmabufFormat {
	return vkFmts(drmModLinear)
}

func (f *dmaFake) FreeDmabufImages() {}

func (f *dmaFake) UseDmabufImage(int) error {
	return f.err
}

func (f *dmaFake) Err() error {
	return f.err
}

func (f *dmaFake) NewDmabufImages(int, int, int, uint32, []uint64) ([]gpu.DmabufImage, error) {
	return nil, errors.New("no images")
}
