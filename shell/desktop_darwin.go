//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func desktopFeatures() int {
	if !loadFramework("AppKit", "NSApplication") {
		return 0
	}

	runtime.LockOSThread()

	defer runtime.UnlockOSThread()
	defer pool()()

	features := ShellFeatureProgress
	if class("NSStatusBar") != 0 {
		features |= ShellFeatureTray
	}

	if class("NSDocumentController") != 0 {
		features |= ShellFeatureRecent
	}

	bundle := send(class("NSBundle"), "mainBundle")
	ext := send(send(bundle, "bundleURL"), "pathExtension")
	isApp := objc.Send[bool](ext, objc.RegisterName("isEqualToString:"), str("app"))

	if isApp && send(send(bundle, "bundleIdentifier"), "length") != 0 &&
		loadFramework("UserNotifications", "UNUserNotificationCenter") {
		features |= ShellFeatureNotify
	}

	return features
}

func loadFramework(name, symbol string) bool {
	if class(symbol) != 0 {
		return true
	}

	const nodelete = 0x80 // Darwin RTLD_NODELETE keeps Objective-C classes mapped.

	path := "/System/Library/Frameworks/" + name + ".framework/" + name

	handle, err := purego.Dlopen(path, purego.RTLD_LAZY|purego.RTLD_GLOBAL|nodelete)
	if err != nil {
		return false
	}

	_ = purego.Dlclose(handle)

	return class(symbol) != 0
}

func class(name string) objc.ID {
	return objc.ID(objc.GetClass(name))
}

func send(id objc.ID, name string, args ...any) objc.ID {
	return id.Send(objc.RegisterName(name), args...)
}

func str(s string) objc.ID {
	s = strings.ToValidUTF8(strings.ReplaceAll(s, "\x00", "�"), "�")

	return send(class("NSString"), "stringWithUTF8String:", s)
}

func pool() func() {
	p := send(class("NSAutoreleasePool"), "new")

	return func() { send(p, "drain") }
}

func mainThread() bool {
	return objc.Send[bool](class("NSThread"), objc.RegisterName("isMainThread"))
}

func fileURL(path string) objc.ID {
	if path == "" || strings.ContainsRune(path, 0) || !utf8.ValidString(path) {
		return 0
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return 0
	}

	return send(class("NSURL"), "fileURLWithPath:", str(abs))
}

func addRecentFile(_, path string) bool {
	runtime.LockOSThread()

	defer runtime.UnlockOSThread()

	if desktopFeatures()&ShellFeatureRecent == 0 || !mainThread() {
		return false
	}

	defer pool()()

	url := fileURL(path)
	if url == 0 {
		return false
	}

	controller := send(class("NSDocumentController"), "sharedDocumentController")
	send(controller, "noteNewRecentDocumentURL:", url)

	return controller != 0
}

// macOS uses the bundle icon and authorizes delivery asynchronously.
func notifyDesktop(_, title, body, _ string) int {
	if desktopFeatures()&ShellFeatureNotify == 0 {
		return 0
	}

	runtime.LockOSThread()

	defer runtime.UnlockOSThread()
	defer pool()()

	center := send(class("UNUserNotificationCenter"), "currentNotificationCenter")
	if center == 0 {
		return 0
	}

	content := send(class("UNMutableNotificationContent"), "new")
	defer send(content, "release")

	send(content, "setTitle:", str(title))
	send(content, "setBody:", str(body))

	id := send(send(class("NSUUID"), "UUID"), "UUIDString")
	request := send(class("UNNotificationRequest"), "requestWithIdentifier:content:trigger:", id, content, 0)

	if request == 0 {
		return 0
	}

	send(request, "retain")

	block := objc.NewBlock(func(_ objc.Block, granted bool, _ objc.ID) {
		defer send(request, "release")

		if granted {
			send(center, "addNotificationRequest:withCompletionHandler:", request, 0)
		}
	})

	defer block.Release()

	const alert = 1 << 2

	send(center, "requestAuthorizationWithOptions:completionHandler:", alert, block)

	return 1
}
