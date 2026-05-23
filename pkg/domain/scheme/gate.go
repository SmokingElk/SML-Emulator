package scheme

type GateMode int

const (
	AndGate GateMode = iota
	OrGate
	XorGate
	NandGate
	NorGate
	XnorGate
)

type Gate interface {
	Combined
	GetMode() GateMode
}
