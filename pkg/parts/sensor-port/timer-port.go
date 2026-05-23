package sensorport

import (
	"gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/port"
	"gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"
)

func NewTimerPort(builder scheme.SchemeBuilder, size uint, period scheme.TimerPeriod) port.SensorPort {
	if size == 0 {
		panic(port.ErrNonPositiveSize)
	}

	p := &SensorPort{
		elements: make([]scheme.Sensor, 0, size),
	}

	for range size {
		p.elements = append(p.elements, builder.AddTimer(period))
	}

	return p
}
