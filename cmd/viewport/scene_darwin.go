//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/metal"
)

const msl = `#include <metal_stdlib>
using namespace metal;
` + clay + `
struct Vertex { packed_short3 pos; packed_short3 normal; };
struct Camera { float4 rotation; float2 scale; };
struct Varying { float4 pos [[position]]; float3 normal; };
vertex Varying geometry(uint id [[vertex_id]], const device Vertex *mesh [[buffer(0)]],
                        constant Camera &cam [[buffer(1)]]) {
    Vertex v = mesh[id];
    float3 p = orbit(float3(short3(v.pos)) * (2.0f / 32767.0f), cam.rotation);
    float3 n = orbit(float3(short3(v.normal)) / 32767.0f, cam.rotation);
    return {project(p, cam.scale), n};
}
fragment float4 shade(Varying v [[stage_in]]) { return lightClay(v.normal); }
`

const depth32 = 252

type scene struct {
	device, pipeline, vertices, depthState, depth objc.ID
	width, height                                 int
}

func send(id objc.ID, name string, args ...any) objc.ID {
	return id.Send(objc.RegisterName(name), args...)
}

func class(name string) objc.ID {
	return objc.ID(objc.GetClass(name))
}

func str(text string) objc.ID {
	return send(class("NSString"), "stringWithUTF8String:", text)
}

func newScene(ctx gpu.Context) (renderer, error) {
	device, ok := ctx.Device().(*metal.Device)
	if !ok {
		return nil, errors.New("viewport: expected a Metal device")
	}

	s := &scene{device: device.Handle()}
	if err := s.compile(); err != nil {
		return nil, err
	}

	desc := send(class("MTLDepthStencilDescriptor"), "new")

	defer send(desc, "release")

	send(desc, "setDepthCompareFunction:", 1)
	send(desc, "setDepthWriteEnabled:", true)

	s.depthState = send(s.device, "newDepthStencilStateWithDescriptor:", desc)
	s.vertices = send(s.device, "newBufferWithBytes:length:options:", unsafe.StringData(mesh), len(mesh), 0)

	if s.vertices == 0 || s.depthState == 0 {
		s.close()

		return nil, errors.New("viewport: Metal mesh allocation failed")
	}

	return s, nil
}

func metalError(problem objc.ID) error {
	if problem == 0 {
		return errors.New("viewport: Metal pipeline creation failed")
	}

	reason := objc.Send[string](send(problem, "localizedDescription"), objc.RegisterName("UTF8String"))

	return fmt.Errorf("viewport: Metal: %s", reason)
}

func (s *scene) compile() error {
	var problem objc.ID

	lib := send(s.device, "newLibraryWithSource:options:error:", str(msl), 0, &problem)

	if lib == 0 {
		return metalError(problem)
	}

	defer send(lib, "release")

	vs := send(lib, "newFunctionWithName:", str("geometry"))

	defer send(vs, "release")

	fs := send(lib, "newFunctionWithName:", str("shade"))

	defer send(fs, "release")

	desc := send(class("MTLRenderPipelineDescriptor"), "new")
	defer send(desc, "release")

	send(desc, "setVertexFunction:", vs)
	send(desc, "setFragmentFunction:", fs)
	send(desc, "setDepthAttachmentPixelFormat:", depth32)

	color := send(send(desc, "colorAttachments"), "objectAtIndexedSubscript:", 0)
	send(color, "setPixelFormat:", 80)

	s.pipeline = send(s.device, "newRenderPipelineStateWithDescriptor:error:", desc, &problem)
	if s.pipeline == 0 {
		return metalError(problem)
	}

	return nil
}

func (s *scene) resize(w, h int) error {
	desc := send(
		class("MTLTextureDescriptor"),
		"texture2DDescriptorWithPixelFormat:width:height:mipmapped:",
		depth32,
		w,
		h,
		false,
	)
	send(desc, "setStorageMode:", 2)
	send(desc, "setUsage:", 4)

	depth := send(s.device, "newTextureWithDescriptor:", desc)
	if depth == 0 {
		return errors.New("viewport: Metal depth allocation failed")
	}

	send(s.depth, "release")

	s.depth, s.width, s.height = depth, w, h

	return nil
}

func (s *scene) draw(ctx gpu.Context, cam camera) error {
	c, ok := ctx.(*metal.Context)
	if !ok {
		return errors.New("viewport: expected a Metal context")
	}

	w, h := ctx.Target().Size()

	if s.width != w || s.height != h {
		if err := s.resize(w, h); err != nil {
			return err
		}
	}

	pass := send(class("MTLRenderPassDescriptor"), "renderPassDescriptor")
	color := send(send(pass, "colorAttachments"), "objectAtIndexedSubscript:", 0)
	send(color, "setTexture:", c.Texture())
	send(color, "setLoadAction:", 2)
	send(color, "setStoreAction:", 1)
	send(color, "setClearColor:", struct{ R, G, B, A float64 }{.095, .115, .15, 1})

	depth := send(pass, "depthAttachment")
	send(depth, "setTexture:", s.depth)
	send(depth, "setLoadAction:", 2)
	send(depth, "setStoreAction:", 0)

	enc := send(c.CommandBuffer(), "renderCommandEncoderWithDescriptor:", pass)
	if enc == 0 {
		return errors.New("viewport: Metal encoder unavailable")
	}

	send(enc, "setRenderPipelineState:", s.pipeline)
	send(enc, "setDepthStencilState:", s.depthState)
	send(enc, "setVertexBuffer:offset:atIndex:", s.vertices, 0, 0)
	send(enc, "setVertexBytes:length:atIndex:", &cam, 32, 1)
	send(enc, "drawPrimitives:vertexStart:vertexCount:", 3, 0, len(mesh)/stride)
	send(enc, "endEncoding")

	return nil
}

func (s *scene) close() {
	for _, id := range []objc.ID{s.depth, s.depthState, s.vertices, s.pipeline} {
		send(id, "release")
	}
}
