package cpu

const (
	CY byte = 0x01 // Carry flag (bit 0) (0000 0001)
	P  byte = 0x04 // Parity flag (bit 2) (0000 0100)
	AC byte = 0x10 // Auxiliary Carry flag (bit 4) (0001 0000)
	Z  byte = 0x40 // Zero flag (bit 6) (0100 0000)
	S  byte = 0x80 // Sign flag (bit 7) (1000 0000)
)

func (c *CPU) SetFlag(masks byte) {
	c.Flags = c.Flags | masks
}

func (c *CPU) ClearFlag(masks byte) {
	c.Flags = c.Flags &^ masks
}

func (c *CPU) IsSet(mask byte) bool {
	return c.Flags&mask != 0
}
