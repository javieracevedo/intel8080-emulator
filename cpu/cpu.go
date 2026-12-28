package cpu

import (
	"fmt"
)

type CPU struct {
	Flags       byte
	PC          uint16
	CyclesCount uint
	REGISTERS   [8]byte // Indexed by Reg. Slot 6 (M) is unused: M means the byte at HL
	Memory      [64 * 1024]byte
}

type Reg byte

const (
	B Reg = iota
	C
	D
	E
	H
	L
	M
	A
)

func (c *CPU) Init(regs ...[8]byte) {
	// When the 8080's RESET pin is triggered, the Program Counter (PC)
	// is forced to 0000h, so the CPU always fetches its very first
	// instruction from 0000h
	// Note: I haven't go to dealing with pins yet, so I'm setting this to 0x0000h
	// by default until the.
	c.PC = 0x0000

	c.Flags = 0

	c.CyclesCount = 0
	if len(regs) > 0 {
		c.REGISTERS = regs[0]
	} else {
		c.REGISTERS = [8]byte{}
	}
}

var REGISTERS_NAMES = [8]string{"B", "C", "D", "E", "H", "L", "M", "A"}

func (c *CPU) DebugRegisters() {
	for i, v := range c.REGISTERS {
		fmt.Printf("%s: %02X\n", REGISTERS_NAMES[i], v)
	}
}

func (c *CPU) LoadRom(rom []byte, offset uint16) error {
	if int(offset)+len(rom) > len(c.Memory) {
		return fmt.Errorf("ROM exceeds available memory")
	}

	copy(c.Memory[offset:], rom)

	return nil
}
