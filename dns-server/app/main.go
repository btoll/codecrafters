package main

import (
	"flag"
	"fmt"
	"net"
	"os"

	"github.com/codecrafters-io/dns-server-starter-go/app/dns"
)

//func boolToInt(b bool) int {
//	if b {
//		return 1
//	}
//	return 0
//}

//func intToBool(v int) bool {
//	if v == 1 {
//		return true
//	}
//	return false
//}

var (
	udpBufferSize int = 512
	resolverAddr  string
)

func main() {
	flag.StringVar(&resolverAddr, "resolver", "", "Address of forwarding DNS server")
	flag.Parse()

	udpAddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:2053")
	if err != nil {
		fmt.Println("Failed to resolve UDP address:", err)
		return

	}
	udpConn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		fmt.Println("Failed to bind to address:", err)
		return
	}
	defer udpConn.Close()

	buf := make([]byte, udpBufferSize)

	for {
		size, source, err := udpConn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Error receiving data:", err)
			break
		}

		header := dns.ParseHeader(buf[:dns.DNSHeaderLength])
		questions := make([]*dns.DNSQuestion, header.QDCOUNT)
		answers := make([]*dns.DNSAnswer, header.QDCOUNT)

		for i, offset := 0, dns.DNSHeaderLength; i < int(header.QDCOUNT); i++ {
			questions[i], offset = dns.ParseQuestion(buf[:size], offset)
			answers[i] = &dns.DNSAnswer{
				RNAME:  questions[i].QNAME,
				RTYPE:  1,
				RCLASS: 1,
				TTL:    600,
				LENGTH: 4,
				RDATA:  net.ParseIP("8.8.8.8"),
			}
		}

		if resolverAddr != "" {
			conn, err := net.Dial("udp", resolverAddr)
			if err != nil {
				fmt.Fprintln(os.Stderr, "dial:", err)
				break
			}
			defer conn.Close()

			for i, question := range questions {
				dnsMessage := dns.DNSMessage{
					Header:   header,
					Question: []*dns.DNSQuestion{question},
				}

				numWriteBytes, err := conn.Write(dnsMessage.Marshal())
				if err != nil {
					fmt.Fprintln(os.Stderr, "write:", err)
					break
				}
				b := make([]byte, udpBufferSize)
				readBytes, err := conn.Read(b)
				if err != nil {
					fmt.Fprintln(os.Stderr, "write:", err)
				}

				if readBytes > numWriteBytes {
					answers[i] = dns.ParseAnswer(b[numWriteBytes:readBytes])
				}
			}

			header.ANCOUNT = uint16(len(answers))
			header.Flags.QR = 1
			dnsMessage := dns.DNSMessage{
				Header:   header,
				Question: questions,
				Answer:   answers,
			}
			buf := dnsMessage.Marshal()

			_, err = udpConn.WriteToUDP(buf, source)
			if err != nil {
				fmt.Println("Failed to send response:", err)
			}
		}
	}
}
