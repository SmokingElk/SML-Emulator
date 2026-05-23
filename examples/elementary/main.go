package main

import (
	"fmt"

	"gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"
	gpuscheme "gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/scheme/gpu-scheme"
)

type BorderPart struct {
	input      scheme.Gate
	output     scheme.Switch
	nextSignal scheme.Signal
}

func NewBorderPart(b scheme.SchemeBuilder) *BorderPart {
	return &BorderPart{
		input:      b.AddGate(scheme.OrGate),
		output:     b.AddSwitch(scheme.Low),
		nextSignal: scheme.Low,
	}
}

func (p *BorderPart) CalcNextState() {
	if p.input.GetState() == scheme.Low {
		p.nextSignal = scheme.Low
		return
	}

	fmt.Println("Are you sure you want to let this signal continue? [y/n]")
	var ans string
	fmt.Scan(&ans)

	if ans == "y" {
		p.nextSignal = scheme.High
	} else {
		p.nextSignal = scheme.Low
	}
}

func (p *BorderPart) UpdateState() {
	if p.nextSignal == scheme.High {
		p.output.On()
	} else {
		p.output.Off()
	}
}

func main() {
	builder := gpuscheme.NewGPUSchemeBuilder()

	// sw1 := builder.AddSwitch(scheme.Low)
	// sw2 := builder.AddSwitch(scheme.Low)

	// and := builder.AddGate(scheme.AndGate)
	// or := builder.AddGate(scheme.OrGate)
	// xor := builder.AddGate(scheme.XorGate)
	// nand := builder.AddGate(scheme.NandGate)
	// nor := builder.AddGate(scheme.NorGate)
	// xnor := builder.AddGate(scheme.XnorGate)

	// sw1.Connect(and)
	// sw1.Connect(or)
	// sw1.Connect(xor)
	// sw1.Connect(nand)
	// sw1.Connect(nor)
	// sw1.Connect(xnor)

	// sw2.Connect(and)
	// sw2.Connect(or)
	// sw2.Connect(xor)
	// sw2.Connect(nand)
	// sw2.Connect(nor)
	// sw2.Connect(xnor)

	// nor := builder.AddGate(scheme.NorGate)
	// tmr := builder.AddTimer(8)

	// nor.Connect(tmr)
	// tmr.Connect(nor)

	sw := builder.AddSwitch(scheme.High)
	or := builder.AddGate(scheme.OrGate)
	sw.Connect(or)

	bp := NewBorderPart(builder)
	builder.ServeBorderPart(bp)

	or.Connect(bp.input)

	output := builder.AddGate(scheme.OrGate)
	bp.output.Connect(output)

	scheme := builder.Build()
	defer scheme.Close()

	// fmt.Println("A\tB\tand\tor\txor\tnand\tnor\txnor")
	// for i := range 4 {
	// 	if i >= 2 {
	// 		sw1.On()
	// 	} else {
	// 		sw1.Off()
	// 	}

	// 	if i%2 == 1 {
	// 		sw2.On()
	// 	} else {
	// 		sw2.Off()
	// 	}

	// 	scheme.Ticks(3)

	// 	fmt.Printf(
	// 		"%v\t%v\t%v\t%v\t%v\t%v\t%v\t%v\n",
	// 		sw1.GetState(),
	// 		sw2.GetState(),
	// 		and.GetState(),
	// 		or.GetState(),
	// 		xor.GetState(),
	// 		nand.GetState(),
	// 		nor.GetState(),
	// 		xnor.GetState(),
	// 	)
	// }

	// fmt.Println("i\tnor\ttmr")
	// for i := range 128 {
	// 	fmt.Printf(
	// 		"%d\t%v\t%v\n",
	// 		i,
	// 		nor.GetState(),
	// 		tmr.GetState(),
	// 	)
	// 	scheme.Tick()
	// }

	for range 20 {
		scheme.Tick()
		fmt.Println(output.GetState())
	}
}
