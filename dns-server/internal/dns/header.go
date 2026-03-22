package dns

import (
	"encoding/binary"
	"fmt"
)

type Header struct {
	ID      uint16 // Packet Identifier
	QR      uint8  // Query/Response Indicator
	OPCODE  uint8  // Operation Code
	AA      uint8  // Authoritative Answer
	TC      uint8  // Truncation
	RD      uint8  // Recursion Desired
	RA      uint8  // Recursion Available
	Z       uint8  // Reserved
	RCODE   uint8  // Response Code
	QDCOUNT uint16 // Question Count
	ANCOUNT uint16 // Answer Count
	NSCOUNT uint16 // Authority Record Count
	ARCOUNT uint16 // Additional Record Count
}

func (h *Header) ToBytes() []byte {
	buffer := make([]byte, 12)

	binary.BigEndian.PutUint16(buffer[0:2], h.ID)

	flags := uint16(0)
	flags |= uint16(h.QR) << 15
	flags |= uint16(h.OPCODE) << 11
	flags |= uint16(h.AA) << 10
	flags |= uint16(h.TC) << 9
	flags |= uint16(h.RD) << 8
	flags |= uint16(h.RA) << 7
	flags |= uint16(h.Z) << 4
	flags |= uint16(h.RCODE)

	binary.BigEndian.PutUint16(buffer[2:4], flags)
	binary.BigEndian.PutUint16(buffer[4:6], h.QDCOUNT)
	binary.BigEndian.PutUint16(buffer[6:8], h.ANCOUNT)
	binary.BigEndian.PutUint16(buffer[8:10], h.NSCOUNT)
	binary.BigEndian.PutUint16(buffer[10:12], h.ARCOUNT)

	return buffer
}

func (h *Header) BuildResponseHeader() *Header {
	var rCode uint8

	if h.OPCODE != 0 {
		rCode = 4
	}

	header := Header{
		ID:      h.ID,
		QR:      1,
		OPCODE:  h.OPCODE,
		AA:      0,
		TC:      0,
		RD:      h.RD,
		RA:      0,
		Z:       0,
		RCODE:   rCode,
		QDCOUNT: 0,
		ANCOUNT: 0,
		NSCOUNT: 0,
		ARCOUNT: 0,
	}

	return &header
}

func BuildHeader(data [12]byte) Header {
	// 1 bit
	qr := readBit(data[2], 7)

	// 4 bits
	opCode, _ := readBits(data[2], 3, 4)

	// 1 bit
	aa := readBit(data[2], 2)

	// 1 bit
	tc := readBit(data[2], 1)

	// 1 bit
	rd := readBit(data[2], 0)

	// 1 bit
	ra := readBit(data[3], 7)

	// 3 bit
	z, _ := readBits(data[3], 4, 3)

	// 4 bit
	rCode, _ := readBits(data[3], 0, 4)

	h := Header{
		ID:      binary.BigEndian.Uint16(data[0:2]),
		QR:      uint8(qr),
		OPCODE:  opCode,
		AA:      uint8(aa),
		TC:      uint8(tc),
		RD:      uint8(rd),
		RA:      uint8(ra),
		Z:       z,
		RCODE:   rCode,
		QDCOUNT: binary.BigEndian.Uint16(data[4:6]),
		ANCOUNT: binary.BigEndian.Uint16(data[6:8]),
		NSCOUNT: binary.BigEndian.Uint16(data[8:10]),
		ARCOUNT: binary.BigEndian.Uint16(data[10:12]),
	}

	return h
}

// Read a specific bit from a byte
func readBit(b byte, pos uint) int {
	if pos > 7 {
		return -1
	}

	return int((b >> pos) & 1)
}

func readBits(b byte, start, x uint) (byte, error) {
	if start+x > 8 {
		return 0, fmt.Errorf("Trying to read bit out of range")
	}

	mask := (1 << x) - 1

	return (b >> start) & byte(mask), nil
}
