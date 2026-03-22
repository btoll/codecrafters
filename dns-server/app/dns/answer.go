package dns

import (
	"encoding/binary"
	"fmt"
	"net"
)

type DNSAnswer struct {
	RNAME  string
	RTYPE  uint16
	RCLASS uint16
	TTL    uint32
	LENGTH uint16
	RDATA  net.IP
}

func (da *DNSAnswer) Marshal() []byte {
	var buf []byte
	buf = encodeName(buf, da.RNAME)
	buf = binary.BigEndian.AppendUint16(buf, da.RTYPE)
	buf = binary.BigEndian.AppendUint16(buf, da.RCLASS)
	buf = binary.BigEndian.AppendUint32(buf, da.TTL)
	buf = binary.BigEndian.AppendUint16(buf, da.LENGTH)
	return append(buf, da.RDATA.To4()...) // Must use .To4() here to only return 4 bytes (net.IP is stored as 16 bytes to accomodate both ipv4 and ipv6).
}

func ParseAnswer(b []byte) *DNSAnswer {
	// [4 109 97 105 108 6 114 101 100 100 105 116 3 99 111 109 0 0 1 0 1 0 0 14 16 0 4 151 101 65 140]
	labels, offset := getLabels(b, 0)
	rtype := binary.BigEndian.Uint16(b[offset : offset+2])
	offset += 2
	rclass := binary.BigEndian.Uint16(b[offset : offset+2])
	offset += 2
	ttl := binary.BigEndian.Uint32(b[offset : offset+4])
	offset += 4
	length := binary.BigEndian.Uint16(b[offset : offset+2])
	offset += 2
	octets := b[offset:]
	return &DNSAnswer{
		RNAME:  labels,
		RTYPE:  rtype,
		RCLASS: rclass,
		TTL:    ttl,
		LENGTH: length,
		RDATA:  net.ParseIP(fmt.Sprintf("%d.%d.%d.%d", octets[0], octets[1], octets[2], octets[3])).To4(),
	}
}
