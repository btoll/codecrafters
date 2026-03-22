package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var (
	directory string
	encodings = map[string]bool{
		"gzip": true,
	}
	protocol = "HTTP/1.1"

	Status200 = fmt.Sprintf("%s 200 OK", protocol)
	Status201 = fmt.Sprintf("%s 201 Created", protocol)
	Status404 = fmt.Sprintf("%s 404 Not Found", protocol)
)

func debugRequest(r *Request) {
	fmt.Printf("%+v\n", r)
	for k, v := range r.Header {
		fmt.Println("k, v", k, v)
	}
}

func debugResponse(r *Response) {
	fmt.Printf("%+v\n", r)
	for k, v := range r.Header {
		fmt.Println("k, v", k, v)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	// This infinite loop will keep the tcp connection persistent as defined by the http1.1 protocol.
	// Now, the same tcp connection can be used by multiple requests.
	for {
		rd := bufio.NewReader(conn)
		req := handleRequest(rd)
		resp := &Response{
			Header: make(Header),
		}

		if shouldCloseConnection(req) {
			resp.Header.Set("Connection", "close")
		}

		if req.Method == http.MethodGet {
			if req.URL == "/" {
				resp.Status = Status200
			} else if strings.HasPrefix(req.URL, "/files") {
				if directory == "" {
					fmt.Fprintln(os.Stderr, "Must set `directory` as an absolute path.")
				} else {
					after, _ := strings.CutPrefix(req.URL, "/files/")
					cleanPath := filepath.Clean(after)
					if fileInfo, err := os.Stat(fmt.Sprintf("%s/%s", directory, cleanPath)); err == nil {
						resp.Status = Status200
						resp.Header.Set("Content-Type", "application/octet-stream")
						resp.Header.Set("Content-Length", strconv.Itoa(int(fileInfo.Size())))
						bs, err := os.ReadFile(fmt.Sprintf("%s/%s", directory, cleanPath))
						if err != nil {
							fmt.Fprintln(os.Stderr, err)
						}
						resp.Body = bs
					} else if errors.Is(err, os.ErrNotExist) {
						resp.Status = Status404
					} //else {
					//TODO
					//}
				}
			} else if req.URL == "/user-agent" {
				resp.Status = Status200
				if v, ok := req.Header.Get("User-Agent"); ok {
					resp.Body = []byte(v)
				}
				resp.Header.Set("Content-Type", "text/plain")
				resp.Header.Set("Content-Length", strconv.Itoa(len(resp.Body)))
			} else if strings.HasPrefix(req.URL, "/echo") {
				resp.Status = Status200
				after, _ := strings.CutPrefix(req.URL, "/echo/")
				cleanPath := filepath.Clean(after)
				resp.Body = []byte(cleanPath)
				resp.Header.Set("Content-Type", "text/plain")
				resp.Header.Set("Content-Length", strconv.Itoa(len(cleanPath)))
				if v, ok := req.Header.Get("Accept-Encoding"); ok {
					for _, v := range strings.Split(v, ",") {
						if isValidEncoding(strings.TrimSpace(v)) {
							var b bytes.Buffer
							w := gzip.NewWriter(&b)
							_, err := w.Write([]byte(cleanPath))
							if err != nil {
								fmt.Fprintln(os.Stderr, err)
							}
							err = w.Close()
							if err != nil {
								fmt.Fprintln(os.Stderr, err)
							}
							resp.Body = b.Bytes()
							resp.Header.Set("Content-Length", strconv.Itoa(b.Len()))
							resp.Header.Set("Content-Encoding", "gzip")
							break
						}
					}
				}
			} else {
				resp.Status = Status404
			}
		} else if req.Method == http.MethodPost {
			resp.Status = Status201
			// Get the request body.
			if v, ok := req.Header.Get("Content-Length"); !ok {
				fmt.Fprintln(os.Stderr, "Content-Length is not set as a header")
			} else {
				i, err := strconv.Atoi(strings.TrimSpace(v))
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
				}
				buf := make([]byte, i)
				if n, err := io.ReadFull(rd, buf); err != nil {
					fmt.Fprintln(os.Stderr, err)
				} else {
					resp.Header.Set("Content-Length", strconv.Itoa(n))
					resp.Body = buf[:n]
				}
				resp.Header.Set("Content-Type", "application/octet-stream")
				if filename, ok := strings.CutPrefix(req.URL, "/files/"); ok {
					fd, err := os.Create(filepath.Join(directory, filename))
					if err != nil {
						fmt.Fprintln(os.Stderr, err)
					}
					defer fd.Close()
					fd.Write(buf)
				}
			}
		}

		_, err := conn.Write(resp.Write())
		if err != nil {
			return
		}
		if shouldCloseConnection(req) {
			err := conn.Close()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
			os.Exit(0)
		}
	}
}

func handleRequest(rd *bufio.Reader) *Request {
	req := &Request{
		Header: make(Header),
	}
	// First, get the request line -> GET /index.html HTTP/1.1\r\n
	line, err := rd.ReadSlice('\n')
	if errors.Is(err, io.EOF) {
		return req
	}
	s := string(line[:len(line)-2])
	requestLine := strings.Split(s, " ")
	req.Method = requestLine[0]
	req.URL = requestLine[1]

	// Next, get all of the headers:
	for {
		line, _ := rd.ReadSlice('\n')
		header := strings.Split(string(line), ":")
		// The headers section will end with a line with only the CRLF.
		if string(line) == "\r\n" {
			break
		}
		l := strings.TrimLeft(strings.TrimRight(header[1][:len(header[1])], "\r\n"), " ")
		req.Header.Set(header[0], l)
	}

	return req
}

func isValidEncoding(algo string) bool {
	if encodings[algo] {
		return true
	}
	return false
}

func shouldCloseConnection(req *Request) bool {
	if v, ok := req.Header.Get("Connection"); ok && v == "close" {
		return true
	}
	return false
}

func main() {
	flag.StringVar(&directory, "directory", "", "The directory that contains the files for download as an absolute path.")
	flag.Parse()

	// If directory isn't a CLI param (i.e., it's considered empty), `filepath.Clean` will return `.` for the present dir.
	directory = filepath.Clean(directory)
	if directory != "." && directory[0] != '/' {
		fmt.Fprintln(os.Stderr, "Directory path must be absolute.")
		os.Exit(1)
	}

	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to bind to port 4221")
		os.Exit(1)
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error accepting connection: ", err.Error())
			continue
		}
		go handleConnection(conn)
	}
}
