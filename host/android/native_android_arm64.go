// SPDX-License-Identifier: GPL-3.0-or-later

// Package android hosts one software-rendered widget tree in a NativeActivity.
package android

import (
	"bytes"
	"os"
	"sync/atomic"

	"golang.org/x/sys/unix"
)

//go:cgo_import_dynamic probeSlot ANativeActivity_onCreate ""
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

// shared: entry_android_arm64.s addresses these symbols directly across Activity recreation.
var (
	path       [4096]byte
	events     [2]int32
	wake       int32
	ready      atomic.Uint64
	keyboard   atomic.Uint32
	overflow   atomic.Bool
	resumed    atomic.Bool
	extent     atomic.Uint64
	pixels     []byte
	editorText []uint16
	editorBusy atomic.Uint32
)

// shared: only one Go window can consume the NativeActivity event pipe.
var claimed atomic.Bool

// shared: experiments/android/build sets the process trace filename with -X.
var traceFile string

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

// Supported reports whether Android initialized the native event pipe.
func Supported() bool {
	return events[0] != events[1]
}

// FilesDir returns the Activity's internal files directory.
func FilesDir() string {
	return string(path[:bytes.IndexByte(path[:], 0)])
}

func trace(name string) {
	if traceFile == "" {
		return
	}

	root, err := os.OpenRoot(FilesDir())
	if err != nil {
		return
	}

	defer func() { _ = root.Close() }()

	f, err := root.OpenFile(traceFile, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err == nil {
		_, _ = f.WriteString(name + "\n")
		_ = f.Close()
	}
}

func notify(fd int32, data []byte) {
	if err := signal(fd, data); err != nil {
		trace("notify: " + err.Error())
	}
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
