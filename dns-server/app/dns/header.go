package dns

import (
	"encoding/binary"
)

var DNSHeaderLength int = 12

type Flags struct {
	QR     uint8 // 0 = Query, 1 = Response
	OPCODE uint8 // 0 = QUERY (standard), 1 = IQUERY (inverse), 2 = STATUS, 3-15 reserved
	AA     uint8 // Authoritative Answer: 1 if the responding server owns the queried domain
	TC     uint8 // TrunCation: 1 if the message was truncated due to length exceeding the transport limit
	RD     uint8 // Recursion Desired: 1 if the client wants the server to recursively resolve the query
	RA     uint8 // Recursion Available: 1 if the server supports recursive queries (set in responses)
	Z      uint8 // Reserved for future use, must be 0 in all queries and responses (3 bits)
	RCODE  uint8 // Response Code: 0 = No error, 1 = Format error, 2 = Server failure, 3 = Name error, 4 = Not implemented, 5 = Refused
}

// dig @127.0.0.1 -p 2053 +noedns codecrafters.io
type DNSHeader struct {
	ID      uint16 // A 16-bit identifier assigned by the client. Responses copy this value to match replies to requests.
	Flags   *Flags
	QDCOUNT uint16 // Number of entries in the Question section
	ANCOUNT uint16 // Number of resource records in the Answer section
	NSCOUNT uint16 // Number of name server resource records in the Authority section
	ARCOUNT uint16 // Number of resource records in the Additional section
}

func (dh *DNSHeader) serializeRequestFlags() uint16 {
	var i uint16
	i = uint16(dh.Flags.QR) << 15
	i |= uint16(dh.Flags.OPCODE) << 11
	i |= uint16(dh.Flags.AA) << 10
	i |= uint16(dh.Flags.TC) << 9
	i |= uint16(dh.Flags.RD) << 8
	i |= uint16(dh.Flags.RA) << 7
	i |= uint16(dh.Flags.Z) << 4
	i |= uint16(dh.Flags.RCODE)
	return i
}

func (dh *DNSHeader) Marshal() []byte {
	buf := make([]byte, 12)
	binary.BigEndian.PutUint16(buf[0:2], dh.ID)
	binary.BigEndian.PutUint16(buf[2:4], dh.serializeRequestFlags())
	binary.BigEndian.PutUint16(buf[4:6], dh.QDCOUNT)
	binary.BigEndian.PutUint16(buf[6:8], dh.ANCOUNT)
	binary.BigEndian.PutUint16(buf[8:10], dh.NSCOUNT)
	binary.BigEndian.PutUint16(buf[10:12], dh.ARCOUNT)
	//	fmt.Printf("%+v\n", dh)
	//	fmt.Printf("%+v\n", dh.Flags)
	//	fmt.Println("buf len(buf)", buf, len(buf))
	return buf
}

func ParseHeader(b []byte) *DNSHeader {
	firstByte := b[2]
	secondByte := b[3]
	opcode := firstByte >> 3 & 0xF
	var rcode uint8
	if opcode != 0 {
		rcode = 4
	}
	return &DNSHeader{
		ID: binary.BigEndian.Uint16(b[:2]),
		Flags: &Flags{
			QR:     0, // All responses must be 1.
			OPCODE: opcode,
			//			AA:     firstByte >> 2 & 1,
			AA:    0, // Set as non-authoritative.
			TC:    firstByte >> 1 & 1,
			RD:    firstByte & 1,
			RA:    secondByte >> 7 & 1,
			Z:     secondByte >> 4 & 0xF,
			RCODE: rcode,
		},
		QDCOUNT: binary.BigEndian.Uint16(b[4:6]),
		//		ANCOUNT: 0,                               // Will be set in main.main once we know the number of answers.
		ANCOUNT: binary.BigEndian.Uint16(b[6:8]),
		NSCOUNT: binary.BigEndian.Uint16(b[8:10]),
		ARCOUNT: binary.BigEndian.Uint16(b[10:12]),
	}
}
