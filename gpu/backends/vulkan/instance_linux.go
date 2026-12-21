//go:build linux && !js

// Instance, physical device and logical device bring-up.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

// newInstance creates the instance. wantSurface enables VK_KHR_surface and
// VK_KHR_xlib_surface, failing with ErrNoSurface when the loader lacks them.
// Without it the loader's VK_EXT_headless_surface is probed, but the frame
// path stays offscreen. validation enables VK_LAYER_KHRONOS_validation when
// it is installed, plus VK_EXT_debug_utils when present.
func newInstance(a *api, wantSurface, validation bool) (instanceResult, error) {
	has, err := instanceExtensions(a)
	if err != nil {
		return instanceResult{}, err
	}

	hasHeadless := has["VK_EXT_headless_surface"] && has["VK_KHR_surface"]
	if wantSurface && (!has["VK_KHR_surface"] || !has["VK_KHR_xlib_surface"]) {
		return instanceResult{}, fmt.Errorf("%w: VK_KHR_surface/VK_KHR_xlib_surface", ErrNoSurface)
	}

	// The validation layer is optional: no layer, no noise.
	useValidation := validation && hasLayer(a, "VK_LAYER_KHRONOS_validation")
	useDebug := useValidation && has["VK_EXT_debug_utils"]

	app := instanceApplicationInfo()
	ci := instanceCreateInfo{SType: stInstanceCreateInfo, PApplicationInfo: &app}

	var inst uint64

	extNames := enabledExtensions(wantSurface, hasHeadless, useDebug)

	var (
		layerPtr   []*byte
		layerNames []unsafe.Pointer
	)

	if useValidation {
		cs, _ := syscall.BytePtrFromString("VK_LAYER_KHRONOS_validation")

		layerPtr = append(layerPtr, cs)
		layerNames = append(layerNames, unsafe.Pointer(cs))
		ci.EnabledLayerCount = 1
		ci.PPEnabledLayerNames = &layerNames[0]
	}

	res := a.createWithExtensions(&ci, &inst, extNames)
	if res != 0 && hasHeadless && !wantSurface {
		// The loader lists the extension but the driver may refuse it.
		extNames = enabledExtensions(false, false, useDebug)
		res = a.createWithExtensions(&ci, &inst, extNames)
		hasHeadless = false
	}

	runtime.KeepAlive(layerPtr)
	runtime.KeepAlive(layerNames)

	if res != 0 {
		return instanceResult{}, fmt.Errorf("%w: vkCreateInstance %d", ErrNoInstance, res)
	}

	if err := a.bindInstance(inst); err != nil {
		a.destroyInstance(inst, nil)

		return instanceResult{}, err
	}

	r := instanceResult{inst: inst, validated: useValidation, debug: useDebug, extensions: extNames}

	r.headless = !wantSurface && hasHeadless && a.checkHeadless(inst)

	return r, nil
}

func instanceApplicationInfo() applicationInfo {
	appName, _ := syscall.BytePtrFromString("Rasm")
	engineName, _ := syscall.BytePtrFromString("Rasm vulkan")

	return applicationInfo{
		SType:              stApplicationInfo,
		PApplicationName:   appName,
		ApplicationVersion: 1,
		PEngineName:        engineName,
		EngineVersion:      1,
		APIVersion:         vkVersion(1, 3),
	}
}

// instanceResult is what newInstance reports about the created instance.
type instanceResult struct {
	extensions []string
	inst       uint64
	headless   bool
	validated  bool
	debug      bool
}

// hasLayer reports whether the loader advertises an instance layer.
func hasLayer(a *api, name string) bool {
	if a.enumInstLayers == nil {
		return false
	}

	var count uint32

	if res := a.enumInstLayers(&count, nil); res != 0 || count == 0 {
		return false
	}

	layers := make([]layerProperties, count)
	if res := a.enumInstLayers(&count, &layers[0]); res != 0 {
		return false
	}

	for _, l := range layers[:count] {
		if bytesToString(l.LayerName[:]) == name {
			return true
		}
	}

	return false
}

// startDebugMessenger hooks validation output to stderr.
func (b *Backend) startDebugMessenger() error {
	a := b.api
	if a.createDebugMessenger == nil {
		return nil
	}

	b.debugCb = purego.NewCallback(debugCallback)

	ci := debugUtilsMessengerCreateInfoEXT{
		SType:           stDebugUtilsMessengerCreateInfoEXT,
		MessageSeverity: debugSeverityError | debugSeverityWarning,
		MessageType:     debugTypeGeneral | debugTypeValidation | debugTypePerformance,
		PfnCallback:     b.debugCb,
	}

	if res := a.createDebugMessenger(b.inst, &ci, nil, &b.debugMsg); res != 0 {
		b.debugCb = 0

		return fmt.Errorf("vulkan: debug messenger: %d", res)
	}

	b.onClose(func() {
		if a.destroyDebugMessenger != nil {
			a.destroyDebugMessenger(b.inst, b.debugMsg, nil)
		}
	})

	return nil
}

// debugCallback prints one validation message; the info level stays quiet.
func debugCallback(severity, types uint32, data, _ unsafe.Pointer) uint32 {
	if data == nil {
		return 0
	}

	cd := (*debugCallbackData)(data)
	level := "warning"

	if severity&debugSeverityError != 0 {
		level = "error"
	}

	kind := "validation"
	if types&debugTypePerformance != 0 {
		kind = "performance"
	} else if types&debugTypeGeneral != 0 {
		kind = "general"
	}

	fmt.Fprintf(os.Stderr, "vulkan %s %s: %s\n", level, kind, frame.CString(unsafe.Pointer(cd.PMessage)))

	return 0
}

// createXlibSurface makes the window surface for an Xlib Display*.
func createXlibSurface(a *api, inst uint64, dpy, window uintptr) (uint64, error) {
	if a.createXlibSurface == nil {
		return 0, fmt.Errorf("%w: VK_KHR_xlib_surface", ErrNoSurface)
	}

	ci := xlibSurfaceCreateInfoKHR{
		SType: stXlibSurfaceCreateInfoKHR, Dpy: dpy, Window: window,
	}

	var surface uint64

	if res := a.createXlibSurface(inst, &ci, nil, &surface); res != 0 || surface == 0 {
		return 0, fmt.Errorf("%w: vkCreateXlibSurfaceKHR %d", ErrNoSurface, res)
	}

	return surface, nil
}

// vkVersion packs a Vulkan version.
func vkVersion(major, minor uint32) uint32 {
	return major<<22 | minor<<12
}

// pickDevice returns the first physical device with a graphics queue and,
// when a surface is attached, a queue family that can present to it.
func pickDevice(a *api, inst, surface uint64) (uint64, uint32, uint32, physicalDeviceProperties, error) {
	var count uint32

	if res := a.enumeratePhysicalDevices(inst, &count, nil); res != 0 {
		return 0, 0, 0, physicalDeviceProperties{}, fmt.Errorf("%w: enumerate devices: %d", ErrNoDevice, res)
	}

	if count == 0 {
		return 0, 0, 0, physicalDeviceProperties{}, ErrNoDevice
	}

	devices := make([]uint64, count)
	if res := a.enumeratePhysicalDevices(inst, &count, &devices[0]); res != 0 {
		return 0, 0, 0, physicalDeviceProperties{}, fmt.Errorf("%w: enumerate devices: %d", ErrNoDevice, res)
	}

	sawGraphics := false

	for _, phys := range devices[:count] {
		families := queueFamilies(a, phys)
		for i, f := range families {
			if f.QueueFlags&vkQueueGraphics == 0 || f.QueueCount == 0 {
				continue
			}

			sawGraphics = true

			pfam, ok := presentFamily(a, phys, surface, families)

			if !ok {
				continue
			}

			var props physicalDeviceProperties

			a.physicalDeviceProperties(phys, &props)

			return phys, uint32(i), pfam, props, nil
		}
	}

	if sawGraphics && surface != 0 {
		return 0, 0, 0, physicalDeviceProperties{}, ErrNoPresent
	}

	return 0, 0, 0, physicalDeviceProperties{}, ErrNoQueue
}

// presentFamily picks a queue family that can present to the surface; with
// no surface every family is "presentable" on paper.
func presentFamily(a *api, phys, surface uint64, families []queueFamilyProperties) (uint32, bool) {
	if surface == 0 {
		return 0, true
	}

	if a.surfaceSupport == nil {
		return 0, false
	}

	for i := range families {
		var supported uint32

		if res := a.surfaceSupport(phys, uint32(i), surface, &supported); res == 0 && supported != 0 {
			return uint32(i), true
		}
	}

	return 0, false
}

// queueFamilies returns a device's queue family properties.
func queueFamilies(a *api, phys uint64) []queueFamilyProperties {
	var count uint32

	a.queueFamilyProperties(phys, &count, nil)

	if count == 0 {
		return nil
	}

	families := make([]queueFamilyProperties, count)
	a.queueFamilyProperties(phys, &count, &families[0])

	return families[:count]
}

// createDevice makes the logical device and its graphics queue, plus a
// separate present queue family when the surface needs one.
func (b *Backend) createDevice() error {
	prio := float32(1)
	families := []uint32{b.qfam}

	if b.pfam != b.qfam {
		families = append(families, b.pfam)
	}

	qcis := make([]deviceQueueCreateInfo, len(families))
	for i, fam := range families {
		qcis[i] = deviceQueueCreateInfo{
			SType:            stDeviceQueueCreateInfo,
			QueueFamilyIndex: fam,
			QueueCount:       1,
			PQueuePriorities: &prio,
		}
	}

	ci := deviceCreateInfo{
		SType:                stDeviceCreateInfo,
		QueueCreateInfoCount: uint32(len(qcis)),
		PQueueCreateInfos:    &qcis[0],
	}

	names := b.deviceExtensions()
	extPtr, extNames := extensionPointers(names)

	if len(extNames) > 0 {
		ci.EnabledExtensionCount = uint32(len(extNames))
		ci.PPEnabledExtensionNames = &extNames[0]
	}

	if res := b.api.createDevice(b.phys, &ci, nil, &b.dev); res != 0 {
		return fmt.Errorf("vulkan: vkCreateDevice: %d", res)
	}

	b.onClose(func() { b.api.destroyDevice(b.dev, nil) })

	b.deviceExts = names

	runtime.KeepAlive(extPtr)
	runtime.KeepAlive(extNames)

	if err := b.api.bindDevice(b.dev); err != nil {
		return err
	}

	if b.surface != 0 && b.api.createSwapchain == nil {
		return fmt.Errorf("%w: VK_KHR_swapchain", ErrNoPresent)
	}

	b.dmabufExts = slices.Contains(names, dmabufExtensions[0]) && b.api.getMemoryFd != nil &&
		b.api.getImageModifierProps != nil
	b.fetchQueues()
	b.api.memoryProperties(b.phys, &b.memProp)

	return nil
}

// fetchQueues binds the graphics queue and, when the surface needs another
// family, a present queue from that family. Presentation from a graphics
// queue of a different family is invalid in Vulkan.
func (b *Backend) fetchQueues() {
	b.api.getDeviceQueue(b.dev, b.qfam, 0, &b.queue)

	if b.pfam == b.qfam {
		b.pqueue = b.queue

		return
	}

	b.api.getDeviceQueue(b.dev, b.pfam, 0, &b.pqueue)
}

// presentQueue returns the queue vkQueuePresentKHR must use.
func (b *Backend) presentQueue() uint64 {
	if b.pqueue != 0 {
		return b.pqueue
	}

	return b.queue
}

// memoryType picks a memory type with all required property flags.
func (b *Backend) memoryType(bits, props uint32) (uint32, error) {
	for i := range b.memProp.MemoryTypeCount {
		t := b.memProp.MemoryTypes[i]
		if bits&(1<<uint(i)) != 0 && t.PropertyFlags&props == props {
			return uint32(i), nil
		}
	}

	return 0, ErrNoMemory
}

func instanceExtensions(a *api) (map[string]bool, error) {
	var count uint32

	if res := a.enumInstExt(nil, &count, nil); res != 0 {
		return nil, fmt.Errorf("%w: enumerate instance extensions: %d", ErrNoVulkan, res)
	}

	exts := make([]extensionProperties, count)
	if count > 0 {
		if res := a.enumInstExt(nil, &count, &exts[0]); res != 0 {
			return nil, fmt.Errorf("%w: enumerate instance extensions: %d", ErrNoVulkan, res)
		}
	}

	has := map[string]bool{}
	for _, e := range exts {
		has[bytesToString(e.Name[:])] = true
	}

	return has, nil
}

func extensionPointers(list []string) ([]*byte, []unsafe.Pointer) {
	ptrs := make([]*byte, len(list))

	raw := make([]unsafe.Pointer, len(list))
	for i, n := range list {
		ptrs[i], _ = syscall.BytePtrFromString(n)
		raw[i] = unsafe.Pointer(ptrs[i])
	}

	return ptrs, raw
}

func (a *api) createWithExtensions(ci *instanceCreateInfo, inst *uint64, list []string) int32 {
	ptrs, raw := extensionPointers(list)

	ci.EnabledExtensionCount, ci.PPEnabledExtensionNames = uint32(len(raw)), nil

	if len(raw) > 0 {
		ci.PPEnabledExtensionNames = &raw[0]
	}

	res := a.createInstance(ci, nil, inst)

	runtime.KeepAlive(ptrs)
	runtime.KeepAlive(raw)

	return res
}

func (a *api) checkHeadless(inst uint64) bool {
	if a.createHeadlessSurface == nil {
		return false
	}

	hs := headlessSurfaceCreateInfoEXT{SType: stHeadlessSurfaceCreateInfoEXT}

	var surface uint64

	if res := a.createHeadlessSurface(inst, &hs, nil, &surface); res != 0 || surface == 0 {
		return false
	}

	a.destroySurface(inst, surface, nil)

	return true
}

func enabledExtensions(wantSurface, hasHeadless, useDebug bool) []string {
	var extNames []string

	if wantSurface {
		extNames = append(extNames, "VK_KHR_surface", "VK_KHR_xlib_surface")
	} else if hasHeadless {
		extNames = append(extNames, "VK_KHR_surface", "VK_EXT_headless_surface")
	}

	if useDebug {
		extNames = append(extNames, "VK_EXT_debug_utils")
	}

	return extNames
}
