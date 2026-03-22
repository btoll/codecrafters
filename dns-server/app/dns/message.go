package dns

type DNS interface {
	Marshal() []byte
}

type DNSMessage struct {
	Header   *DNSHeader
	Question []*DNSQuestion
	Answer   []*DNSAnswer
}

func (dm *DNSMessage) Marshal() []byte {
	var buf []byte
	buf = dm.Header.Marshal()
	for _, q := range dm.Question {
		buf = append(buf, q.Marshal()...)
	}
	for _, a := range dm.Answer {
		buf = append(buf, a.Marshal()...)
	}
	return buf
}
