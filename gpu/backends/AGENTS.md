# Backend contracts

- Trace primitive submission through `gpu/backends/internal/frame` before changing a driver. Keep device resources on their owning backend.
- Preserve `Sink.EndFrame` errors through `Context.Render`. Check failure cleanup, target resize, texture lifetime and damage across image reuse.
- `scripts/test --gpu` covers offscreen Linux GL and Vulkan. `scripts/virtual-desktop -race` exercises hosted paths; hardware DMA-BUF and zero-copy need `scripts/test --live`. Report platform-specific coverage separately.
