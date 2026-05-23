package scheme

import "errors"

var ErrZeroTimerPeriod = errors.New("time period is zero")

type TimerPeriod uint8

type Timer interface {
	Combined
	GetPeriod() TimerPeriod
}
