package main

import (
	"errors"
	"fmt"
	"strings"
)

type Header map[string]string

func (h Header) Get(k string) (string, bool) {
	var v string
	if v = h[k]; v == "" {
		return "", false
	}
	return v, true
}

func (h Header) Set(k, v string) error {
	if len(k) == 0 {
		return errors.New("Key cannot be zero length.")
	}
	h[k] = v
	return nil
}

type Request struct {
	Method        string
	URL           string
	Protocol      string
	Host          string
	Header        Header
	ContentLength int64
}

type Response struct {
	Status string
	//	StatusCode    int
	//	Protocol      string
	Header        Header
	Body          []byte
	ContentLength int64
	buf           []byte
}

func (r *Response) Write() []byte {
	r.buf = r.WriteStatus()
	if bs := r.WriteHeader(); bs != nil {
		r.buf = append(r.buf, bs...)
	}
	if bs := r.WriteBody(); bs != nil {
		r.buf = append(r.buf, bs...)
	}
	return r.buf
}

func (r *Response) WriteBody() []byte {
	return []byte(r.Body)
}

func (r *Response) WriteHeader() []byte {
	builder := new(strings.Builder)
	for k, v := range r.Header {
		builder.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}
	builder.WriteString("\r\n")
	return []byte(builder.String())
}

func (r *Response) WriteStatus() []byte {
	builder := new(strings.Builder)
	builder.WriteString(r.Status)
	builder.WriteString("\r\n")
	return []byte(builder.String())
}
