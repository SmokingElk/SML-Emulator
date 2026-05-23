package gpuscheme

import (
	"fmt"

	"github.com/rajveermalviya/go-webgpu/wgpu"
	scheme "gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"
)

type gpuScheme struct {
	built bool

	elements    []scheme.Element
	borderParts []scheme.BorderPart

	currentSignal    []uint32
	nextSignal       []uint32
	configuration    []uint32
	sources          []uint32
	switchNextSignal []uint32
	timerPeriodMask  []uint32
	timerQueue       []uint32

	wgpu *wgpuContext

	bCurrentSignal    *wgpu.Buffer
	bNextSignal       *wgpu.Buffer
	bConfiguration    *wgpu.Buffer
	bSources          *wgpu.Buffer
	bSwitchNextSignal *wgpu.Buffer
	bTimerPeriodMask  *wgpu.Buffer
	bTimerQueue       *wgpu.Buffer
	readbackNext      *wgpu.Buffer

	bgl      *wgpu.BindGroupLayout
	bg0      *wgpu.BindGroup
	bg1      *wgpu.BindGroup
	pipeline *wgpu.ComputePipeline
	swap     bool
}

func (s *gpuScheme) bind(e *gpuElement) {
	e.id = scheme.ElementId(len(s.elements))
	e.scheme = s
}

func (s *gpuScheme) addElement(e scheme.Element) {
	s.elements = append(s.elements, e)
}

func (s *gpuScheme) getSignal(id scheme.ElementId) scheme.Signal {
	if s.currentSignal[id] > 0 {
		return scheme.High
	}

	return scheme.Low
}

func (s *gpuScheme) setSwitchNextSignal(id scheme.ElementId, power scheme.Signal) {
	if !s.built {
		return
	}

	if power == scheme.High {
		s.switchNextSignal[id] = 1
		return
	}

	s.switchNextSignal[id] = 0
}

func (s *gpuScheme) Tick() {
	s.Ticks(1)
}

func (s *gpuScheme) Ticks(n uint) {
	if len(s.elements) == 0 {
		return
	}

	for range n {
		s.calcNextState()

		for _, part := range s.borderParts {
			part.CalcNextState()
		}

		// s.bCurrentSignal, s.bNextSignal = s.bNextSignal, s.bCurrentSignal
		s.readBack()

		for _, part := range s.borderParts {
			part.UpdateState()
		}
	}
}

func (s *gpuScheme) Close() {
	s.wgpu.close()
}

func (s *gpuScheme) calcNextState() {
	q := s.wgpu.Queue
	d := s.wgpu.Device

	// 2) Записать команды: dispatch compute

	q.WriteBuffer(s.bSwitchNextSignal, 0, u32ToBytes(s.switchNextSignal))

	enc, err := d.CreateCommandEncoder(&wgpu.CommandEncoderDescriptor{Label: "schemeEncoder"})

	if err != nil {
		panic(fmt.Errorf("failed to create command buffer: %w", err))
	}

	pass := enc.BeginComputePass(&wgpu.ComputePassDescriptor{Label: "schemeComputePass"})
	pass.SetPipeline(s.pipeline)
	if !s.swap {
		pass.SetBindGroup(0, s.bg0, nil)
	} else {
		pass.SetBindGroup(0, s.bg1, nil)
	}

	const wgSize = 256
	n := uint32(len(s.nextSignal))
	// numGroups должно быть кратно wgSize, эта формула - просто округление вверх до ближайшего числа кратного wgSize
	numGroups := (n + wgSize - 1) / wgSize
	pass.DispatchWorkgroups(numGroups, 1, 1)

	pass.End()
	pass.Release()

	// 3) Скопировать результат nextSignal в staging readback буфер
	if !s.swap {
		enc.CopyBufferToBuffer(s.bNextSignal, 0, s.readbackNext, 0, alignUp(byteSizeU32(len(s.nextSignal))))
	} else {
		enc.CopyBufferToBuffer(s.bCurrentSignal, 0, s.readbackNext, 0, alignUp(byteSizeU32(len(s.currentSignal))))
	}

	s.swap = !s.swap

	cmd, err := enc.Finish(&wgpu.CommandBufferDescriptor{Label: "schemeCmd"})
	if err != nil {
		panic(fmt.Errorf("failed to finish command encoder: %w", err))
	}

	enc.Release()

	// 4) Отправить на GPU
	q.Submit(cmd)
	cmd.Release()

	done := make(chan struct{})
	q.OnSubmittedWorkDone(func(qwds wgpu.QueueWorkDoneStatus) {
		close(done)
	})

	for {
		select {
		case <-done:
			return
		default:
			d.Poll(true, nil)
		}
	}
}

func (s *gpuScheme) readBack() {
	d := s.wgpu.Device

	done := make(chan struct{})
	var mappedNext []byte
	err := s.readbackNext.MapAsync(wgpu.MapMode_Read, 0, alignUp(byteSizeU32(len(s.nextSignal))),
		func(status wgpu.BufferMapAsyncStatus) {
			if status != wgpu.BufferMapAsyncStatus_Success {
				close(done)
				return
			}

			mappedNext = s.readbackNext.GetMappedRange(0, uint(byteSizeU32(len(s.nextSignal))))
			close(done)
		})

	if err != nil {
		fmt.Println(err.Error())
	}

	waitMapping := true
	for waitMapping {
		select {
		case <-done:
			waitMapping = false
		default:
			d.Poll(true, nil)
		}
	}

	if len(mappedNext) == len(s.nextSignal)*4 {
		bytesToU32(s.currentSignal, mappedNext)
	}
	s.readbackNext.Unmap()
}

const nextStateShader = `
@group(0) @binding(0) var<storage, read_write> currentSignal    : array<u32>;
@group(0) @binding(1) var<storage, read_write> nextSignal       : array<u32>;

@group(0) @binding(2) var<storage, read> configuration    : array<u32>;
@group(0) @binding(3) var<storage, read> sources          : array<u32>;
@group(0) @binding(4) var<storage, read> switchNextSignal : array<u32>;

@group(0) @binding(5) var<storage, read>       timerPeriodMask  : array<u32>;
@group(0) @binding(6) var<storage, read_write> timerQueue       : array<u32>;

fn anyHigh(sourcesFrom: u32, sourcesTo: u32) -> u32 {
    var j = sourcesFrom;
    while (j < sourcesTo) {
        let idx = sources[j];
        if (currentSignal[idx] != 0u) {
            return 1u;
        }
        j = j + 1u;
    }
    return 0u;
}

fn allHigh(sourcesFrom: u32, sourcesTo: u32) -> u32 {
    var j = sourcesFrom;
    while (j < sourcesTo) {
        let idx = sources[j];
        if (currentSignal[idx] == 0u) {
            return 0u;
        }
        j = j + 1u;
    }
    return 1u;
}

fn xorAll(sourcesFrom: u32, sourcesTo: u32) -> u32 {
    var acc: u32 = 0u;
    var j = sourcesFrom;
    while (j < sourcesTo) {
        let idx = sources[j];
        acc = acc ^ currentSignal[idx];
        j = j + 1u;
    }
    return acc;
}

@compute @workgroup_size(256)
fn main(@builtin(global_invocation_id) gid: vec3<u32>) {
    let i = gid.x;

    if (i >= arrayLength(&nextSignal)) {
        return;
    }
	
	let offsetIdx = 3u * i;
	let m           = configuration[offsetIdx];
	let sourcesFrom = configuration[offsetIdx + 1u];
	let sourcesTo   = configuration[offsetIdx + 2u];

    var out: u32 = 0u;

    switch (m) {
        // 0 - and
        case 0u: {
            out = allHigh(sourcesFrom, sourcesTo);
        }
        // 1 - or
        case 1u: {
            out = anyHigh(sourcesFrom, sourcesTo);
        }
        // 2 - xor
        case 2u: {
            out = xorAll(sourcesFrom, sourcesTo);
        }
        // 3 - nand
        case 3u: {
            out = 1u - allHigh(sourcesFrom, sourcesTo);
        }
        // 4 - nor
        case 4u: {
            out = 1u - anyHigh(sourcesFrom, sourcesTo);
        }
        // 5 - xnor
        case 5u: {
            out = 1u - xorAll(sourcesFrom, sourcesTo);
        }
        // 6 - switch
        case 6u: {
            out = switchNextSignal[i];
        }
        // 7 - timer
        case 7u: {
            let inSignal = anyHigh(sourcesFrom, sourcesTo);

            let newQueue = (timerQueue[i] << 1u) | inSignal;
            timerQueue[i] = newQueue;

            out = select(0u, 1u, (timerPeriodMask[i] & newQueue) != 0u);
        }
        default: {
            out = 0u;
        }
    }

	nextSignal[i] = out;
}
`
