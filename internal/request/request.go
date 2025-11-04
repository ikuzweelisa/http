package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"learn/http/internal/headers"
	"strings"
)

type Request struct {
	RequestLine RequestLine
	state       requestState
	Headers     headers.Headers
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type requestState int

const (
	StateInit requestState = iota
	StateDone
	StateParsingHeaders
)

const crlf = "\r\n"

func (r *Request) done() bool {
	return r.state == StateDone
}

func (r *Request) parse(data []byte) (int, error) {
	switch r.state {
	case StateInit:
		requestLine, n, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, nil
		}
		r.RequestLine = *requestLine
		r.state = StateParsingHeaders
		return n, nil
	case StateDone:
		return 0, fmt.Errorf("error: trying to read in done state")
	case StateParsingHeaders:
		n, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, nil
		}
		if done {
			r.state = StateDone
		}
		return n, nil
	default:
		return 0, fmt.Errorf("unkown state")
	}
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	buff := make([]byte, 1024)
	readToIdx := 0
	req := &Request{
		state:   StateInit,
		Headers: *headers.NewHeaders(),
	}
	for !req.done() {
		n, err := reader.Read(buff[readToIdx:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				req.state = StateDone
				break
			}
			return nil, err
		}
		readToIdx += n
		bytesParsed, err := req.parse(buff[:readToIdx])
		if err != nil {
			return nil, err
		}
		copy(buff, buff[bytesParsed:])
		readToIdx -= bytesParsed
	}

	return req, nil
}

func parseRequestLine(data []byte) (*RequestLine, int, error) {
	idx := bytes.Index(data, []byte(crlf))
	if idx == -1 {
		return nil, 0, nil
	}
	requestLineText := string(data[:idx])
	requestLine, err := requestLineFromString(requestLineText)
	if err != nil {
		return nil, 0, err
	}
	return requestLine, idx + len(crlf), nil
}

func requestLineFromString(str string) (*RequestLine, error) {
	parts := strings.Split(str, " ")
	if len(parts) != 3 {
		return nil, fmt.Errorf("poorly formatted request-line: %s", str)
	}

	method := parts[0]
	for _, c := range method {
		if c < 'A' || c > 'Z' {
			return nil, fmt.Errorf("invalid method: %s", method)
		}
	}

	requestTarget := parts[1]

	versionParts := strings.Split(parts[2], "/")
	if len(versionParts) != 2 {
		return nil, fmt.Errorf("malformed start-line: %s", str)
	}

	httpPart := versionParts[0]
	if httpPart != "HTTP" {
		return nil, fmt.Errorf("unrecognized HTTP-version: %s", httpPart)
	}
	version := versionParts[1]
	if version != "1.1" {
		return nil, fmt.Errorf("unrecognized HTTP-version: %s", version)
	}

	return &RequestLine{
		Method:        method,
		RequestTarget: requestTarget,
		HttpVersion:   versionParts[1],
	}, nil
}
