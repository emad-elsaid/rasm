// SPDX-License-Identifier: GPL-3.0-or-later

// Package android hosts one software-rendered widget tree in a NativeActivity.
package android

import (
	"encoding/binary"
	"unicode/utf16"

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

type looperState struct {
	Owner, Queue, Window, Field uintptr
	Generation                  uint32
	nextEditor                  uint32
}

func bootActivity() *Activity

func jniTable() string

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
