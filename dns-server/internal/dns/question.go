package dns

import (
	"bytes"
	"encoding/binary"
	"strings"
)

type Question struct {
	Name  string
	Type  uint16
	Class uint16
}

func NewQuestion(domain string, t, c uint16) Question {
	q := Question{
		Name:  domain,
		Type:  t,
		Class: c,
	}

	return q
}

func (q *Question) ToBytes() []byte {
	name := EncodeDomain(q.Name)
	nameLen := len(name)
	buffer := make([]byte, nameLen+4)

	copy(buffer[0:], name)

	binary.BigEndian.PutUint16(buffer[nameLen:nameLen+2], q.Type)
	binary.BigEndian.PutUint16(buffer[nameLen+2:nameLen+4], q.Class)

	return buffer
}

func BuildQuestion(labels []string, t, c []byte) Question {
	name := strings.Join(labels, ".")

	q := Question{
		Name:  name,
		Type:  binary.BigEndian.Uint16(t),
		Class: binary.BigEndian.Uint16(c),
	}

	return q
}

func aBuildQuestion(data []byte) Question {

	// byte(192) indicates this is a pointer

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

	q := Question{
		Name:  name,
		Type:  1,
		Class: 1,
	}

	return q
}

func EncodeDomain(domain string) []byte {
	// buffer := make([]byte, len(domain)+1)
	var buffer []byte

	strLabels := strings.Split(domain, ".")

	for _, s := range strLabels {
		buffer = append(buffer, byte(len(s)))
		buffer = append(buffer, []byte(s)...)
	}

	buffer = append(buffer, 0)

	return buffer
}
