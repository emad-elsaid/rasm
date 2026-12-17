//go:build linux && !js

// Vulkan ABI subset: the enums, structs and sizes the presenter needs.
// Field order and types mirror vulkan_core.h so Go's layout rules
// give the same offsets; size_test.go pins every struct.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import "unsafe"

// VkStructureType values, in header order.
const (
	stApplicationInfo                  = 0
	stInstanceCreateInfo               = 1
	stDeviceQueueCreateInfo            = 2
	stDeviceCreateInfo                 = 3
	stSubmitInfo                       = 4
	stMemoryAllocateInfo               = 5
	stFenceCreateInfo                  = 8
	stBufferCreateInfo                 = 12
	stImageCreateInfo                  = 14
	stImageViewCreateInfo              = 15
	stShaderModuleCreateInfo           = 16
	stBufferImageCopy                  = 17
	stPipelineShaderStageCreateInfo    = 18
	stPipelineVertexInputState         = 19
	stPipelineInputAssemblyState       = 20
	stPipelineViewportState            = 22
	stPipelineRasterizationState       = 23
	stPipelineMultisampleState         = 24
	stPipelineColorBlendState          = 26
	stPipelineDynamicState             = 27
	stGraphicsPipelineCreateInfo       = 28
	stPipelineLayoutCreateInfo         = 30
	stSamplerCreateInfo                = 31
	stDescriptorSetLayoutCreateInfo    = 32
	stDescriptorPoolCreateInfo         = 33
	stDescriptorSetAllocateInfo        = 34
	stWriteDescriptorSet               = 35
	stFramebufferCreateInfo            = 37
	stRenderPassCreateInfo             = 38
	stCommandPoolCreateInfo            = 39
	stCommandBufferAllocateInfo        = 40
	stCommandBufferBeginInfo           = 42
	stRenderPassBeginInfo              = 43
	stImageMemoryBarrier               = 46
	stHeadlessSurfaceCreateInfoEXT     = 1000257000
	stCopyImageToBufferInfo2           = 1000266001
	stCopyBufferToImageInfo2           = 1000266002
	stBufferImageCopy2                 = 1000266008
	stCopyImageInfo2                   = 1000266000
	stBlitImageInfo2                   = 1000266003
	stImageCopy2                       = 1000266004
	stImageBlit2                       = 1000266005
	stXlibSurfaceCreateInfoKHR         = 1000004000
	stSwapchainCreateInfoKHR           = 1000001000
	stPresentInfoKHR                   = 1000001001
	stSemaphoreCreateInfo              = 9
	stDebugUtilsMessengerCreateInfoEXT = 1000128004
)

// Formats, layouts and flags.
const (
	vkFormatRGBA8UNorm = 37
	vkFormatBGRA8UNorm = 44

	vkImageTilingOptimal    = 0
	vkImageType2D           = 1
	vkImageViewType2D       = 1
	vkSharingModeExclusive  = 0
	vkSharingModeConcurrent = 1

	vkImageUsageTransferSrc     = 0x0001
	vkImageUsageTransferDst     = 0x0002
	vkImageUsageSampled         = 0x0004
	vkImageUsageColorAttachment = 0x0010

	vkImageLayoutUndefined       = 0
	vkImageLayoutGeneral         = 1
	vkImageLayoutColorAttachment = 2
	vkImageLayoutShaderReadOnly  = 5
	vkImageLayoutTransferSrc     = 6
	vkImageLayoutTransferDst     = 7
	vkImageLayoutPresentSrc      = 1000001002

	vkCompositeAlphaOpaque    = 0x00000001
	vkCompositeAlphaInherit   = 0x00000008
	vkPresentModeFifo         = 2
	vkColorSpaceSRGBNonlinear = 0

	vkImageAspectColor     = 0x0001
	vkSampleCount1         = 0x0001
	vkAttachmentLoadClear  = 1
	vkAttachmentStoreStore = 0

	vkBufferUsageTransferSrc = 0x0001
	vkBufferUsageTransferDst = 0x0002
	vkBufferUsageVertex      = 0x0080

	vkMemoryPropertyDeviceLocal  = 0x0001
	vkMemoryPropertyHostVisible  = 0x0002
	vkMemoryPropertyHostCoherent = 0x0004

	vkQueueGraphics        = 0x0001
	vkCommandPoolReset     = 0x0002
	vkCommandBufferPrimary = 0
	vkCommandBufferOneTime = 0x0001

	vkPipelineBindPointGraphics = 0
	vkPrimitiveTriangleList     = 3
	vkPolygonModeFill           = 0
	vkCullModeNone              = 0
	vkFrontFaceCCW              = 0

	vkDynamicViewport       = 0
	vkDynamicScissor        = 1
	vkDynamicBlendConstants = 4

	vkBlendFactorOne              = 1
	vkBlendFactorOneMinusSrcColor = 3
	vkBlendFactorConstantColor    = 10
	vkBlendFactorOneMinusSrcAlpha = 7
	vkBlendOpAdd                  = 0
	vkColorComponentRGBA          = 0x0000000F

	vkShaderStageVertex   = 0x0001
	vkShaderStageFragment = 0x0010

	vkDescriptorTypeCombinedImageSampler = 1
	vkFilterNearest                      = 0
	vkFilterLinear                       = 1
	vkSamplerMipmapNearest               = 0
	vkSamplerAddressClampToEdge          = 2

	vkPipelineStageAllCommands  = 0x00010000
	vkPipelineStageBottomOfPipe = 0x00002000
	vkAccessMemoryRead          = 0x00008000
	vkAccessMemoryWrite         = 0x00010000
	vkAccessTransferWrite       = 0x00001000

	vkSuccess           = 0
	vkSuboptimal        = 1000001003
	vkErrorOutOfDate    = -1000001004
	vkQueueFamilyIgnore = 0xFFFFFFFF

	debugSeverityError   = 0x00001000
	debugSeverityWarning = 0x00000100
	debugTypeGeneral     = 0x00000001
	debugTypeValidation  = 0x00000002
	debugTypePerformance = 0x00000004
)

// Vulkan structs. Field order and types mirror the headers; unused slots
// stay as padding so sizes and offsets match the C ABI.
type applicationInfo struct {
	SType              uint32
	PNext              unsafe.Pointer
	PApplicationName   *byte
	ApplicationVersion uint32
	PEngineName        *byte
	EngineVersion      uint32
	APIVersion         uint32
}

type instanceCreateInfo struct {
	SType                   uint32
	PNext                   unsafe.Pointer
	Flags                   uint32
	PApplicationInfo        *applicationInfo
	EnabledLayerCount       uint32
	PPEnabledLayerNames     *unsafe.Pointer
	EnabledExtensionCount   uint32
	PPEnabledExtensionNames *unsafe.Pointer
}

type extensionProperties struct {
	Name     [256]byte
	SpecVers uint32
}

type layerProperties struct {
	LayerName             [256]byte
	SpecVersion           uint32
	ImplementationVersion uint32
	Description           [256]byte
}

// debugUtilsMessengerCreateInfoEXT is the VK_EXT_debug_utils messenger.
type debugUtilsMessengerCreateInfoEXT struct {
	SType           uint32
	PNext           unsafe.Pointer
	Flags           uint32
	MessageSeverity uint32
	MessageType     uint32
	PfnCallback     uintptr
	PUserData       unsafe.Pointer
}

// debugCallbackData is the callback data prefix up to pMessage; the full
// struct continues with labels and objects, which the printer ignores.
type debugCallbackData struct {
	SType      uint32
	PNext      unsafe.Pointer
	Flags      uint32
	PMessageID *byte
	MessageID  int32
	PMessage   *byte
}

type physicalDeviceProperties struct {
	APIVersion        uint32
	DriverVersion     uint32
	VendorID          uint32
	DeviceID          uint32
	DeviceType        uint32
	DeviceName        [256]byte
	PipelineCacheUUID [16]byte
	_                 [4]byte
	Limits            [512]byte
	SparseProperties  [20]byte
	_                 [4]byte
}

type queueFamilyProperties struct {
	QueueFlags                  uint32
	QueueCount                  uint32
	TimestampValidBits          uint32
	MinImageTransferGranularity extent3D
}

type extent3D struct {
	Width  uint32
	Height uint32
	Depth  uint32
}

type deviceQueueCreateInfo struct {
	SType            uint32
	PNext            unsafe.Pointer
	Flags            uint32
	QueueFamilyIndex uint32
	QueueCount       uint32
	PQueuePriorities *float32
}

type physicalDeviceFeatures struct {
	Raw [55]uint32
}

type deviceCreateInfo struct {
	SType                   uint32
	PNext                   unsafe.Pointer
	Flags                   uint32
	QueueCreateInfoCount    uint32
	PQueueCreateInfos       *deviceQueueCreateInfo
	EnabledLayerCount       uint32
	PPEnabledLayerNames     *unsafe.Pointer
	EnabledExtensionCount   uint32
	PPEnabledExtensionNames *unsafe.Pointer
	PEnabledFeatures        *physicalDeviceFeatures
}

type memoryType struct {
	PropertyFlags uint32
	HeapIndex     uint32
}

type memoryHeap struct {
	Size  uint64
	Flags uint32
}

type physicalDeviceMemoryProperties struct {
	MemoryTypeCount uint32
	MemoryTypes     [32]memoryType
	MemoryHeapCount uint32
	MemoryHeaps     [16]memoryHeap
}

type memoryRequirements struct {
	Size           uint64
	Alignment      uint64
	MemoryTypeBits uint32
}

type memoryAllocateInfo struct {
	SType           uint32
	PNext           unsafe.Pointer
	AllocationSize  uint64
	MemoryTypeIndex uint32
}

type bufferCreateInfo struct {
	SType                 uint32
	PNext                 unsafe.Pointer
	Flags                 uint32
	Size                  uint64
	Usage                 uint32
	SharingMode           uint32
	QueueFamilyIndexCount uint32
	PQueueFamilyIndices   *uint32
}

type imageCreateInfo struct {
	SType                 uint32
	PNext                 unsafe.Pointer
	Flags                 uint32
	ImageType             uint32
	Format                uint32
	Extent                extent3D
	MipLevels             uint32
	ArrayLayers           uint32
	Samples               uint32
	Tiling                uint32
	Usage                 uint32
	SharingMode           uint32
	QueueFamilyIndexCount uint32
	PQueueFamilyIndices   *uint32
	InitialLayout         uint32
}

type componentMapping struct {
	R uint32
	G uint32
	B uint32
	A uint32
}

type imageSubresourceRange struct {
	AspectMask     uint32
	BaseMipLevel   uint32
	LevelCount     uint32
	BaseArrayLayer uint32
	LayerCount     uint32
}

type imageViewCreateInfo struct {
	SType            uint32
	PNext            unsafe.Pointer
	Flags            uint32
	Image            uint64
	ViewType         uint32
	Format           uint32
	Components       componentMapping
	SubresourceRange imageSubresourceRange
}

type shaderModuleCreateInfo struct {
	SType    uint32
	PNext    unsafe.Pointer
	Flags    uint32
	CodeSize uintptr
	PCode    *uint32
}

type pipelineShaderStageCreateInfo struct {
	SType               uint32
	PNext               unsafe.Pointer
	Flags               uint32
	Stage               uint32
	Module              uint64
	PName               *byte
	PSpecializationInfo unsafe.Pointer
}

type vertexInputBindingDescription struct {
	Binding   uint32
	Stride    uint32
	InputRate uint32
}

type vertexInputAttributeDescription struct {
	Location uint32
	Binding  uint32
	Format   uint32
	Offset   uint32
}

type pipelineVertexInputStateCreateInfo struct {
	SType                           uint32
	PNext                           unsafe.Pointer
	Flags                           uint32
	VertexBindingDescriptionCount   uint32
	PVertexBindingDescriptions      *vertexInputBindingDescription
	VertexAttributeDescriptionCount uint32
	PVertexAttributeDescriptions    *vertexInputAttributeDescription
}

type pipelineInputAssemblyStateCreateInfo struct {
	SType                  uint32
	PNext                  unsafe.Pointer
	Flags                  uint32
	Topology               uint32
	PrimitiveRestartEnable uint32
}

type viewport struct {
	X        float32
	Y        float32
	Width    float32
	Height   float32
	MinDepth float32
	MaxDepth float32
}

type rect2D struct {
	Offset offset2D
	Extent extent2D
}

type offset2D struct {
	X int32
	Y int32
}

type extent2D struct {
	Width  uint32
	Height uint32
}

type pipelineViewportStateCreateInfo struct {
	SType         uint32
	PNext         unsafe.Pointer
	Flags         uint32
	ViewportCount uint32
	PViewports    *viewport
	ScissorCount  uint32
	PScissors     *rect2D
}

type pipelineRasterizationStateCreateInfo struct {
	SType                   uint32
	PNext                   unsafe.Pointer
	Flags                   uint32
	DepthClampEnable        uint32
	RasterizerDiscardEnable uint32
	PolygonMode             uint32
	CullMode                uint32
	FrontFace               uint32
	DepthBiasEnable         uint32
	DepthBiasConstantFactor float32
	DepthBiasClamp          float32
	DepthBiasSlopeFactor    float32
	LineWidth               float32
}

type pipelineMultisampleStateCreateInfo struct {
	SType                 uint32
	PNext                 unsafe.Pointer
	Flags                 uint32
	RasterizationSamples  uint32
	SampleShadingEnable   uint32
	MinSampleShading      float32
	PSampleMask           *uint32
	AlphaToCoverageEnable uint32
	AlphaToOneEnable      uint32
}

type pipelineColorBlendAttachmentState struct {
	BlendEnable         uint32
	SrcColorBlendFactor uint32
	DstColorBlendFactor uint32
	ColorBlendOp        uint32
	SrcAlphaBlendFactor uint32
	DstAlphaBlendFactor uint32
	AlphaBlendOp        uint32
	ColorWriteMask      uint32
}

type pipelineColorBlendStateCreateInfo struct {
	SType           uint32
	PNext           unsafe.Pointer
	Flags           uint32
	LogicOpEnable   uint32
	LogicOp         uint32
	AttachmentCount uint32
	PAttachments    *pipelineColorBlendAttachmentState
	BlendConstants  [4]float32
}

type pipelineDynamicStateCreateInfo struct {
	SType             uint32
	PNext             unsafe.Pointer
	Flags             uint32
	DynamicStateCount uint32
	PDynamicStates    *uint32
}

type pushConstantRange struct {
	StageFlags uint32
	Offset     uint32
	Size       uint32
}

type pipelineLayoutCreateInfo struct {
	SType                  uint32
	PNext                  unsafe.Pointer
	Flags                  uint32
	SetLayoutCount         uint32
	PSetLayouts            *uint64
	PushConstantRangeCount uint32
	PPushConstantRanges    *pushConstantRange
}

type graphicsPipelineCreateInfo struct {
	SType               uint32
	PNext               unsafe.Pointer
	Flags               uint32
	StageCount          uint32
	PStages             *pipelineShaderStageCreateInfo
	PVertexInputState   *pipelineVertexInputStateCreateInfo
	PInputAssemblyState *pipelineInputAssemblyStateCreateInfo
	PTessellationState  unsafe.Pointer
	PViewportState      *pipelineViewportStateCreateInfo
	PRasterizationState *pipelineRasterizationStateCreateInfo
	PMultisampleState   *pipelineMultisampleStateCreateInfo
	PDepthStencilState  unsafe.Pointer
	PColorBlendState    *pipelineColorBlendStateCreateInfo
	PDynamicState       *pipelineDynamicStateCreateInfo
	Layout              uint64
	RenderPass          uint64
	Subpass             uint32
	BasePipelineHandle  uint64
	BasePipelineIndex   int32
}

type attachmentDescription struct {
	Flags          uint32
	Format         uint32
	Samples        uint32
	LoadOp         uint32
	StoreOp        uint32
	StencilLoadOp  uint32
	StencilStoreOp uint32
	InitialLayout  uint32
	FinalLayout    uint32
}

type attachmentReference struct {
	Attachment uint32
	Layout     uint32
}

type subpassDescription struct {
	Flags                   uint32
	PipelineBindPoint       uint32
	InputAttachmentCount    uint32
	PInputAttachments       *attachmentReference
	ColorAttachmentCount    uint32
	PColorAttachments       *attachmentReference
	PResolveAttachments     *attachmentReference
	PDepthStencilAttachment *attachmentReference
	PreserveAttachmentCount uint32
	PPreserveAttachments    *uint32
}

type subpassDependency struct {
	SrcSubpass      uint32
	DstSubpass      uint32
	SrcStageMask    uint32
	DstStageMask    uint32
	SrcAccessMask   uint32
	DstAccessMask   uint32
	DependencyFlags uint32
}

type renderPassCreateInfo struct {
	SType           uint32
	PNext           unsafe.Pointer
	Flags           uint32
	AttachmentCount uint32
	PAttachments    *attachmentDescription
	SubpassCount    uint32
	PSubpasses      *subpassDescription
	DependencyCount uint32
	PDependencies   *subpassDependency
}

type framebufferCreateInfo struct {
	SType           uint32
	PNext           unsafe.Pointer
	Flags           uint32
	RenderPass      uint64
	AttachmentCount uint32
	PAttachments    *uint64
	Width           uint32
	Height          uint32
	Layers          uint32
}

type clearColorValue struct {
	Float32 [4]float32
}

type clearValue struct {
	Color clearColorValue
}

type clearAttachment struct {
	AspectMask      uint32
	ColorAttachment uint32
	ClearValue      clearValue
}

type clearRect struct {
	Rect           rect2D
	BaseArrayLayer uint32
	LayerCount     uint32
}

type imageMemoryBarrier struct {
	SType               uint32
	PNext               unsafe.Pointer
	SrcAccessMask       uint32
	DstAccessMask       uint32
	OldLayout           uint32
	NewLayout           uint32
	SrcQueueFamilyIndex uint32
	DstQueueFamilyIndex uint32
	Image               uint64
	SubresourceRange    imageSubresourceRange
}

// bufferImageCopy is layout-identical to VkBufferImageCopy2; the *2 copies
// only change sType, so one struct serves both.
type bufferImageCopy struct {
	SType             uint32
	PNext             unsafe.Pointer
	BufferOffset      uint64
	BufferRowLength   uint32
	BufferImageHeight uint32
	ImageSubresource  imageSubresourceLayers
	ImageOffset       offset3D
	ImageExtent       extent3D
}

type imageSubresourceLayers struct {
	AspectMask     uint32
	MipLevel       uint32
	BaseArrayLayer uint32
	LayerCount     uint32
}

type offset3D struct {
	X int32
	Y int32
	Z int32
}

type copyImageToBufferInfo2 struct {
	SType          uint32
	PNext          unsafe.Pointer
	SrcImage       uint64
	SrcImageLayout uint32
	DstBuffer      uint64
	RegionCount    uint32
	PRegions       *bufferImageCopy
}

type copyBufferToImageInfo2 struct {
	SType          uint32
	PNext          unsafe.Pointer
	SrcBuffer      uint64
	DstImage       uint64
	DstImageLayout uint32
	RegionCount    uint32
	PRegions       *bufferImageCopy
}

type commandPoolCreateInfo struct {
	SType            uint32
	PNext            unsafe.Pointer
	Flags            uint32
	QueueFamilyIndex uint32
}

type commandBufferAllocateInfo struct {
	SType              uint32
	PNext              unsafe.Pointer
	CommandPool        uint64
	Level              uint32
	CommandBufferCount uint32
}

type commandBufferBeginInfo struct {
	SType            uint32
	PNext            unsafe.Pointer
	Flags            uint32
	PInheritanceInfo unsafe.Pointer
}

type renderPassBeginInfo struct {
	SType           uint32
	PNext           unsafe.Pointer
	RenderPass      uint64
	Framebuffer     uint64
	RenderArea      rect2D
	ClearValueCount uint32
	PClearValues    *clearValue
}

type fenceCreateInfo struct {
	SType uint32
	PNext unsafe.Pointer
	Flags uint32
}

type submitInfo struct {
	SType                uint32
	PNext                unsafe.Pointer
	WaitSemaphoreCount   uint32
	PWaitSemaphores      *uint64
	PWaitDstStageMask    *uint32
	CommandBufferCount   uint32
	PCommandBuffers      *uint64
	SignalSemaphoreCount uint32
	PSignalSemaphores    *uint64
}

type samplerCreateInfo struct {
	SType                   uint32
	PNext                   unsafe.Pointer
	Flags                   uint32
	MagFilter               uint32
	MinFilter               uint32
	MipmapMode              uint32
	AddressModeU            uint32
	AddressModeV            uint32
	AddressModeW            uint32
	MipLodBias              float32
	AnisotropyEnable        uint32
	MaxAnisotropy           float32
	CompareEnable           uint32
	CompareOp               uint32
	MinLod                  float32
	MaxLod                  float32
	BorderColor             uint32
	UnnormalizedCoordinates uint32
}

type descriptorSetLayoutBinding struct {
	Binding            uint32
	DescriptorType     uint32
	DescriptorCount    uint32
	StageFlags         uint32
	PImmutableSamplers *uint64
}

type descriptorSetLayoutCreateInfo struct {
	SType        uint32
	PNext        unsafe.Pointer
	Flags        uint32
	BindingCount uint32
	PBindings    *descriptorSetLayoutBinding
}

type descriptorPoolSize struct {
	Type            uint32
	DescriptorCount uint32
}

type descriptorPoolCreateInfo struct {
	SType         uint32
	PNext         unsafe.Pointer
	Flags         uint32
	MaxSets       uint32
	PoolSizeCount uint32
	PPoolSizes    *descriptorPoolSize
}

type descriptorSetAllocateInfo struct {
	SType              uint32
	PNext              unsafe.Pointer
	DescriptorPool     uint64
	DescriptorSetCount uint32
	PSetLayouts        *uint64
}

type descriptorImageInfo struct {
	Sampler     uint64
	ImageView   uint64
	ImageLayout uint32
}

type writeDescriptorSet struct {
	SType            uint32
	PNext            unsafe.Pointer
	DstSet           uint64
	DstBinding       uint32
	DstArrayElement  uint32
	DescriptorCount  uint32
	DescriptorType   uint32
	PImageInfo       *descriptorImageInfo
	PBufferInfo      unsafe.Pointer
	PTexelBufferView *uint64
}

type headlessSurfaceCreateInfoEXT struct {
	SType uint32
	PNext unsafe.Pointer
	Flags uint32
}

// xlibSurfaceCreateInfoKHR wraps an Xlib Display* and Window.
type xlibSurfaceCreateInfoKHR struct {
	SType  uint32
	PNext  unsafe.Pointer
	Flags  uint32
	Dpy    uintptr
	Window uintptr
}

type surfaceCapabilities struct {
	MinImageCount           uint32
	MaxImageCount           uint32
	CurrentExtent           extent2D
	MinImageExtent          extent2D
	MaxImageExtent          extent2D
	MaxImageArrayLayers     uint32
	SupportedTransforms     uint32
	CurrentTransform        uint32
	SupportedCompositeAlpha uint32
	SupportedUsageFlags     uint32
}

type surfaceFormat struct {
	Format     uint32
	ColorSpace uint32
}

type swapchainCreateInfo struct {
	SType                 uint32
	PNext                 unsafe.Pointer
	Flags                 uint32
	Surface               uint64
	MinImageCount         uint32
	ImageFormat           uint32
	ImageColorSpace       uint32
	ImageExtent           extent2D
	ImageArrayLayers      uint32
	ImageUsage            uint32
	ImageSharingMode      uint32
	QueueFamilyIndexCount uint32
	PQueueFamilyIndices   *uint32
	PreTransform          uint32
	CompositeAlpha        uint32
	PresentMode           uint32
	Clipped               uint32
	OldSwapchain          uint64
}

type presentInfo struct {
	SType              uint32
	PNext              unsafe.Pointer
	WaitSemaphoreCount uint32
	PWaitSemaphores    *uint64
	SwapchainCount     uint32
	PSwapchains        *uint64
	PImageIndices      *uint32
	PResults           *int32
}

type semaphoreCreateInfo struct {
	SType uint32
	PNext unsafe.Pointer
	Flags uint32
}

// imageCopy2 is one VkImageCopy2 region.
type imageCopy2 struct {
	SType          uint32
	PNext          unsafe.Pointer
	SrcSubresource imageSubresourceLayers
	SrcOffset      offset3D
	DstSubresource imageSubresourceLayers
	DstOffset      offset3D
	Extent         extent3D
}

type copyImageInfo2 struct {
	SType          uint32
	PNext          unsafe.Pointer
	SrcImage       uint64
	SrcImageLayout uint32
	DstImage       uint64
	DstImageLayout uint32
	RegionCount    uint32
	PRegions       *imageCopy2
}

// imageBlit2 is one VkImageBlit2 region.
type imageBlit2 struct {
	SType          uint32
	PNext          unsafe.Pointer
	SrcSubresource imageSubresourceLayers
	SrcOffsets     [2]offset3D
	DstSubresource imageSubresourceLayers
	DstOffsets     [2]offset3D
}

type blitImageInfo2 struct {
	SType          uint32
	PNext          unsafe.Pointer
	SrcImage       uint64
	SrcImageLayout uint32
	DstImage       uint64
	DstImageLayout uint32
	RegionCount    uint32
	PRegions       *imageBlit2
	Filter         uint32
}
