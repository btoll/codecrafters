package dns

import (
	"bytes"
	"encoding/binary"
)

type Message struct {
	Header
	Question []Question
	Answer   []Answer
}

func (m *Message) ToBytes() []byte {
	var buffer []byte

	buffer = append(buffer, m.Header.ToBytes()...)

	for _, q := range m.Question {
		buffer = append(buffer, q.ToBytes()...)
	}

	for _, a := range m.Answer {
		buffer = append(buffer, a.ToBytes()...)
	}

	return buffer
}

func BuildMessage(buf []byte) Message {
	var headerBuf [12]byte
	copy(headerBuf[:], buf[:12])

	h := BuildHeader(headerBuf)

	var questions []Question
	var answers []Answer

	j := 0
	i := 12

	var labels []string

	for len(questions) != int(h.QDCOUNT) {
		labelSize := int(buf[i])
		i++

		label := string(buf[i : i+labelSize])
		labels = append(labels, label)

		i += labelSize

		if buf[i] == byte(192) {
			j = i + 1
			i = int(buf[j])
		}

		if buf[i] == byte(0) {
			if j != 0 {
				i = j
			}

			q := BuildQuestion(labels, buf[i+1:i+3], buf[i+3:i+5])
			questions = append(questions, q)
			labels = labels[:0]
			j = 0
			i += 5
		}
	}

	rest := buf[i:]

	if len(rest) > 0 {
		for i := uint16(0); i < h.QDCOUNT; i++ {
			j := bytes.IndexByte(rest, byte(0))

			dataLen := binary.BigEndian.Uint16(rest[j+9 : j+11])

			newAnswer := BuildAnswer(rest[:j+11+int(dataLen)])
			answers = append(answers, newAnswer)

			rest = rest[j+15:]
		}
	}

	m := Message{
		Header:   h,
		Question: questions,
		Answer:   answers,
	}

	return m
}
