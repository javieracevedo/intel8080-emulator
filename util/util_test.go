package util

import "testing"

func TestBytesToUint16(t *testing.T) {
	var tests = []struct {
		name string
		msb  byte
		lsb  byte
		want uint16
	}{
		{"TestBytesToUint16: works with the same MSB/LSB values", 0x00, 0x00, 0x0000},
		{"TestBytesToUint16: works with different MSB/LSB values", 0xFF, 0xF9, 0xFFF9},
		{"TestBytesToUint16: didn't lost high bytes (MSB)", 0x11, 0xB2, 0x11B2},
		{"TestBytesToUint16: didn't lost low bytes (LSB)", 0xAA, 0xB2, 0xAAB2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got := BytesToUint16(tt.msb, tt.lsb)

			if got != tt.want {
				t.Fatalf("got 0x%04X, want 0x%04x", got, tt.want)
			}
		})
	}
}
