package main

import (
	"fmt"

	"gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/domain/scheme"
	combinedport "gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/parts/combined-port"
	sourceport "gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/parts/source-port"
	gpuscheme "gitlab.mai.ru/sml-l3-network/sml-emulator/pkg/scheme/gpu-scheme"
)

func main() {
	builder := gpuscheme.NewGPUSchemeBuilder()

	portA := sourceport.NewSwitchPort(builder, 4, 0)
	portB := sourceport.NewSwitchPort(builder, 4, 0)
	portAnd := combinedport.NewGatePort(builder, 4, scheme.AndGate)
	portOr := combinedport.NewGatePort(builder, 4, scheme.OrGate)

	portA.Connect(portAnd.Sensor())
	portB.Connect(portAnd.Sensor())
	portA.Connect(portOr.Sensor())
	portB.Connect(portOr.Sensor())

	portA.WriteUint(10)
	portB.WriteUint(12)

	scheme := builder.Build()
	defer scheme.Close()

	scheme.Ticks(3)

	fmt.Println("A\tB\tAnd\tOr")
	fmt.Printf("%d\t%d\t%d\t%d\n", portA.ReadUint(), portB.ReadUint(), portAnd.ReadUint(), portOr.ReadUint())
}
