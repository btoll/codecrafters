package dns

import (
	"encoding/binary"
)

// dig @127.0.0.1 -p 2053 A codecrafters.io
type DNSQuestion struct {
	QNAME  string // The domain name being queried, e.g. "example.com"
	QTYPE  uint16 // The type of query: 1 = A (IPv4), 28 = AAAA (IPv6), 5 = CNAME, 15 = MX, etc.
	QCLASS uint16 // The class of query: 1 = IN (Internet), which is almost always used
}

func (dq *DNSQuestion) Marshal() []byte {
	// \x06google\x03com\x00
	var buf []byte
	buf = encodeName(buf, dq.QNAME)
	buf = binary.BigEndian.AppendUint16(buf, dq.QTYPE)
	return binary.BigEndian.AppendUint16(buf, dq.QCLASS)
}

func ParseQuestion(b []byte, offset int) (*DNSQuestion, int) {
	name, nextOffset := getLabels(b, offset)
	qtype := binary.BigEndian.Uint16(b[nextOffset : nextOffset+2])
	nextOffset += 2
	qclass := binary.BigEndian.Uint16(b[nextOffset : nextOffset+2])
	nextOffset += 2
	return &DNSQuestion{
		QNAME:  name,
		QTYPE:  qtype,
		QCLASS: qclass,
	}, nextOffset
}
