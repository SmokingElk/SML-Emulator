package sourceport

import (
	"gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/port"
	"gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"
)

type SourcePort struct {
	elements []scheme.Source
}

func SourceToPort(elements []scheme.Source) port.SourcePort {
	if len(elements) == 0 {
		panic(port.ErrNonPositiveSize)
	}

	return &SourcePort{
		elements: elements,
	}
}

func (p *SourcePort) Size() uint {
	return uint(len(p.elements))
}

func (p *SourcePort) Capacity() uint {
	return 1 << p.Size()
}

func (p *SourcePort) ReadUint() uint {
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

func (p *SourcePort) ReadInt() int {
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

func (p *SourcePort) Connect(other port.SensorPort) {
	if p.Size() != other.Size() {
		panic(port.ErrIncompatible)
	}

	for i := range p.Size() {
		p.Single(i).Connect(other.Single(i))
	}
}

func (p *SourcePort) ConnectElement(dst scheme.Sensor) {
	for i := range p.Size() {
		p.Single(i).Connect(dst)
	}
}

func (p *SourcePort) SubPort(from, to uint) port.SourcePort {
	if from >= p.Size() || to >= p.Size() {
		panic(port.ErrIndexOutOfRange)
	}

	if from >= to {
		panic(port.ErrNonPositiveSize)
	}

	return SourceToPort(p.elements[from:to])
}

func (p *SourcePort) Single(index uint) scheme.Source {
	if index >= p.Size() {
		panic(port.ErrIndexOutOfRange)
	}

	return p.elements[index]
}
