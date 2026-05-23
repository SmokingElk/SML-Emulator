package scheme

type Scheme interface {
	Tick()
	Ticks(n uint)
	Close()
}

type SchemeBuilder interface {
	AddGate(mode GateMode) Gate
	AddSwitch(power Signal) Switch
	AddTimer(period TimerPeriod) Timer
	ServeBorderPart(part BorderPart)
	Build() Scheme
}
