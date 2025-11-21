package request

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/ikuzweelisa/http/internal/headers"
	"io"
	"strconv"
	"strings"
)

type Request struct {
	state       requestState
	Headers     headers.Headers
	Body        []byte
	bodyRead    int
	ctx         context.Context
	HttpVersion string
	Target      string
	Method      string
}

type requestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type requestState int

const (
	stateInit requestState = iota
	stateDone
	stateParsingHeaders
	stateParsingBody
)

const crlf = "\r\n"

func (r *Request) Context() context.Context {
	if r.ctx != nil {
		return r.ctx
	}
	return context.Background()
}
func (r *Request) UserAgent() string {
	v, ok := r.Headers.Get("User-Agent")
	if !ok {
		return ""
	}
	return v
}

func (r *Request) done() bool {
	return r.state == stateDone
}
func (r *Request) parse(data []byte) (int, error) {
	bytesParsed := 0
	for !r.done() {
		n, err := r.parseSingle(data[bytesParsed:])
		if err != nil {
			return 0, err
		}
		if n == 0 {
			break
		}
		bytesParsed += n

	}
	return bytesParsed, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	switch r.state {
	case stateInit:
		requestLine, n, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, nil
		}
		r.Method = requestLine.Method
		r.Target = requestLine.RequestTarget
		r.HttpVersion = requestLine.HttpVersion
		r.state = stateParsingHeaders
		return n, nil
	case stateDone:
		return 0, fmt.Errorf("error: trying to read in done state")
	case stateParsingHeaders:
		n, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}
		if done {
			r.state = stateParsingBody
		}
		return n, nil
	case stateParsingBody:
		contentLenght, ok := r.Headers.Get("Content-Length")
		if !ok {
			r.state = stateDone
			return len(data), nil
		}
		lenght, err := strconv.Atoi(contentLenght)
		if err != nil {
			return 0, fmt.Errorf("malformed Content-Length: %s", err)
		}

		r.Body = append(r.Body, data...)
		r.bodyRead += len(data)
		if r.bodyRead > lenght {
			return 0, fmt.Errorf("Content-Length too large")
		}
		if r.bodyRead == lenght {
			r.state = stateDone
		}
		return len(data), nil

	default:
		return 0, fmt.Errorf("unkown state")
	}
}

func NewRequest() *Request {
	return &Request{
		state:   stateInit,
		Headers: headers.NewHeaders(),
		Body:    make([]byte, 0),
		ctx:     context.Background(),
	}
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	buff := make([]byte, 1024)
	readToIdx := 0
	req := NewRequest()
	for !req.done() {
		n, err := reader.Read(buff[readToIdx:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				if req.state != stateDone {
					return nil, fmt.Errorf("incomplete request, in state: %d, read n bytes on EOF: %d", req.state, n)
				}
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

func parseRequestLine(data []byte) (*requestLine, int, error) {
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

func requestLineFromString(str string) (*requestLine, error) {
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

	return &requestLine{
		Method:        method,
		RequestTarget: requestTarget,
		HttpVersion:   versionParts[1],
	}, nil
}
