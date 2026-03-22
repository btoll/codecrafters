package dns

import (
	"strings"
)

func encodeName(buf []byte, name string) []byte {
	names := strings.Split(name, ".")
	for _, v := range names {
		buf = append(buf, byte(len(v)))
		buf = append(buf, v...)
	}
	return append(buf, 0) // Null byte.
}

func getLabels(buf []byte, offset int) (string, int) {
	var length int
	var label string
	var parts []string
	for {
		b := buf[offset]
		// There could be pointers b/c of message compression (https://www.rfc-editor.org/rfc/rfc1035#section-4.1.4).
		//		if b == 192
		if (b & 0xC0) == 0xC0 {
			// A pointer is 2 bytes long.
			// The offset is the bottom 6 bits of the first byte, plus all 8 bits of the second.
			pointerOffset := int(b&0x3F)<<8 | int(buf[offset+1])

			// Recursively decode the name at the pointed-to offset.
			// The pointed-to name will automatically resolve its own sub-pointers.
			ptrName, _ := getLabels(buf, pointerOffset)
			parts = append(parts, ptrName)

			// A pointer always terminates a label sequence.
			// Advance our local offset by 2 (the size of the pointer itself).
			offset += 2
			break
		}
		length = int(buf[offset])
		offset++
		// The root domain name is also represented as a zero, so this also helps breaking out of the outer loop when getting the labels from a pointer.
		if length == 0 {
			break
		}
		label = string(buf[offset : offset+length])
		parts = append(parts, label)
		offset += length
	}
	return strings.Join(parts, "."), offset
}
