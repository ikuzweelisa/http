package http

import (
	"encoding/json"
	"fmt"
	"io"
)

const crsf string = "\r\n"

type StatusCode int

const (
	StatusOK                  = 200
	StatusBadRequest          = 400
	StatusInternalServerError = 500
	StatusBadGateway          = 502
	StatusNotAllowed          = 405
)

func statusText(code StatusCode) string {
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

type Response struct {
	status     StatusCode
	statusText string
	body       []byte
	Headers    Headers
	Trailer    Headers
	writter    io.Writer
}

func (r *Response) Status(code StatusCode) {
	r.status = code
	r.statusText = statusText(code)
}

func (r *Response) writeStatusLine(statusCode StatusCode) {
	fmt.Fprintf(r.writter, "HTTP/1.1 %d %s%s", statusCode, r.statusText, crsf)
}
func (r *Response) writeHeaders(headers Headers) {
	headers.ForEach(func(k, v string) {
		fmt.Fprintf(r.writter, "%s: %s%s", k, v, crsf)
	})
	r.writter.Write([]byte(crsf))
}
func (r *Response) JSON(v any) error {
	p, err := json.Marshal(v)
	if err != nil {
		return err
	}
	r.Headers.replaceOrSet("Content-Type", "application/json")
	r.Send(p)
	return nil
}
func (r *Response) Redirect(url string, status StatusCode) {
	r.Status(status)
	r.Headers.Set("Location", url)
	r.writeStatusLine(r.status)
	r.writeHeaders(r.Headers)
}
func (r *Response) Send(p []byte) {
	r.Headers.replaceOrSet("Content-Length", fmt.Sprint(len(p)))
	r.body = p
	r.writeStatusLine(r.status)
	r.writeHeaders(r.Headers)
	r.writter.Write(r.body)
	r.writeHeaders(r.Trailer)
}

func NewResponse(w io.Writer) *Response {
	return &Response{
		writter:    w,
		status:     StatusOK,
		statusText: statusText(StatusOK),
		Headers:    GetDefaultHeaders(),
		body:       make([]byte, 0),
	}
}

func GetDefaultHeaders() Headers {
	headers := newHeaders()
	headers.Set("Connection", "close")
	return headers
}
