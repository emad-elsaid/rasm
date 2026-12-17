//go:build linux && !js

// Headless EGL: surfaceless first, then GBM, then the default display.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package gl

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/emad-elsaid/bui-go/gpu/backends/internal/frame"
)

// EGL constants, from eglext.h / EGL 1.5.
const (
	eglContextLost       = 0x300E
	eglNone              = 0x3038
	eglSuccess           = 0x3000
	eglWidth             = 0x3057
	eglHeight            = 0x3056
	eglSurfaceType       = 0x3033
	eglPbufferBit        = 0x0001
	eglRenderableType    = 0x3040
	eglOpenGLES2Bit      = 0x0004
	eglRedSize           = 0x3024
	eglGreenSize         = 0x3023
	eglBlueSize          = 0x3022
	eglAlphaSize         = 0x3021
	eglContextClientVer  = 0x3098
	eglOpenGLESAPI       = 0x30A0
	eglPlatformGBMKHR    = 0x31D7
	eglPlatformSurflMesa = 0x31DD
	eglPlatformX11KHR    = 0x31D5
	eglVendor            = 0x3053
	eglVersion           = 0x3054
	eglClientAPIs        = 0x308D
	eglWindowBit         = 0x0004
	eglNativeVisualID    = 0x302E
)

// eglAPI is the dynamically bound EGL surface.
type eglAPI struct {
	getProcAddress        func(string) uintptr
	getDisplay            func(uintptr) uintptr
	getPlatformDisplay    func(uint32, uintptr, uintptr) uintptr
	getPlatformDisplayEXT func(uint32, uintptr, uintptr) uintptr
	initialize            func(uintptr, *int32, *int32) uint32
	terminate             func(uintptr) uint32
	bindAPI               func(uint32) uint32
	chooseConfig          func(uintptr, []int32, []uintptr, int32, *int32) uint32
	createContext         func(uintptr, uintptr, uintptr, []int32) uintptr
	destroyContext        func(uintptr, uintptr) uint32
	makeCurrent           func(uintptr, uintptr, uintptr, uintptr) uint32
	createPbufferSurface  func(uintptr, uintptr, []int32) uintptr
	createWindowSurface   func(uintptr, uintptr, uintptr, []int32) uintptr
	destroySurface        func(uintptr, uintptr) uint32
	swapBuffers           func(uintptr, uintptr) uint32
	swapInterval          func(uintptr, int32) uint32
	querySurface          func(uintptr, uintptr, int32, *int32) uint32
	releaseThread         func() uint32
	getError              func() int32
	queryString           func(uintptr, int32) unsafe.Pointer
}

// eglState owns one display, config, context and optional surface plus the
// GBM device used to open a GBM display.
type eglState struct {
	api eglAPI
	lib uintptr

	display   uintptr
	config    uintptr
	context   uintptr
	surface   uintptr
	platform  string
	major     int32
	minor     int32
	vendor    string
	version   string
	clientAPI string

	nativeDisplay uintptr
	winVisual     uint32
	winConfig     uintptr
	winSurface    uintptr
	winW          int
	winH          int

	gbmLib    uintptr
	gbmDevice uintptr
	gbmFile   *os.File
	gbmClose  func(uintptr)
}

// newEGLState loads libEGL and creates a current GLES2 context. A non-zero
// nativeDisplay opens EGL on the X11 platform; zero is headless.
func newEGLState(nativeDisplay uintptr, visual uint32) (*eglState, error) {
	lib, err := purego.Dlopen("libEGL.so.1", purego.RTLD_NOW)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoEGL, err)
	}
	e := &eglState{lib: lib, nativeDisplay: nativeDisplay, winVisual: visual}
	if err := e.bind(); err != nil {
		_ = purego.Dlclose(lib)
		return nil, err
	}
	if err := e.openDisplay(); err != nil {
		e.destroy()
		return nil, err
	}
	retainDisplay(e.display)
	if err := e.makeCurrent(); err != nil {
		e.destroy()
		return nil, err
	}
	return e, nil
}

func (e *eglState) bind() error {
	bind := func(name string, dst any, required bool) error {
		p, err := purego.Dlsym(e.lib, name)
		if err != nil || p == 0 {
			if required {
				return fmt.Errorf("%w: missing %s", ErrNoEGL, name)
			}
			return nil
		}
		purego.RegisterFunc(dst, p)
		return nil
	}

	required := []struct {
		name string
		dst  any
	}{
		{"eglGetProcAddress", &e.api.getProcAddress},
		{"eglInitialize", &e.api.initialize},
		{"eglBindAPI", &e.api.bindAPI},
		{"eglChooseConfig", &e.api.chooseConfig},
		{"eglCreateContext", &e.api.createContext},
		{"eglMakeCurrent", &e.api.makeCurrent},
		{"eglGetError", &e.api.getError},
		{"eglQueryString", &e.api.queryString},
	}
	for _, f := range required {
		if err := bind(f.name, f.dst, true); err != nil {
			return err
		}
	}

	optional := []struct {
		name string
		dst  any
	}{
		{"eglGetDisplay", &e.api.getDisplay},
		{"eglGetPlatformDisplay", &e.api.getPlatformDisplay},
		{"eglTerminate", &e.api.terminate},
		{"eglDestroyContext", &e.api.destroyContext},
		{"eglCreatePbufferSurface", &e.api.createPbufferSurface},
		{"eglCreateWindowSurface", &e.api.createWindowSurface},
		{"eglDestroySurface", &e.api.destroySurface},
		{"eglSwapBuffers", &e.api.swapBuffers},
		{"eglSwapInterval", &e.api.swapInterval},
		{"eglQuerySurface", &e.api.querySurface},
		{"eglReleaseThread", &e.api.releaseThread},
	}
	for _, f := range optional {
		if err := bind(f.name, f.dst, false); err != nil {
			return err
		}
	}
	if p := e.api.getProcAddress("eglGetPlatformDisplayEXT"); p != 0 {
		purego.RegisterFunc(&e.api.getPlatformDisplayEXT, p)
	}
	return nil
}

// openDisplay tries X11 (when a native display was given), then surfaceless,
// GBM and default, recording each failure.
func (e *eglState) openDisplay() error {
	var reasons []string
	if e.nativeDisplay != 0 {
		if d, ok := e.platformDisplay(eglPlatformX11KHR, e.nativeDisplay); ok {
			if e.initializeDisplay(d) == nil {
				e.display = d
				e.platform = "x11"
				return nil
			}
			reasons = append(reasons, "x11: "+e.lastError())
			if e.api.terminate != nil {
				e.api.terminate(d)
			}
		} else {
			reasons = append(reasons, "x11: no platform display")
		}
	}
	if d, ok := e.platformDisplay(eglPlatformSurflMesa, 0); ok {
		if e.initializeDisplay(d) == nil {
			e.display = d
			e.platform = "surfaceless"
			return nil
		}
		reasons = append(reasons, "surfaceless: "+e.lastError())
		if e.api.terminate != nil {
			e.api.terminate(d)
		}
	} else {
		reasons = append(reasons, "surfaceless: no platform display")
	}
	if d, reason := e.gbmPlatformDisplay(); d != 0 {
		if e.initializeDisplay(d) == nil {
			e.display = d
			e.platform = "gbm"
			return nil
		}
		reasons = append(reasons, "gbm: "+e.lastError())
		if e.api.terminate != nil {
			e.api.terminate(d)
		}
	} else {
		reasons = append(reasons, "gbm: "+reason)
	}
	if e.api.getDisplay != nil {
		if d := e.api.getDisplay(0); d != 0 {
			if e.initializeDisplay(d) == nil {
				e.display = d
				e.platform = "default"
				return nil
			}
			reasons = append(reasons, "default: "+e.lastError())
			if e.api.terminate != nil {
				e.api.terminate(d)
			}
		}
	}
	return fmt.Errorf("%w (%s)", ErrNoDisplay, noPlatform(reasons))
}

func (e *eglState) platformDisplay(platform uint32, native uintptr) (uintptr, bool) {
	if e.api.getPlatformDisplayEXT != nil {
		if d := e.api.getPlatformDisplayEXT(platform, native, 0); d != 0 {
			return d, true
		}
		return 0, false
	}
	if e.api.getPlatformDisplay != nil {
		if d := e.api.getPlatformDisplay(platform, native, 0); d != 0 {
			return d, true
		}
	}
	return 0, false
}

// gbmDisplay asks EGL for the GBM platform display bound to dev. Passing the
// device (not 0) keeps the display on the same DRM node the caller opened.
func (e *eglState) gbmDisplay(dev uintptr) (uintptr, bool) {
	return e.platformDisplay(eglPlatformGBMKHR, dev)
}

// gbmPlatformDisplay opens a render node and asks EGL for the GBM platform.
func (e *eglState) gbmPlatformDisplay() (uintptr, string) {
	if e.api.getPlatformDisplayEXT == nil && e.api.getPlatformDisplay == nil {
		return 0, "no platform display entry point"
	}
	paths, _ := filepath.Glob("/dev/dri/renderD*")
	if len(paths) == 0 {
		return 0, "no /dev/dri/renderD* node"
	}
	lib, err := purego.Dlopen("libgbm.so.1", purego.RTLD_NOW)
	if err != nil {
		return 0, "cannot load libgbm"
	}
	var create func(int32) uintptr
	var destroy func(uintptr)
	p, err := purego.Dlsym(lib, "gbm_create_device")
	if err != nil || p == 0 {
		_ = purego.Dlclose(lib)
		return 0, "missing gbm_create_device"
	}
	purego.RegisterFunc(&create, p)
	if q, err := purego.Dlsym(lib, "gbm_device_destroy"); err == nil && q != 0 {
		purego.RegisterFunc(&destroy, q)
	}

	for _, path := range paths {
		f, err := os.OpenFile(path, os.O_RDWR, 0)
		if err != nil {
			continue
		}
		dev := create(int32(f.Fd()))
		if dev == 0 {
			_ = f.Close()
			continue
		}
		e.gbmLib, e.gbmDevice, e.gbmFile, e.gbmClose = lib, dev, f, destroy
		d, _ := e.gbmDisplay(dev)
		if d == 0 {
			return 0, "eglGetPlatformDisplay(GBM) returned no display"
		}
		return d, ""
	}
	_ = purego.Dlclose(lib)
	return 0, "cannot open a render node"
}

func (e *eglState) initializeDisplay(d uintptr) error {
	var major, minor int32
	if e.api.initialize(d, &major, &minor) == 0 {
		return fmt.Errorf("%w: eglInitialize %s", ErrNoDisplay, eglError(e.api.getError()))
	}
	e.major, e.minor = major, minor
	e.vendor = e.queryString(d, eglVendor)
	e.version = e.queryString(d, eglVersion)
	e.clientAPI = e.queryString(d, eglClientAPIs)
	return nil
}

// EGL displays are shared by handle; terminate only the last user.
var (
	eglDisplaysMu sync.Mutex
	eglDisplays   = map[uintptr]int{}
)

func retainDisplay(d uintptr) {
	if d == 0 {
		return
	}
	eglDisplaysMu.Lock()
	eglDisplays[d]++
	eglDisplaysMu.Unlock()
}

func releaseDisplay(d uintptr) bool {
	eglDisplaysMu.Lock()
	defer eglDisplaysMu.Unlock()
	if eglDisplays[d] > 1 {
		eglDisplays[d]--
		return false
	}
	delete(eglDisplays, d)
	return true
}

// bindCurrent makes this state's context and surface current again after
// another backend on the same thread took them.
func (e *eglState) bindCurrent() error {
	if e.api.makeCurrent == nil || e.display == 0 || e.context == 0 {
		return ErrContextLost
	}
	surf := e.surface
	if e.winSurface != 0 {
		surf = e.winSurface
	}
	if surf == 0 { // surfaceless context: no draw surface to rebind
		if e.api.makeCurrent(e.display, 0, 0, e.context) != 0 {
			return nil
		}
		return fmt.Errorf("%w: eglMakeCurrent", ErrContextLost)
	}
	if e.api.makeCurrent(e.display, surf, surf, e.context) == 0 {
		return fmt.Errorf("%w: eglMakeCurrent", ErrContextLost)
	}
	return nil
}

// makeCurrent binds a GLES2 context, with a 1x1 pbuffer fallback.
func (e *eglState) makeCurrent() error {
	if e.api.bindAPI(eglOpenGLESAPI) == 0 {
		return fmt.Errorf("%w: eglBindAPI %s", ErrNoSurface, eglError(e.api.getError()))
	}
	e.config = e.chooseConfig()
	if e.config == 0 {
		return fmt.Errorf("%w: eglChooseConfig %s", ErrNoConfig, eglError(e.api.getError()))
	}
	ctx := e.api.createContext(e.display, e.config, 0,
		[]int32{eglContextClientVer, 2, eglNone})
	if ctx == 0 {
		return fmt.Errorf("%w: eglCreateContext %s", ErrNoContext, eglError(e.api.getError()))
	}
	e.context = ctx
	if e.api.makeCurrent(e.display, 0, 0, ctx) != 0 {
		return nil
	}
	if e.api.createPbufferSurface != nil {
		surf := e.api.createPbufferSurface(e.display, e.config,
			[]int32{eglWidth, 1, eglHeight, 1, eglNone})
		if surf != 0 && e.api.makeCurrent(e.display, surf, surf, ctx) != 0 {
			e.surface = surf
			return nil
		}
	}
	return fmt.Errorf("%w: %s", ErrNoSurface, eglError(e.api.getError()))
}

// chooseConfig prefers RGBA8 ES2 pbuffer configs, then surfaceless ones.
func (e *eglState) chooseConfig() uintptr {
	base := []int32{
		eglRenderableType, eglOpenGLES2Bit,
		eglRedSize, 8, eglGreenSize, 8, eglBlueSize, 8, eglAlphaSize, 8,
		eglNone,
	}

	withSurface := append([]int32{eglSurfaceType, eglPbufferBit}, base...)
	for _, attrs := range [][]int32{withSurface, base} {
		var n int32
		configs := make([]uintptr, 1)
		if e.api.chooseConfig(e.display, attrs, configs, 1, &n) != 0 && n > 0 {
			return configs[0]
		}
	}
	return 0
}

// chooseWindowConfig picks a window-capable ES2 config, matching the X
// visual when one is given.
func (e *eglState) chooseWindowConfig(visual uint32) uintptr {
	base := []int32{
		eglSurfaceType, eglWindowBit,
		eglRenderableType, eglOpenGLES2Bit,
		eglRedSize, 8, eglGreenSize, 8, eglBlueSize, 8, eglAlphaSize, 8,
		eglNone,
	}
	tries := [][]int32{base}
	if visual != 0 {
		match := append([]int32{eglNativeVisualID, int32(visual)}, base...)
		tries = append([][]int32{match}, base)
	}

	for _, attrs := range tries {
		var n int32
		configs := make([]uintptr, 1)
		if e.api.chooseConfig(e.display, attrs, configs, 1, &n) != 0 && n > 0 {
			return configs[0]
		}
	}
	return 0
}

// attachWindow creates the EGL window surface on the X11 window and makes
// it current. The backend's EGL display must be the window's display.
func (e *eglState) attachWindow(display uintptr, window uint32, w, h int) error {
	if e.display == 0 || e.nativeDisplay == 0 || (display != 0 && display != e.nativeDisplay) {
		return fmt.Errorf("%w: backend is not on the window's X11 display", ErrNoWindowSurface)
	}
	if e.api.createWindowSurface == nil || e.api.swapBuffers == nil {
		return fmt.Errorf("%w: missing eglCreateWindowSurface/eglSwapBuffers", ErrNoEGL)
	}
	if window == 0 {
		return fmt.Errorf("%w: no X11 window", ErrNoWindowSurface)
	}
	e.detachWindow()
	cfg := e.chooseWindowConfig(e.winVisual)
	if cfg == 0 {
		return fmt.Errorf("%w: eglChooseConfig window %s", ErrNoConfig, e.lastError())
	}
	surf := e.api.createWindowSurface(e.display, cfg, uintptr(window), []int32{eglNone})
	if surf == 0 {
		return fmt.Errorf("%w: eglCreateWindowSurface %s", ErrNoWindowSurface, e.lastError())
	}
	if e.api.makeCurrent(e.display, surf, surf, e.context) == 0 {
		err := e.lastError()
		e.api.destroySurface(e.display, surf)
		return fmt.Errorf("%w: eglMakeCurrent window %s", ErrNoSurface, err)
	}
	if e.api.swapInterval != nil {
		e.api.swapInterval(e.display, 0) // the host paces frames itself
	}
	e.winConfig, e.winSurface, e.winW, e.winH = cfg, surf, w, h
	return nil
}

// detachWindow makes the offscreen surface current again and destroys the
// window surface.
func (e *eglState) detachWindow() {
	if e.winSurface == 0 {
		return
	}
	if e.api.makeCurrent != nil && e.display != 0 && e.context != 0 {
		e.api.makeCurrent(e.display, e.surface, e.surface, e.context)
	}
	if e.api.destroySurface != nil {
		e.api.destroySurface(e.display, e.winSurface)
	}
	e.winConfig, e.winSurface, e.winW, e.winH = 0, 0, 0, 0
}

// swapPresents flushes the window surface to the screen.
func (e *eglState) swapPresents() error {
	if e.winSurface == 0 {
		return ErrNoWindowSurface
	}
	if e.api.swapBuffers == nil || e.api.swapBuffers(e.display, e.winSurface) == 0 {
		code := e.api.getError()
		if code == eglContextLost {
			return fmt.Errorf("%w: %w: eglSwapBuffers", ErrPresent, ErrContextLost)
		}
		return fmt.Errorf("%w: eglSwapBuffers %s", ErrPresent, eglError(code))
	}
	return nil
}

// surfaceSize returns the window surface's current size, falling back to
// the size given at attach.
func (e *eglState) surfaceSize() (int, int) {
	sw, sh := e.winW, e.winH
	if e.winSurface != 0 && e.api.querySurface != nil {
		var v int32
		if e.api.querySurface(e.display, e.winSurface, eglWidth, &v) != 0 && v > 0 {
			sw = int(v)
		}
		if e.api.querySurface(e.display, e.winSurface, eglHeight, &v) != 0 && v > 0 {
			sh = int(v)
		}
	}
	return sw, sh
}

func (e *eglState) queryString(d uintptr, name int32) string {
	if e.api.queryString == nil {
		return ""
	}
	return frame.CString(e.api.queryString(d, name))
}

func (e *eglState) lastError() string {
	return eglError(e.api.getError())
}

func (e *eglState) destroy() {
	e.detachWindow()
	if e.api.makeCurrent != nil && e.display != 0 {
		e.api.makeCurrent(e.display, 0, 0, 0)
	}
	if e.surface != 0 && e.api.destroySurface != nil {
		e.api.destroySurface(e.display, e.surface)
	}
	if e.context != 0 && e.api.destroyContext != nil {
		e.api.destroyContext(e.display, e.context)
	}
	if e.display != 0 && releaseDisplay(e.display) && e.api.terminate != nil {
		e.api.terminate(e.display)
	}
	if e.api.releaseThread != nil {
		e.api.releaseThread()
	}
	if e.gbmDevice != 0 && e.gbmClose != nil {
		e.gbmClose(e.gbmDevice)
	}
	if e.gbmFile != nil {
		_ = e.gbmFile.Close()
	}
	if e.gbmLib != 0 {
		_ = purego.Dlclose(e.gbmLib)
	}
	if e.lib != 0 {
		_ = purego.Dlclose(e.lib)
	}
}

// eglError names the common EGL 1.5 errors and falls back to the code.
func eglError(code int32) string {
	name := "EGL error"

	switch code {
	case eglSuccess:
		name = "EGL_SUCCESS"
	case 0x3001:
		name = "EGL_NOT_INITIALIZED"
	case 0x3002:
		name = "EGL_BAD_ACCESS"
	case 0x3003:
		name = "EGL_BAD_ALLOC"
	case 0x3004:
		name = "EGL_BAD_ATTRIBUTE"
	case 0x3005:
		name = "EGL_BAD_CONFIG"
	case 0x3006:
		name = "EGL_BAD_CONTEXT"
	case 0x3007:
		name = "EGL_BAD_CURRENT_SURFACE"
	case 0x3008:
		name = "EGL_BAD_DISPLAY"
	case 0x3009:
		name = "EGL_BAD_MATCH"
	case 0x300A:
		name = "EGL_BAD_NATIVE_PIXMAP"
	case 0x300B:
		name = "EGL_BAD_NATIVE_WINDOW"
	case 0x300C:
		name = "EGL_BAD_PARAMETER"
	case 0x300D:
		name = "EGL_BAD_SURFACE"
	case eglContextLost:
		name = "EGL_CONTEXT_LOST"
	}
	if code == eglSuccess {
		return name
	}
	return fmt.Sprintf("%s (0x%04X)", name, uint32(code))
}

func noPlatform(reasons []string) string {
	if len(reasons) == 0 {
		return "no EGL platform available"
	}
	return strings.Join(reasons, "; ")
}
