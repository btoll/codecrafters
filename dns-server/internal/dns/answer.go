package dns

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
)

type Answer struct {
	Name   string
	Type   uint16
	Class  uint16
	TTL    uint32
	Length uint16
	Data   string
}

func (a *Answer) ToBytes() []byte {
	name := EncodeDomain(a.Name)
	nameLen := len(name)

	encodedData := encodeIPAddress(a.Data)
	dataLen := len(encodedData)

	buffer := make([]byte, nameLen+dataLen+10)

	copy(buffer[0:], name)

	binary.BigEndian.PutUint16(buffer[nameLen:nameLen+2], a.Type)
	binary.BigEndian.PutUint16(buffer[nameLen+2:nameLen+4], a.Class)
	binary.BigEndian.PutUint32(buffer[nameLen+4:nameLen+8], a.TTL)
	binary.BigEndian.PutUint16(buffer[nameLen+8:nameLen+10], uint16(dataLen))
	binary.BigEndian.PutUint32(buffer[nameLen+10:], binary.BigEndian.Uint32(encodedData[:]))

	return buffer
}

func NewAnswer(domain string, t, c uint16, ttl uint32, data string) Answer {
	a := Answer{
		Name:   domain,
		Type:   t,
		Class:  c,
		TTL:    ttl,
		Length: uint16(len(data)),
		Data:   data,
	}

	return a
}

func BuildAnswer(data []byte) Answer {
	var segment []byte
	var result []string

	i := bytes.IndexByte(data, byte(0))
	for _, b := range data[1:i] {
		if b > 0 && b <= 31 {
			result = append(result, string(segment))

			segment = []byte{}
		} else {
			segment = append(segment, b)
		}
	}

	if len(segment) > 0 {
		result = append(result, string(segment))
	}

	name := strings.Join(result, ".")
	info := data[i+1:]
	dataLen := binary.BigEndian.Uint16(info[8:10])

	var arr []string

	for _, b := range info[10 : 10+dataLen] {
		arr = append(arr, fmt.Sprintf("%d", b))
	}

	d := strings.Join(arr, ".")

	a := Answer{
		Name:   name,
		Type:   binary.BigEndian.Uint16(info[0:2]),
		Class:  binary.BigEndian.Uint16(info[2:4]),
		TTL:    binary.BigEndian.Uint32(info[4:8]),
		Length: dataLen,
		Data:   d,
	}

	return a
}

func encodeIPAddress(address string) [4]byte {
	octets := strings.Split(address, ".")

	octet0, _ := strconv.Atoi(octets[0])
	octet1, _ := strconv.Atoi(octets[1])
	octet2, _ := strconv.Atoi(octets[2])
	octet3, _ := strconv.Atoi(octets[3])

	b := [4]byte{
		byte(octet0),
		byte(octet1),
		byte(octet2),
		byte(octet3),
	}

	return b
}
