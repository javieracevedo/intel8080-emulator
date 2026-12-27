package util

func BytesToUint16(msb byte, lsb byte) uint16 {
	return uint16(msb)<<8 | uint16(lsb)
}
