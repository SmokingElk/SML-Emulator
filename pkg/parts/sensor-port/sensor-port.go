package sensorport

import (
	"gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/port"
	"gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"
)

type SensorPort struct {
	elements []scheme.Sensor
}

func SensorToPort(elements []scheme.Sensor) port.SensorPort {
	if len(elements) == 0 {
		panic(port.ErrNonPositiveSize)
	}

	return &SensorPort{
		elements: elements,
	}
}

func (p *SensorPort) Size() uint {
	return uint(len(p.elements))
}

func (p *SensorPort) Capacity() uint {
	return 1 << p.Size()
}

func (p *SensorPort) ReadUint() uint {
	res := uint(0)
	pow := uint(1)

	for i := range p.Size() {
		if p.Single(i).GetState() == scheme.High {
			res += pow
		}

		pow *= 2
	}

	return res
}

func (p *SensorPort) ReadInt() int {
	res := 0
	pow := 1

	for i := range p.Size() - 1 {
		if p.Single(i).GetState() == scheme.High {
			res += pow
		}

		pow *= 2
	}

	if p.Single(p.Size()-1).GetState() == scheme.High {
		res -= pow
	}

	return res
}

func (p *SensorPort) AddSource(other port.SourcePort) {
	if p.Size() != other.Size() {
		panic(port.ErrIncompatible)
	}

	for i := range p.Size() {
		p.Single(i).AddSource(other.Single(i))
	}
}

func (p *SensorPort) AddSourceElement(src scheme.Source) {
	for i := range p.Size() {
		p.Single(i).AddSource(src)
	}
}

func (p *SensorPort) SubPort(from, to uint) port.SensorPort {
	if from >= p.Size() || to >= p.Size() {
		panic(port.ErrIndexOutOfRange)
	}

	if from >= to {
		panic(port.ErrNonPositiveSize)
	}

	return SensorToPort(p.elements[from:to])
}

func (p *SensorPort) Single(index uint) scheme.Sensor {
	if index >= p.Size() {
		panic(port.ErrIndexOutOfRange)
	}

	return p.elements[index]
}
