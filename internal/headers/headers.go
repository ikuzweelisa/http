package headers

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

const crlf = "\r\n"

const acceptedRegex = "^[!#$%&'*+\\-.^_`|~0-9a-zA-Z]+$"

type Headers struct {
	headers map[string]string
}

func (h *Headers) Set(key, val string) {
	name := strings.ToLower(key)
	if existing, ok := h.Get(key); ok {
		h.headers[name] = fmt.Sprintf("%s, %s", existing, val)
		return
	}
	h.headers[name] = val
}

func (h *Headers) Get(key string) (string, bool) {
	v, ok := h.headers[strings.ToLower(key)]
	return v, ok
}
func (h *Headers) ForEach(cb func(k, v string)) {
	for k, v := range h.headers {
		cb(k, v)
	}
}
func (h *Headers) ReplaceOrSet(key, val string) {
	h.headers[strings.ToLower(key)] = val
}
func (h *Headers) Delete(name string) {
	delete(h.headers, strings.ToLower(name))
}

func NewHeaders() Headers {
	return Headers{
		headers: make(map[string]string),
	}
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	idx := bytes.Index(data, []byte(crlf))
	if idx == -1 {
		return 0, false, nil
	}
	if idx == 0 {
		return 2, true, nil
	}

	parts := bytes.SplitN(data[:idx], []byte(":"), 2)
	key := string(parts[0])

	if key != strings.TrimRight(key, " ") {
		return 0, false, fmt.Errorf("invalid header name: %s", key)
	}
	key = strings.TrimSpace(key)
	match, err := regexp.MatchString(acceptedRegex, key)
	if err != nil {
		return 0, false, err
	}
	if !match {
		return 0, false, fmt.Errorf("invalid header name: %s", key)
	}

	value := bytes.TrimSpace(parts[1])

	h.Set(key, string(value))
	return idx + 2, false, nil
}
