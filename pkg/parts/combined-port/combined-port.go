package combinedport

import (
	"gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/port"
	"gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"
	sensorport "gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/parts/sensor-port"
	sourceport "gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/parts/source-port"
)

type CombinedPort struct {
	elements []scheme.Combined
}

func CombinedToPort(elements []scheme.Combined) port.CombinedPort {
	if len(elements) == 0 {
		panic(port.ErrNonPositiveSize)
	}

	return &CombinedPort{
		elements: elements,
	}
}

func (p *CombinedPort) Size() uint {
	return uint(len(p.elements))
}

func (p *CombinedPort) Capacity() uint {
	return 1 << p.Size()
}

func (p *CombinedPort) ReadUint() uint {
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

func (p *CombinedPort) ReadInt() int {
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

func (p *CombinedPort) AddSource(other port.CombinedPort) {
	if p.Size() != other.Size() {
		panic(port.ErrIncompatible)
	}

	for i := range p.Size() {
		p.Single(i).AddSource(other.Single(i))
	}
}

func (p *CombinedPort) AddSourceElement(src scheme.Source) {
	for i := range p.Size() {
		p.Single(i).AddSource(src)
	}
}

func (p *CombinedPort) Connect(other port.CombinedPort) {
	if p.Size() != other.Size() {
		panic(port.ErrIncompatible)
	}

	for i := range p.Size() {
		p.Single(i).Connect(other.Single(i))
	}
}

func (p *CombinedPort) ConnectElement(dst scheme.Sensor) {
	for i := range p.Size() {
		p.Single(i).Connect(dst)
	}
}

func (p *CombinedPort) SubPort(from, to uint) port.CombinedPort {
	if from >= p.Size() || to >= p.Size() {
		panic(port.ErrIndexOutOfRange)
	}

	if from >= to {
		panic(port.ErrNonPositiveSize)
	}

	return CombinedToPort(p.elements[from:to])
}

func (p *CombinedPort) Single(index uint) scheme.Combined {
	if index >= p.Size() {
		panic(port.ErrIndexOutOfRange)
	}

	return p.elements[index]
}

func (p *CombinedPort) Sensor() port.SensorPort {
	sensors := make([]scheme.Sensor, 0, p.Size())

	for i := range p.Size() {
		sensors = append(sensors, p.Single(i))
	}

	return sensorport.SensorToPort(sensors)
}

func (p *CombinedPort) Source() port.SourcePort {
	sources := make([]scheme.Source, 0, p.Size())

	for i := range p.Size() {
		sources = append(sources, p.Single(i))
	}

	return sourceport.SourceToPort(sources)
}
