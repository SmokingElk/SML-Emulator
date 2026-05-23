package gpuscheme

import scheme "gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"

const (
	modeAnd    = 0
	modeOr     = 1
	modeXor    = 2
	modeNand   = 3
	modeNor    = 4
	modeXnor   = 5
	modeSwitch = 6
	modeTimer  = 7
)

var gateModeMap = map[scheme.GateMode]uint32{
	scheme.AndGate:  modeAnd,
	scheme.OrGate:   modeOr,
	scheme.XorGate:  modeXor,
	scheme.NandGate: modeNand,
	scheme.NorGate:  modeNor,
	scheme.XnorGate: modeXnor,
}
