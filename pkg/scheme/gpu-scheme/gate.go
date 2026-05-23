package gpuscheme

import scheme "gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"

type gpuGate struct {
	gpuSensor
	mode scheme.GateMode
}

func (g *gpuGate) Connect(dst scheme.Sensor) {
	dst.AddSource(g)
}

func (g *gpuGate) GetMode() scheme.GateMode {
	return g.mode
}
