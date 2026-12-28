# Android app builds

Package a Go app as `hello.apk` and run it on an ARM64 device.
Rasm uses Android's `NativeActivity` and renders one window.
Rasm requests Vulkan 1.4 when available and supports Vulkan 1.3.
It draws directly into Android's swapchain images when possible.
Otherwise, it reads the pixels back for the activity thread to display.
If Vulkan is unavailable, automatic selection falls back to software.
You don't need Gradle, the Android Native Development Kit, or cgo.

Use Go 1.27.5 because the startup code
depends on the Go runtime and linker layout. For an overview of the
startup sequence, see [How the Android demo works](https://github.com/emad-elsaid/rasm/tree/main/cmd/androiddemo#how-it-works).

## Set up the tools

Install Go 1.27.5, a Java Development Kit with `keytool`, `zip`, and the
[Android SDK command-line tools](https://developer.android.com/tools/sdkmanager).
Run the commands in the same Bash session. Set `ANDROID_HOME` to your SDK directory:

```bash
export ANDROID_HOME="$HOME/android"
export PATH="$ANDROID_HOME/cmdline-tools/latest/bin:$PATH"
export PATH="$ANDROID_HOME/platform-tools:$PATH"
sdkmanager "platform-tools" "platforms;android-35" "build-tools;34.0.0"
tools="$ANDROID_HOME/build-tools/34.0.0"
```

## Prepare the app

If you already have a Rasm app, open the directory that contains `main`
and keep your existing `main.go`. For a new app, create a module:

```bash
mkdir hello
cd hello
go mod init example.com/hello
```

For both new and existing apps, use a version of Rasm that includes
`cmd/androiddemo` and `host/android/export`. To use the main branch, run:

```bash
go get github.com/emad-elsaid/rasm@main
```

To use a local checkout instead, replace `/path/to/rasm` with its absolute path:

```bash
go mod edit -replace github.com/emad-elsaid/rasm=/path/to/rasm
go get github.com/emad-elsaid/rasm@v0.0.0
```

For the new app, save this code as `main.go`:

```go
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	a := app.New()
	defer a.Close()

	a.NewWindowWith("Hello", [2]int{}, app.Opts{},
		rasm.Init(&text.Text{String: "Hello, Android!"}),
	)

	if err := a.Run(); err != nil {
		panic(err)
	}
}
```

Add `start_android_arm64.go` next to `main.go`.
Android loads a library, so Go initializes packages without calling `main`.
Start `main` in a goroutine so initialization can finish:

```go
package main

func init() {
	go main()
}
```

The filename limits this startup code to Android on ARM64. The default
window factory selects the [Android host](/guide/hosts) automatically.

## Configure the manifest

Use the manifest from your version of Rasm. These commands set the app ID
to `org.example.hello` and the native library name to `hello`:

```bash
go mod tidy
rasm=$(go list -m -f '{{.Dir}}' github.com/emad-elsaid/rasm)
sed -e 's/org\.rasm\.probe/org.example.hello/' \
    -e 's/android:value="probe"/android:value="hello"/' \
    "$rasm/cmd/androiddemo/AndroidManifest.xml" > AndroidManifest.xml
```

The [demo manifest](https://github.com/emad-elsaid/rasm/blob/main/cmd/androiddemo/AndroidManifest.xml)
requires Android 10 or later and enables debugging.
Android loads `libhello.so` when `android.app.lib_name` is `hello`.
The manifest omits a launcher icon, so you start the app with `adb`.

## Compile and package the app

Build a position-independent executable. Run the export tool on your
development computer to give Android the `ANativeActivity_onCreate` entry point:

```bash
out=$(mktemp -d)
mkdir -p "$out/lib/arm64-v8a"
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build -buildmode=pie \
    -ldflags='-linkmode internal -checklinkname=0 -E activity -R 65536' \
    -o "$out/hello.pie" .
go run github.com/emad-elsaid/rasm/host/android/export \
    "$out/hello.pie" "$out/lib/arm64-v8a/libhello.so"
```

Package the manifest and the library, then align the package before signing:

```bash
"$tools/aapt2" link -I "$ANDROID_HOME/platforms/android-35/android.jar" \
    --manifest AndroidManifest.xml -o "$out/base.apk"
(cd "$out" && zip -q base.apk lib/arm64-v8a/libhello.so)
"$tools/zipalign" -f 4 "$out/base.apk" "$out/aligned.apk"
```

## Sign the debug package

Create a debug key once, outside your project. Reuse it for updates so
Android accepts the new build without uninstalling the previous version.

```bash
mkdir -p "$HOME/.android"
key="$HOME/.android/rasm-debug.jks"
if [[ ! -f "$key" ]]; then
    keytool -genkeypair -keystore "$key" -storepass android -keypass android \
        -alias debug -keyalg RSA -validity 365 -dname CN=Debug
fi
"$tools/apksigner" sign --ks "$key" --ks-pass pass:android \
    --out "$out/hello.apk" "$out/aligned.apk"
"$tools/apksigner" verify --verbose "$out/hello.apk"
```

Look for `Verifies` in the output. Use this key only for local testing.
For distribution, turn off debugging in the manifest and follow
[Android's app signing guide](https://developer.android.com/studio/publish/app-signing).

## Install and run

Enable USB debugging, connect your device, and approve the debugging
request on the device. Check that `adb devices` lists it as `device`
and that the list of supported architectures includes `arm64-v8a`.

```bash
adb devices
adb shell getprop ro.product.cpu.abilist
adb install -r "$out/hello.apk"
adb shell am start -W -n org.example.hello/android.app.NativeActivity
```

The sample displays **Hello, Android!**. If you change the app ID in the
manifest, use the same ID in the launch command.

## Troubleshoot startup

If the app closes immediately, check the device log:

```bash
adb logcat -d -b crash
adb logcat -d -s NativeActivity AndroidRuntime linker
```

- If Android can't load the library, check that `lib/arm64-v8a/libhello.so`
  appears in `unzip -l "$out/hello.apk"` and matches the manifest.
- If the export tool reports `unexpected Go linker output`, check `go version`
  and compare your flags with the [demo build script](https://github.com/emad-elsaid/rasm/blob/main/cmd/androiddemo/build).
- On an Android 14 x86-64 emulator with ARM64 translation, try the
  [demo's translated build](https://github.com/emad-elsaid/rasm/tree/main/cmd/androiddemo#run).
  It uses a temporary Go runtime overlay for that emulator.
