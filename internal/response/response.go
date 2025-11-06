package response

import (
	"fmt"
	"io"
	"learn/http/internal/headers"
)

type StatusCode int

const (
	StatusOK                  = 200
	StatusBadRequest          = 400
	StatusInternalServerError = 500
)

func StatusText(code StatusCode) string {
	switch code {
	case StatusBadRequest:
		return "Bad Request"
	case StatusOK:
		return "OK"
	case StatusInternalServerError:
		return "Internal Server Error"
	default:
		return ""
	}
}

const crsf string = "\r\n"

type Writer struct {
	io.Writer
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) {
	fmt.Fprintf(w, "HTTP/1.1 %d %s%s", statusCode, StatusText(statusCode), crsf)
}
func (w *Writer) WriteHeaders(headers headers.Headers) {
	headers.ForEach(func(k, v string) {
		fmt.Fprintf(w, "%s: %s%s", k, v, crsf)
	})
	w.Write([]byte(crsf))
}
func (w *Writer) WriteBody(p []byte) {
	w.Write(p)
}

func NewWritter(w io.Writer) *Writer {
	return &Writer{
		Writer: w,
	}
}

func GetDefaultHeaders() headers.Headers {
	headers := headers.NewHeaders()
	headers.Set("Connection", "close")
	return headers
}
