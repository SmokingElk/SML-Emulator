package scheme

type Switch interface {
	Source
	On()
	Off()
	GetPower() Signal
}
