# Production readiness — 2026-12-19

Reviewed `b983ebf` as an application and extension author. **Conditional go for a controlled single-loop desktop tool; no general production sign-off.** The most important defect crosses the documented boundary between independent contexts. More widget abstractions would not fix it.

## Where I would ship

| Application | Decision today |
| --- | --- |
| Single-window internal tool on a tested Linux configuration | Pilot with `App.Run`, deferred `Close`, a stable header, UI-owned state and app-specific workload tests. |
| Embedded editor or visualization | Pilot the widget and viewport APIs; exercise device loss, fallback and teardown with the actual scene. Resolve loop ownership before embedding. |
| Multiple independently animated UI goroutines | Block until animation ownership is fixed. Serializing only calls to `Render` is insufficient. |
| Desktop app requiring native screen readers | Block until the required platform bridge and assistive-technology flows are verified. `AppOpts.A11y` publishes semantics; native adapters are deferred (`README.md:124–129`). |

## Confirmed findings, in priority order

### 1. High — one context's animation races another context's render

`docs/guide/mental-model.md:110–116` permits parallel contexts. `kit/render.go:54–58` advances a process-wide timeline. `kit/anim/motion_clock.go:35–82` serializes ticks with each other, but `Tween` mutates the same root and run list outside that lock (`kit/anim/motion.go:828–853,1363`). The shared wake also calls every context's `Request` (`kit/ctx.go:256–261,436–440`), reading `callbackDepth` while the owner writes it (`kit/render.go:145–150`).

Reproduction: save as `main.go` outside the checkout and run `go run -race /path/to/main.go` from the module root. One run produced 13 race reports, including `advanceClock` vs `animRoot` and `Request` vs `runFrameCallbacks`. Report count is schedule-dependent. Each app has exclusive access to its own tree throughout.

```go
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
    "github.com/emad-elsaid/bui-go/kit"
    "github.com/emad-elsaid/bui-go/kit/anim"
    "github.com/emad-elsaid/bui-go/kit/app"
)

func main() {
    a, b := app.NewApp("A"), app.NewApp("B")
    defer a.Close()
    defer b.Close()
    a.Render(200, 200, true)
    b.Render(200, 200, true)
    done := make(chan struct{})
    go func() {
        b.Render(200, 200, true)
        close(done)
    }()
    anim.Tween(a.Root, []anim.Track{{
        Prop: kit.PropFactor, N: 1, NKeys: 2, Values: []float32{0, 1},
    }}, nil).Release()
    <-done
}
```

Give each UI owner its own timeline, wake target and callback delivery. A larger lock alone still lets B advance A's callbacks. Gate on concurrent start, tick, cancel and free under `-race`, plus a test that rendering B alone cannot invoke A's widget callbacks. Until then, keep animation and UI work on one owner.

### 2. High for dynamic UIs — header replacement leaves input attached

`kit/ctx.go:368–378` clears the old header's context link without the subtree cleanup in `Context.forget` (`kit/ctx.go:481`). `kit/input.go:867–939,1058–1115` continues routing through stored references.

Reproduced headlessly: embed `kit.Base`, call `kit.InitBase`, return `ClsInteractive` from `WidgetInfo`, measure 100×30, return 1 from `Press` and log `Ctx() == nil` in `Release`. Set this header, render 300×200, press its center, replace it with a button, render again and release there. The old widget still held `Grab` and received `Release` with no context. Separately, `FocusNode` on a textarea header followed by replacement and rendering left `Focus` on the old textarea. No text mutation was observed.

Apply the regular detach policy before unlinking, handle reentrant callbacks and schedule repaint. Test capture, focus, editing and popups across replacement; preserve state on same-header assignment.

### 3. High for embedding — deferred app cleanup can be lost

`App.Close` marks the app closed and calls `Quit` while the loop runs. Only `App.Run` and `App.RunFor` finish that deferred work. A second `Close` returns early (`kit/app/app.go:245–305,343–358`). `Context.Free` normally removes the context from the live registry (`kit/ctx.go:318–328`).

Reproduced with `AppOpts.NewWindow`: embed `kit.HostWindow` in a fake, implement `Show` as a no-op, `Running` with a bool, `Quit` to clear it and `Free` to record release. `Run` sets running and calls `a.Close()`. Register `a.Ctx.OnFree`, call `w, err := a.Open()`, then `w.Run(); a.Close()`. Neither cleanup fired. The control using `a.Run(); a.Close()` fired both. This tests the public host contract, not a claim about every native loop.

Specify who completes shutdown for externally driven loops. At minimum allow a pending close to finalize after the loop unwinds; verify exactly-once cleanup for both drivers. Also define how a terminal loop error reaches callers: `HostWindow.Run` returns nothing and `App.Run` returns nil after opening succeeds. `GPUErr` is useful for recoverable fallback, a different condition.

### 4. Medium — tree operations can create two owners

`b.Root.Add(a.Root)` returned true with two live apps. After rendering A at 200×200 and B at 300×300, `kit.Relayout(&a.Root.Base)` marked A dirty and left B clean. The parent is B but `Ctx()` still resolves A. `kit/core.go:310–359` checks cycles but accepts a live context root. `kit/ctx.go:234–248,368–378` also assigns root/header ownership without validating prior membership.

Reject ambiguous mounts before mutation, including live headers and already-parented roots. Preserve ordinary child moves. Make `App.Add` respect the result of `Base.Add` (`kit/app/app.go:86–112`). Protect structural links first if narrowing the public mutable fields in `kit/core.go:129–171`.

## Extension decisions

- **Keep the widget model.** `kit/widget.go:27–110` gives an external widget the same optional layout, drawing, hit-testing and gesture hooks as built-ins. The custom header probe needed no registry or internal import. Keep `kit.Base` as the shared implementation and put ownership checks there. The import checks and widget structure tests protect layering; they cannot enforce runtime ownership.
- **Keep the rendering levels distinct.** Use `Drawer` for normal controls, `viewport` for a retained external scene and `gpu.Sink` only for a whole drawing backend. `kit/widgets/viewport/widget.go:90–146` already handles device replacement, failure retry, fallback and close. `gpu/sink.go:7–47` permits silent no-ops through `FuncSink`; require a backend conformance scene covering text, clipping, images and alpha before shipping a custom sink.
- **Narrow the host boundary where consumed.** `kit/host.go:7–17` and `HostFuncs` suffice for headless services. `kit/window_api.go:15–50` bundles pumping, rendering, clipboard, window manager and progress for a new platform. Follow the optional `VSyncWindow` precedent for new services. Avoid a second widget or general plugin framework.
- **Define worker handoff.** Windows documents cross-goroutine `After` (`docs/guide/hosts.md:137`); X11 and Wayland lock and wake their timer queues, while Android appends directly (`kit/host/{x11/timers_x11.go:25,wayland/timers_wayland.go:22,android/loop_android_arm64.go:32}`). There is no uniform worker-post guarantee in `Host`. For now use a bounded application queue drained on the UI loop. Specify wake, cancellation and post-close behavior before promising portable worker delivery.

## Evidence and limits

`go build ./...` passed. `scripts/test --all` passed all seven local Linux suites: headless 3,593, race 3,593, noanim 3,401, 386 906, offscreen 156, virtual 875, live 895. Total 13,419 test/subtest passes across repeated configurations, 0 failed, 0 skipped, 0 validation errors. The separate race probe **failed**. The other probes above were standalone observations outside the suite.

Scope: architecture and public-contract review, targeted headless probes and Linux correctness checks. Also reviewed `ARCHITECTURE.md`, `docs/guide/architecture.md`, `docs/guide/external-renderers.md`, `kit/widget_test.go`, `kit/app/app_test.go` and `.github/workflows/go.yml`. No local native Windows, macOS, Android or browser runtime validation. No workload or soak measurements. Before release, run the intended application's largest document and worker load on each target, measure input-to-frame latency and memory over repeated open/close cycles, and test recovery from presenter failure. Set thresholds from the product's requirements.
