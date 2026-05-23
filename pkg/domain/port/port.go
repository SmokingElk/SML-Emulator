package port

import "gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"

type port interface {
	Size() uint
	Capacity() uint
	ReadUint() uint
	ReadInt() int
}

type SensorPort interface {
	port
	AddSource(other SourcePort)
	AddSourceElement(src scheme.Source)
	SubPort(from, to uint) SensorPort
	Single(index uint) scheme.Sensor
}

type SourcePort interface {
	port
	Connect(other SensorPort)
	ConnectElement(dst scheme.Sensor)
	SubPort(from, to uint) SourcePort
	Single(index uint) scheme.Source
}

type CombinedPort interface {
	port
	AddSource(other CombinedPort)
	AddSourceElement(src scheme.Source)
	Connect(other CombinedPort)
	ConnectElement(dst scheme.Sensor)
	SubPort(from, to uint) CombinedPort
	Single(index uint) scheme.Combined
	Sensor() SensorPort
	Source() SourcePort
}
