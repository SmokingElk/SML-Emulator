package gpuscheme

import (
	scheme "gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"
)

type gpuElement struct {
	id     scheme.ElementId
	scheme *gpuScheme
}

func (e *gpuElement) Id() scheme.ElementId {
	return e.id
}

func (e *gpuElement) GetState() scheme.Signal {
	return e.scheme.getSignal(e.id)
}

type gpuSensor struct {
	gpuElement
	sources map[scheme.ElementId]struct{}
}

func (s *gpuSensor) AddSource(src scheme.Source) {
	var srcScheme *gpuScheme
	switch sensor := src.(type) {
	case *gpuGate:
		srcScheme = sensor.scheme
	case *gpuTimer:
		srcScheme = sensor.scheme
	case *gpuSwitch:
		srcScheme = sensor.scheme
	case *gpuSource:
		srcScheme = sensor.scheme
	default:
		panic(scheme.ErrCrossSchemeConnect)
	}

	if s.scheme != srcScheme {
		panic(scheme.ErrCrossSchemeConnect)
	}

	if s.scheme.built {
		panic(scheme.ErrMutationOnBuiltScheme)
	}

	if s.Id() == src.Id() {
		panic(scheme.ErrSelfConnect)
	}

	s.sources[src.Id()] = struct{}{}
}

type gpuSource struct {
	gpuElement
}

func (s *gpuSource) Connect(dst scheme.Sensor) {
	dst.AddSource(s)
}
