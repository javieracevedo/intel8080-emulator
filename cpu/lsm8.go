package cpu

import (
	"8080/util"
)

func (c *CPU) MOV(left Reg, right Reg) {
	c.REGISTERS[left] = c.REGISTERS[right]
}

func (c *CPU) MOV_X_M(x Reg) {
	msb := c.REGISTERS[H]
	lsb := c.REGISTERS[L]

	addr := util.BytesToUint16(msb, lsb)

	value := c.Memory[addr]
	c.REGISTERS[x] = value
}

func (c *CPU) MOV_M_X(x Reg) {
	msb := c.REGISTERS[H]
	lsb := c.REGISTERS[L]

	addr := util.BytesToUint16(msb, lsb)

	value := c.REGISTERS[x]
	c.Memory[addr] = value
}
