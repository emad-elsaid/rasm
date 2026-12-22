// SPDX-License-Identifier: GPL-3.0-or-later

// Package android hosts one software-rendered widget tree in a NativeActivity.
package android

import (
	"bytes"
	"encoding/binary"
	"sync/atomic"
	"unicode/utf16"

	"github.com/emad-elsaid/rasm"
	"golang.org/x/sys/unix"
)

//go:cgo_import_dynamic probeSlot ANativeActivity_onCreate ""
//go:cgo_import_dynamic android_calloc calloc "libc.so"
//go:cgo_import_dynamic android_key_create pthread_key_create "libc.so"
//go:cgo_import_dynamic android_getspecific pthread_getspecific "libc.so"
//go:cgo_import_dynamic android_setspecific pthread_setspecific "libc.so"
//go:cgo_import_dynamic android_pthread_create pthread_create "libc.so"
//go:cgo_import_dynamic android_getauxval getauxval "libc.so"
//go:cgo_import_dynamic android_ALooper_forThread ALooper_forThread "libandroid.so"
//go:cgo_import_dynamic android_AInputQueue_attachLooper AInputQueue_attachLooper "libandroid.so"
//go:cgo_import_dynamic android_AInputQueue_detachLooper AInputQueue_detachLooper "libandroid.so"
//go:cgo_import_dynamic android_AInputQueue_getEvent AInputQueue_getEvent "libandroid.so"
//go:cgo_import_dynamic android_AInputQueue_finishEvent AInputQueue_finishEvent "libandroid.so"
//go:cgo_import_dynamic android_AInputEvent_getType AInputEvent_getType "libandroid.so"
//go:cgo_import_dynamic android_AMotionEvent_getAction AMotionEvent_getAction "libandroid.so"
//go:cgo_import_dynamic android_AMotionEvent_getX AMotionEvent_getX "libandroid.so"
//go:cgo_import_dynamic android_AMotionEvent_getY AMotionEvent_getY "libandroid.so"
//go:cgo_import_dynamic android_ANativeWindow_getWidth ANativeWindow_getWidth "libandroid.so"
//go:cgo_import_dynamic android_ANativeWindow_getHeight ANativeWindow_getHeight "libandroid.so"
//go:cgo_import_dynamic android_ANativeWindow_setBuffersGeometry ANativeWindow_setBuffersGeometry "libandroid.so"
//go:cgo_import_dynamic android_ANativeWindow_lock ANativeWindow_lock "libandroid.so"
//go:cgo_import_dynamic android_ANativeWindow_unlockAndPost ANativeWindow_unlockAndPost "libandroid.so"
//go:cgo_import_dynamic android_ALooper_addFd ALooper_addFd "libandroid.so"
//go:cgo_import_dynamic android_eventfd eventfd "libc.so"
//go:cgo_import_dynamic android_read read "libc.so"
//go:cgo_import_dynamic android_memcpy memcpy "libc.so"
//go:cgo_import_dynamic android_pipe2 pipe2 "libc.so"
//go:cgo_import_dynamic android_write write "libc.so"
//go:cgo_import_dynamic android_AConfiguration_new AConfiguration_new "libandroid.so"
//go:cgo_import_dynamic android_AConfiguration_delete AConfiguration_delete "libandroid.so"
//go:cgo_import_dynamic android_AConfiguration_fromAssetManager AConfiguration_fromAssetManager "libandroid.so"
//go:cgo_import_dynamic android_AConfiguration_getDensity AConfiguration_getDensity "libandroid.so"
//go:cgo_import_dynamic android_AMotionEvent_getPointerCount AMotionEvent_getPointerCount "libandroid.so"
//go:cgo_import_dynamic android_AMotionEvent_getPointerId AMotionEvent_getPointerId "libandroid.so"
//go:cgo_import_dynamic android_AMotionEvent_getEventTime AMotionEvent_getEventTime "libandroid.so"
//go:cgo_import_dynamic android_AKeyEvent_getAction AKeyEvent_getAction "libandroid.so"
//go:cgo_import_dynamic android_AKeyEvent_getKeyCode AKeyEvent_getKeyCode "libandroid.so"
//go:cgo_import_dynamic android_AKeyEvent_getMetaState AKeyEvent_getMetaState "libandroid.so"
//go:cgo_import_dynamic android_ANativeActivity_hideSoftInput ANativeActivity_hideSoftInput "libandroid.so"

// Activity is the main looper's bridge across NativeActivity recreation.
type Activity struct {
	path        [4096]byte
	looper      looperState
	events      [2]int32
	wake        int32
	ready       atomic.Uint64
	keyboard    atomic.Uint32
	overflow    atomic.Bool
	resumed     atomic.Bool
	extent      atomic.Uint64
	pixels      []byte
	editorText  []byte
	editorBusy  atomic.Uint32
	claimed     atomic.Bool
	clipCommand atomic.Uint32
	clipLength  int32
	clipText    []byte
}

type looperState struct {
	Owner, Queue, Window, Field uintptr
	Generation                  uint32
	nextEditor                  uint32
}

func bootActivity() *Activity

// shared: the looper reads these NUL-terminated JNI name/signature pairs before Go starts.
var methods = [...][2]string{
	{"findViewById\x00", "(I)Landroid/view/View;\x00"},
	{"getChildAt\x00", "(I)Landroid/view/View;\x00"},
	{"setFocusableInTouchMode\x00", "(Z)V\x00"},
	{"requestFocus\x00", "()Z\x00"},
	{"getRootWindowInsets\x00", "()Landroid/view/WindowInsets;\x00"},
	{"getSystemWindowInsetLeft\x00", "()I\x00"},
	{"getSystemWindowInsetTop\x00", "()I\x00"},
	{"getSystemWindowInsetRight\x00", "()I\x00"},
	{"getSystemWindowInsetBottom\x00", "()I\x00"},
	{"android/widget/EditText\x00", "input_method\x00"},
	{"<init>\x00", "(Landroid/content/Context;)V\x00"},
	{"addView\x00", "(Landroid/view/View;II)V\x00"},
	{"getSystemService\x00", "(Ljava/lang/String;)Ljava/lang/Object;\x00"},
	{"showSoftInput\x00", "(Landroid/view/View;I)Z\x00"},
	{"getText\x00", "()Landroid/text/Editable;\x00"},
	{"toString\x00", "()Ljava/lang/String;\x00"},
	{"removeView\x00", "(Landroid/view/View;)V\x00"},
	{"setAlpha\x00", "(F)V\x00"},
	{"setInputType\x00", "(I)V\x00"},
	{"clipboard\x00", ""},
	{"setText\x00", "(Ljava/lang/CharSequence;)V\x00"},
	{"getPrimaryClip\x00", "()Landroid/content/ClipData;\x00"},
	{"getItemAt\x00", "(I)Landroid/content/ClipData$Item;\x00"},
	{"getText\x00", "()Ljava/lang/CharSequence;\x00"},
}

// Current returns the activity supplied by the native bootstrap, or nil outside it.
func Current() *Activity {
	return bootActivity()
}

// Native callbacks can outlive a window and the Go heap does not scan the bridge.
func resizeBuffer(buf *[]byte, n int) error {
	next, err := unix.Mmap(-1, 0, n, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_ANON|unix.MAP_PRIVATE)
	if err != nil {
		return err
	}

	if len(*buf) != 0 {
		if err := unix.Munmap(*buf); err != nil {
			_ = unix.Munmap(next)

			return err
		}
	}

	*buf = next

	return nil
}

func decodeText(buf []byte, n int) []rune {
	units := make([]uint16, n)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(buf[i*2:])
	}

	return utf16.Decode(units)
}

// FilesDir returns the Activity's internal files directory.
func (a *Activity) FilesDir() string {
	return string(a.path[:bytes.IndexByte(a.path[:], 0)])
}

// NewWindow claims the Activity for ctx until Free.
func (a *Activity) NewWindow(ctx *rasm.Context, trace func(string)) (*Window, error) {
	if ctx == nil || a == nil || a.events[0] == a.events[1] || !a.claimed.CompareAndSwap(false, true) {
		return nil, rasm.ErrNoHost
	}

	w := &Window{Activity: a, ctx: ctx, prev: ctx.Host, trace: trace}
	ctx.SetHost(w)

	return w, nil
}

func signal(fd int32, data []byte) error {
	for {
		_, err := unix.Write(int(fd), data)
		if err == unix.EAGAIN {
			return nil
		}

		if err != unix.EINTR {
			return err
		}
	}
}
