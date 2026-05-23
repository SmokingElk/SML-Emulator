package scheme

import "errors"

var (
	ErrSelfConnect           = errors.New("element can not be connected to itself")
	ErrCrossSchemeConnect    = errors.New("cross scheme connections are not allowed")
	ErrMutationOnBuiltScheme = errors.New("built scheme can not be changed")
)

type ElementId uint

type Element interface {
	Id() ElementId
	GetState() Signal
}

type Sensor interface {
	Element
	AddSource(src Source)
}

type Source interface {
	Element
	Connect(dst Sensor)
}

type Combined interface {
	Source
	Sensor
}
