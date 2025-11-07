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
	StatusBadGateway          = 502
)

func StatusText(code StatusCode) string {
	switch code {
	case StatusBadRequest:
		return "Bad Request"
	case StatusOK:
		return "OK"
	case StatusInternalServerError:
		return "Internal Server Error"
	case StatusBadGateway:
		return "Bad Gateway"
	default:
		return ""
	}
}

const crsf string = "\r\n"

type Writer struct {
	writer io.Writer
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) {
	fmt.Fprintf(w.writer, "HTTP/1.1 %d %s%s", statusCode, StatusText(statusCode), crsf)
}
func (w *Writer) WriteHeaders(headers headers.Headers) {
	headers.ForEach(func(k, v string) {
		fmt.Fprintf(w.writer, "%s: %s%s", k, v, crsf)
	})
	w.writer.Write([]byte(crsf))
}
func (w *Writer) WriteBody(p []byte) {
	w.writer.Write(p)
}
func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	n, err := fmt.Fprintf(w.writer, "%x%s%s%s", len(p), crsf, p, crsf)
	return n, err
}
func (w *Writer) WriteTrailers(headers headers.Headers) {
	headers.ForEach(func(k, v string) {
		fmt.Fprintf(w.writer, "%s: %s%s", k, v, crsf)
	})
	w.writer.Write([]byte(crsf))
}
func (w *Writer) WriteChunkedBodyDone() (int, error) {
	n, err := fmt.Fprintf(w.writer, "0%s", crsf)
	return n, err
}

func NewWritter(w io.Writer) *Writer {
	return &Writer{
		writer: w,
	}
}

func GetDefaultHeaders() headers.Headers {
	headers := headers.NewHeaders()
	headers.Set("Connection", "close")
	return headers
}
