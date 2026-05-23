package gpuscheme

import (
	"fmt"

	"github.com/rajveermalviya/go-webgpu/wgpu"
)

type wgpuContext struct {
	Instance *wgpu.Instance
	Adapter  *wgpu.Adapter
	Device   *wgpu.Device
	Queue    *wgpu.Queue
}

func newWgpuContext() (*wgpuContext, error) {
	instance := wgpu.CreateInstance(nil)
	if instance == nil {
		return nil, fmt.Errorf("wgpu.CreateInstance returned nil")
	}

	adapter, err := instance.RequestAdapter(&wgpu.RequestAdapterOptions{
		ForceFallbackAdapter: false,
	})
	if err != nil {
		instance.Release()
		return nil, fmt.Errorf("request adapter: %w", err)
	}
	if adapter == nil {
		instance.Release()
		return nil, fmt.Errorf("no suitable adapter found")
	}

	device, err := adapter.RequestDevice(&wgpu.DeviceDescriptor{
		Label: "Main Device",
	})
	if err != nil {
		adapter.Release()
		instance.Release()
		return nil, fmt.Errorf("request device: %w", err)
	}
	if device == nil {
		adapter.Release()
		instance.Release()
		return nil, fmt.Errorf("request device returned nil")
	}

	queue := device.GetQueue()
	if queue == nil {
		device.Release()
		adapter.Release()
		instance.Release()
		return nil, fmt.Errorf("device.GetQueue returned nil")
	}

	return &wgpuContext{
		Instance: instance,
		Adapter:  adapter,
		Device:   device,
		Queue:    queue,
	}, nil
}

func (c *wgpuContext) close() {
	if c == nil {
		return
	}

	if c.Queue != nil {
		c.Queue.Release()
		c.Queue = nil
	}
	if c.Device != nil {
		c.Device.Release()
		c.Device = nil
	}
	if c.Adapter != nil {
		c.Adapter.Release()
		c.Adapter = nil
	}
	if c.Instance != nil {
		c.Instance.Release()
		c.Instance = nil
	}
}
