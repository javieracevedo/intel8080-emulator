// Package util holds small helper functions shared across the emulator.
//
// Import it with "8080/util" and call its functions as util.Name().
// Only functions that start with a capital letter are visible to other packages.
package util

func BytesToUint16(msb byte, lsb byte) uint16 {
	return uint16(msb)<<8 | uint16(lsb)
}
