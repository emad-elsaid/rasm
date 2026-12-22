# Android host demo

This module runs `App.Run()` with a counter, slider and text field in
Android's built-in `NativeActivity` with `CGO_ENABLED=0`. It uses the local
checkout through `replace`. The smoke script installs `org.rasm.probe`,
taps the button, drags the slider, checks the Android input connection, types
`rasm go` using ADB, holds the first word, extends the selection with the right
handle, replaces it, presses Reset, Home and Back, and leaves the APK installed
but stopped. Keep the device unlocked and the app fullscreen during the test.

## Run

From the repository root, use Go 1.27.5, JDK tools, `zip`, `adb`, Android SDK
platform 35 and build-tools 34.0.0. Set `ANDROID_HOME` (default `~/android`)
and `ANDROID_SERIAL` if more than one device is connected. Keep the output
directory outside the checkout; it contains the generated debug signing key.

```sh
out=$(mktemp -d)
bash experiments/android/build "$out"
bash experiments/android/smoke "$out/probe.apk"
adb shell am start -n org.rasm.probe/android.app.NativeActivity
```

Add `--clipboard` after the APK path to test the floating Copy, Cut and Paste
buttons across a process restart. This replaces the device clipboard with sample text.

For the Android 14 x86_64 emulator with ARM64 translation, add `--translated`
after `"$out"` on the build command. This requires `jq` and a Go installation
outside `GOMODCACHE`. The translator lacks `CNTFRQ_EL0`, so a temporary build
overlay makes Go's spin delay return early. The SDK and GOROOT are untouched.
Reuse the output directory to keep the same signing key.

## How it works

The Go internal linker emits an ARM64 PIE with an assembly entry point. A
Go tool changes a reserved dynamic symbol to export `ANativeActivity_onCreate`
and clears `DF_1_PIE`. Android supplies `libc.so` and `libandroid.so` at run
time. No C compiler, NDK, external linker, `import "C"` or cgo bindings are used.

Assembly registers callbacks on the Activity thread and starts the Go runtime
once on a pthread. The initial stack supplies the system page size. Library
mode runs package initialization, so the demo's Android `init` starts `main`
in a goroutine. `android.Current()` returns the main looper's activity.
The demo passes it to the window factory and logs events through the window's
trace callback. `Activity.NewWindow` claims one window. Its UI loop waits on
a pipe for lifecycle events, touch contacts, keyboard events and redraws,
with a timeout for the next timer. `Context.Touch` handles gestures. The
host uses the device density and content rectangle for layout and input.
An eventfd wakes the Activity looper to copy the RGBA frame to the current
surface. Only that looper accesses Android views and native buffers.

The host uses `Context.ImeState` to attach a transparent Android `EditText`
while a text field is active. The system keyboard gets an input connection
from that view. During editing the host samples its UTF-16 text every 32 ms
and forwards changes through `Context.ImeEvent` and Backspace. This is basic
text entry: native selection, preedit spans and surrounding-text corrections
are not synchronized. Rasm draws the touch handles and edit menu. The Android
host transfers plain text through Android's `ClipboardManager` on the Activity
looper. The demo logs event names, control geometry and text
lengths to `files/events`, not entered text.

The smoke check requires a posted frame on each start, a tap callback and
another frame, and the same process and one Go startup across Home, resume,
Back, destruction and recreation. It expects Android to retain the background
process. Tested on a physical Samsung SM-S942B running Android 17 with Go 1.27.5.

The bootstrap is experimental. It depends on private runtime symbols
(`-checklinkname=0`), linker layout and assembly ABI. It bypasses normal shared
library signal initialization. Signal handling, thread-local storage, runtime
shutdown and compatibility with other Go releases need separate validation.
