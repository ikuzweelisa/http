package request

import (
	"fmt"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

var SEPARATOR = "\r\n"

var ErrMalformedRequest = fmt.Errorf("invalid request-line")
var ErrUnSupportedVersion=fmt.Errorf("un supported http version")

func parseRequestLine(data string) (*RequestLine, error) {
	idx := strings.Index(data, SEPARATOR)
	if idx == -1 {
		return nil, ErrMalformedRequest
	}
	start := data[:idx]
	parts := strings.Split(start, " ")
	if len(parts) != 3 {
		return nil, ErrMalformedRequest
	}
	httpParts := strings.Split(parts[2], "/")
	if len(httpParts) != 2 || httpParts[0] != "HTTP" || httpParts[1] != "1.1" {
		return nil, ErrMalformedRequest
	}
	return &RequestLine{
		HttpVersion:   httpParts[1],
		RequestTarget: parts[1],
		Method:        parts[0],
	}, nil

}

func RequestFromReader(r io.Reader) (*Request, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	requestLine, err := parseRequestLine(string(data))
	if err != nil {
		return nil, err
	}
	return &Request{
		RequestLine: *requestLine,
	}, nil
}
