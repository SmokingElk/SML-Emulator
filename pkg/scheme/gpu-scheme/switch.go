package gpuscheme

import scheme "gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"

type gpuSwitch struct {
	gpuSource
	power scheme.Signal
}

func (s *gpuSwitch) On() {
	s.power = scheme.High
	s.scheme.setSwitchNextSignal(s.Id(), s.power)
}

func (s *gpuSwitch) Off() {
	s.power = scheme.Low
	s.scheme.setSwitchNextSignal(s.Id(), s.power)
}

func (s *gpuSwitch) GetPower() scheme.Signal {
	return s.power
}
