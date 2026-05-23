package sourceport

import (
	"gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"
)

type SwitchPort struct {
	SourcePort
	switches []scheme.Switch
}

func NewSwitchPort(builder scheme.SchemeBuilder, size uint, out uint) *SwitchPort {
	sp := &SwitchPort{
		SourcePort: SourcePort{
			elements: make([]scheme.Source, 0, size),
		},
		switches: make([]scheme.Switch, 0, size),
	}

	pow := uint(1)
	for range size {
		digit := scheme.Low
		if pow&out > 0 {
			digit = scheme.High
		}

		pow *= 2

		sw := builder.AddSwitch(digit)
		sp.elements = append(sp.elements, sw)
		sp.switches = append(sp.switches, sw)
	}

	return sp
}

func (p *SwitchPort) WriteUint(num uint) {
	numClamped := num % p.Capacity()

	pow := uint(1)
	for i := range p.Size() {
		if pow&numClamped > 0 {
			p.switches[i].On()
		} else {
			p.switches[i].Off()
		}

		pow *= 2
	}
}

func (p *SwitchPort) WriteInt(num int) {
	numClamped := uint(num+int(p.Capacity())) % p.Size()
	p.WriteUint(numClamped)
}
