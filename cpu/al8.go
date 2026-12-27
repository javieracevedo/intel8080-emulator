package cpu

import (
	"8080/util"
)

func (c *CPU) ADD_X(x Reg) {
	sum := c.REGISTERS[A] + c.REGISTERS[x]

	c.SetAddConditionFlags(c.REGISTERS[A], c.REGISTERS[x], 0)

	c.REGISTERS[A] = sum
}

func (c *CPU) ADD_M() {
	msb := c.REGISTERS[H]
	lsb := c.REGISTERS[L]
	addr := util.BytesToUint16(msb, lsb)

	sum := c.REGISTERS[A] + c.Memory[addr]

	c.SetAddConditionFlags(c.REGISTERS[A], c.Memory[addr], 0)

	c.REGISTERS[A] = sum
}

func (c *CPU) ADC_X(x Reg) {
	a := c.REGISTERS[A]
	bx := c.REGISTERS[x]

	var carry byte
	if c.IsSet(CY) {
		carry = 1
	}

	// TODO: think of a way of combining add condition flags and the actual sum. So
	// we don't have to do the some twice.
	sum := a + bx + carry

	c.SetAddConditionFlags(a, bx, carry)

	c.REGISTERS[A] = sum
}

func (c *CPU) SetAddConditionFlags(a byte, b byte, carry byte) {
	// Carry flag: check if result overflows 8 bits
	sum_16b := uint16(a) + uint16(b) + uint16(carry)
	if sum_16b > 0xFF {
		c.SetFlag(CY)
	} else {
		c.ClearFlag(CY)
	}

	// Auxiliary carry: carry from bit 3 to bit 4
	auxSum := uint16(a&0x0F) +
		uint16(b&0x0F) +
		uint16(carry)
	if auxSum > 0x0F {
		c.SetFlag(AC)
	} else {
		c.ClearFlag(AC)
	}

	// Zero flag: set if result is zero
	if byte(sum_16b) == 0 {
		c.SetFlag(Z)
	} else {
		c.ClearFlag(Z)
	}

	// Sign flag: set if bit 7 of result is set
	if (sum_16b & 0x80) != 0 {
		c.SetFlag(S)
	} else {
		c.ClearFlag(S)
	}

	// Parity flag: set if result has even parity
	if parity8(byte(sum_16b)) {
		c.SetFlag(P)
	} else {
		c.ClearFlag(P)
	}
}

func parity8(x byte) bool {
	count := 0
	for i := range 8 {
		if (x>>i)&1 == 1 {
			count++
		}
	}
	return count%2 == 0
}
