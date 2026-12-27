package main

import (
	"8080/cpu"
	"fmt"
	"log"
	"os"
)

func main() {
	c := cpu.CPU{}
	c.Init()

	rom, err := os.ReadFile("roms/CPUTEST.COM")
	if err != nil {
		log.Fatal(err)
	}

	var rom_start uint16 = 0x0100 // Note: this is here to deal with CP/M programs, which is what I'm testing with.
	end := int(rom_start) + len(rom)
	c.LoadRom(rom, rom_start)

	c.PC = 0x0100 // Note: this is here to deal with CP/M programs, which is what I'm testing with.
	for int(c.PC) < end {
		opcode, operand := c.Fetch()
		c.Execute(opcode, operand)
	}

	// c.DebugRegisters()
	fmt.Printf("T-state Cycles Count: %d\n", c.CyclesCount)
}
