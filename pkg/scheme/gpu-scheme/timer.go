package gpuscheme

import (
	"errors"

	scheme "gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"
)

const MaxTimerPeriod = 32

var ErrTimerPeriodIsTooLong = errors.New("timer period is too long")

type gpuTimer struct {
	gpuSensor
	period scheme.TimerPeriod
}

func (t *gpuTimer) Connect(dst scheme.Sensor) {
	dst.AddSource(t)
}

func (t *gpuTimer) GetPeriod() scheme.TimerPeriod {
	return t.period
}
