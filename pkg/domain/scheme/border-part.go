package scheme

type BorderPart interface {
	CalcNextState()
	UpdateState()
}
