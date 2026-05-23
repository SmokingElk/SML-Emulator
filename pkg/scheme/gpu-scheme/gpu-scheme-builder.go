package gpuscheme

import (
	"encoding/binary"
	"fmt"
	"slices"

	"github.com/rajveermalviya/go-webgpu/wgpu"
	scheme "gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"
)

type gpuSchemeBuilder struct {
	scheme *gpuScheme
}

func NewGPUSchemeBuilder() scheme.SchemeBuilder {
	return &gpuSchemeBuilder{
		scheme: &gpuScheme{
			built:       false,
			elements:    make([]scheme.Element, 0),
			borderParts: make([]scheme.BorderPart, 0),
		},
	}
}

func (b *gpuSchemeBuilder) AddGate(mode scheme.GateMode) scheme.Gate {
	g := &gpuGate{
		gpuSensor: gpuSensor{
			sources: make(map[scheme.ElementId]struct{}),
		},
		mode: mode,
	}

	b.scheme.bind(&g.gpuElement)
	b.scheme.addElement(g)
	return g
}

func (b *gpuSchemeBuilder) AddSwitch(power scheme.Signal) scheme.Switch {
	s := &gpuSwitch{
		power: power,
	}

	b.scheme.bind(&s.gpuElement)
	b.scheme.addElement(s)
	return s
}

func (b *gpuSchemeBuilder) AddTimer(period scheme.TimerPeriod) scheme.Timer {
	if period == 0 {
		panic(scheme.ErrZeroTimerPeriod)
	}

	if period > MaxTimerPeriod {
		panic(ErrTimerPeriodIsTooLong)
	}

	t := &gpuTimer{
		gpuSensor: gpuSensor{
			sources: make(map[scheme.ElementId]struct{}),
		},
		period: period,
	}

	b.scheme.bind(&t.gpuElement)
	b.scheme.addElement(t)
	return t
}

func (b *gpuSchemeBuilder) ServeBorderPart(part scheme.BorderPart) {
	b.scheme.borderParts = append(b.scheme.borderParts, part)
}

func (b *gpuSchemeBuilder) Build() scheme.Scheme {
	s := b.scheme

	wgpu, err := newWgpuContext()
	if err != nil {
		panic(fmt.Errorf("failed to build scheme"))
	}

	s.wgpu = wgpu

	s.built = true

	elementsCount := len(s.elements)
	edgesCount := 0

	for _, e := range s.elements {
		switch sensor := e.(type) {
		case *gpuGate:
			edgesCount += len(sensor.sources)
		case *gpuTimer:
			edgesCount += len(sensor.sources)
		}
	}

	s.currentSignal = make([]uint32, elementsCount)
	s.nextSignal = make([]uint32, elementsCount)
	s.configuration = make([]uint32, elementsCount*3)

	s.sources = make([]uint32, edgesCount)

	s.switchNextSignal = make([]uint32, elementsCount)
	s.timerPeriodMask = make([]uint32, elementsCount)
	s.timerQueue = make([]uint32, elementsCount)

	offset := uint32(0)

	fillSources := func(i int, sources map[scheme.ElementId]struct{}) {
		s.configuration[3*i+1] = offset

		sourcesSorted := make([]uint32, 0, len(sources))
		for source := range sources {
			sourcesSorted = append(sourcesSorted, uint32(source))
		}

		slices.Sort(sourcesSorted)

		for _, source := range sourcesSorted {
			s.sources[offset] = source
			offset++
		}

		s.configuration[3*i+2] = offset
	}

	for i, e := range s.elements {
		s.currentSignal[i] = 0
		s.nextSignal[i] = 0

		switch element := e.(type) {
		case *gpuGate:
			mode, ok := gateModeMap[element.GetMode()]

			if !ok {
				panic("unknown gate type")
			}

			s.configuration[3*i] = mode

		case *gpuSwitch:
			s.configuration[3*i] = modeSwitch

			power := uint32(0)
			if element.power == scheme.High {
				power = 1
			}

			s.switchNextSignal[i] = power
			s.currentSignal[i] = power

		case *gpuTimer:
			s.configuration[3*i] = modeTimer
			s.timerPeriodMask[i] = 1 << (element.GetPeriod() - 1)
			s.timerQueue[i] = 0

		default:
			panic("unknown element type")
		}

		switch sensor := e.(type) {
		case *gpuGate:
			fillSources(i, sensor.sources)
		case *gpuTimer:
			fillSources(i, sensor.sources)
		}
	}

	b.initBuffers()

	return s
}

func (b *gpuSchemeBuilder) initBuffers() {
	s := b.scheme
	d := b.scheme.wgpu.Device
	q := b.scheme.wgpu.Queue

	// Создаём буферы.
	// Входные: storage + copy_dst (чтобы писать через Queue.WriteBuffer)
	// Выходной nextSignal: storage + copy_src (чтобы потом копировать в readback)
	s.bCurrentSignal = mustBuffer(d, "currentSignal", alignUp(byteSizeU32(len(s.currentSignal))),
		wgpu.BufferUsage_Storage|wgpu.BufferUsage_CopySrc|wgpu.BufferUsage_CopyDst)
	s.bNextSignal = mustBuffer(d, "nextSignal", alignUp(byteSizeU32(len(s.nextSignal))),
		wgpu.BufferUsage_Storage|wgpu.BufferUsage_CopySrc|wgpu.BufferUsage_CopyDst)

	s.bConfiguration = mustBuffer(d, "configuration", alignUp(byteSizeU32(len(s.configuration))),
		wgpu.BufferUsage_Storage|wgpu.BufferUsage_CopyDst)

	s.bSources = mustBuffer(d, "sources", alignUp(byteSizeU32(len(s.sources))),
		wgpu.BufferUsage_Storage|wgpu.BufferUsage_CopyDst)
	s.bSwitchNextSignal = mustBuffer(d, "switchNextSignal", alignUp(byteSizeU32(len(s.switchNextSignal))),
		wgpu.BufferUsage_Storage|wgpu.BufferUsage_CopyDst)

	s.bTimerPeriodMask = mustBuffer(d, "timerPeriodMask", alignUp(byteSizeU32(len(s.timerPeriodMask))),
		wgpu.BufferUsage_Storage|wgpu.BufferUsage_CopyDst)
	s.bTimerQueue = mustBuffer(d, "timerQueue", alignUp(byteSizeU32(len(s.timerQueue))),
		wgpu.BufferUsage_Storage|wgpu.BufferUsage_CopyDst)

	// staging-буфер для чтения результата nextSignal обратно на CPU
	s.readbackNext = mustBuffer(d, "readbackNextSignal", alignUp(byteSizeU32(len(s.nextSignal))),
		wgpu.BufferUsage_MapRead|wgpu.BufferUsage_CopyDst)

	q.WriteBuffer(s.bCurrentSignal, 0, u32ToBytes(s.currentSignal))
	q.WriteBuffer(s.bNextSignal, 0, u32ToBytes(s.nextSignal))
	q.WriteBuffer(s.bConfiguration, 0, u32ToBytes(s.configuration))
	q.WriteBuffer(s.bSources, 0, u32ToBytes(s.sources))
	q.WriteBuffer(s.bTimerPeriodMask, 0, u32ToBytes(s.timerPeriodMask))

	// BindGroupLayout
	var err error
	s.bgl, err = d.CreateBindGroupLayout(&wgpu.BindGroupLayoutDescriptor{
		Label: "schemeBGL",
		Entries: []wgpu.BindGroupLayoutEntry{
			{
				Binding:    0,
				Visibility: wgpu.ShaderStage_Compute,
				Buffer:     wgpu.BufferBindingLayout{Type: wgpu.BufferBindingType_Storage},
			},
			{
				Binding:    1,
				Visibility: wgpu.ShaderStage_Compute,
				Buffer:     wgpu.BufferBindingLayout{Type: wgpu.BufferBindingType_Storage},
			},
			{
				Binding:    2,
				Visibility: wgpu.ShaderStage_Compute,
				Buffer:     wgpu.BufferBindingLayout{Type: wgpu.BufferBindingType_ReadOnlyStorage},
			},
			{
				Binding:    3,
				Visibility: wgpu.ShaderStage_Compute,
				Buffer:     wgpu.BufferBindingLayout{Type: wgpu.BufferBindingType_ReadOnlyStorage},
			},
			{
				Binding:    4,
				Visibility: wgpu.ShaderStage_Compute,
				Buffer:     wgpu.BufferBindingLayout{Type: wgpu.BufferBindingType_ReadOnlyStorage},
			},
			{
				Binding:    5,
				Visibility: wgpu.ShaderStage_Compute,
				Buffer:     wgpu.BufferBindingLayout{Type: wgpu.BufferBindingType_ReadOnlyStorage},
			},
			{
				Binding:    6,
				Visibility: wgpu.ShaderStage_Compute,
				Buffer:     wgpu.BufferBindingLayout{Type: wgpu.BufferBindingType_Storage},
			},
		},
	})

	if err != nil {
		panic(fmt.Errorf("failed to create bind group layoyt: %w", err))
	}

	s.bg0, err = s.wgpu.Device.CreateBindGroup(&wgpu.BindGroupDescriptor{
		Label:  "schemeBG0",
		Layout: s.bgl,
		Entries: []wgpu.BindGroupEntry{
			{Binding: 0, Buffer: s.bCurrentSignal, Offset: 0, Size: alignUp(byteSizeU32(len(s.currentSignal)))},
			{Binding: 1, Buffer: s.bNextSignal, Offset: 0, Size: alignUp(byteSizeU32(len(s.nextSignal)))},
			{Binding: 2, Buffer: s.bConfiguration, Offset: 0, Size: alignUp(byteSizeU32(len(s.configuration)))},
			{Binding: 3, Buffer: s.bSources, Offset: 0, Size: alignUp(byteSizeU32(len(s.sources)))},
			{Binding: 4, Buffer: s.bSwitchNextSignal, Offset: 0, Size: alignUp(byteSizeU32(len(s.switchNextSignal)))},
			{Binding: 5, Buffer: s.bTimerPeriodMask, Offset: 0, Size: alignUp(byteSizeU32(len(s.timerPeriodMask)))},
			{Binding: 6, Buffer: s.bTimerQueue, Offset: 0, Size: alignUp(byteSizeU32(len(s.timerQueue)))},
		},
	})

	if err != nil {
		panic(fmt.Errorf("failed to create bind group: %w", err))
	}

	s.bg1, err = s.wgpu.Device.CreateBindGroup(&wgpu.BindGroupDescriptor{
		Label:  "schemeBG1",
		Layout: s.bgl,
		Entries: []wgpu.BindGroupEntry{
			{Binding: 0, Buffer: s.bNextSignal, Offset: 0, Size: alignUp(byteSizeU32(len(s.currentSignal)))},
			{Binding: 1, Buffer: s.bCurrentSignal, Offset: 0, Size: alignUp(byteSizeU32(len(s.nextSignal)))},
			{Binding: 2, Buffer: s.bConfiguration, Offset: 0, Size: alignUp(byteSizeU32(len(s.configuration)))},
			{Binding: 3, Buffer: s.bSources, Offset: 0, Size: alignUp(byteSizeU32(len(s.sources)))},
			{Binding: 4, Buffer: s.bSwitchNextSignal, Offset: 0, Size: alignUp(byteSizeU32(len(s.switchNextSignal)))},
			{Binding: 5, Buffer: s.bTimerPeriodMask, Offset: 0, Size: alignUp(byteSizeU32(len(s.timerPeriodMask)))},
			{Binding: 6, Buffer: s.bTimerQueue, Offset: 0, Size: alignUp(byteSizeU32(len(s.timerQueue)))},
		},
	})

	if err != nil {
		panic(fmt.Errorf("failed to create bind group: %w", err))
	}

	// Pipeline
	sh, err := d.CreateShaderModule(&wgpu.ShaderModuleDescriptor{
		Label: "schemeShader",
		WGSLDescriptor: &wgpu.ShaderModuleWGSLDescriptor{
			Code: nextStateShader,
		},
	})

	if err != nil {
		panic(fmt.Errorf("failed to create shader module: %w", err))
	}

	pl, err := d.CreatePipelineLayout(&wgpu.PipelineLayoutDescriptor{
		Label:            "schemePipelineLayout",
		BindGroupLayouts: []*wgpu.BindGroupLayout{s.bgl},
	})

	if err != nil {
		panic(fmt.Errorf("failed to create pipeline layout module: %w", err))
	}

	s.pipeline, err = d.CreateComputePipeline(&wgpu.ComputePipelineDescriptor{
		Label:  "schemeComputePipeline",
		Layout: pl,
		Compute: wgpu.ProgrammableStageDescriptor{
			Module:     sh,
			EntryPoint: "main",
		},
	})

	if err != nil {
		panic(fmt.Errorf("failed to create compute pipeline: %w", err))
	}
}

func alignUp(size uint64) uint64 {
	align := uint64(4)
	return (size + align - 1) / align * align
}

func byteSizeU32(n int) uint64 { return uint64(n) * 4 }

func mustBuffer(device *wgpu.Device, label string, size uint64, usage wgpu.BufferUsage) *wgpu.Buffer {
	buffer, err := device.CreateBuffer(&wgpu.BufferDescriptor{
		Label: label,
		Size:  size,
		Usage: usage,
	})

	if err != nil {
		panic(fmt.Errorf("failed to create buffer: %w", err))
	}

	return buffer
}

func u32ToBytes(src []uint32) []byte {
	b := make([]byte, len(src)*4)
	for i, v := range src {
		binary.LittleEndian.PutUint32(b[i*4:], v)
	}
	return b
}

func bytesToU32(dst []uint32, b []byte) {
	for i := range dst {
		dst[i] = binary.LittleEndian.Uint32(b[i*4:])
	}
}
