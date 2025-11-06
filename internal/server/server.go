package server

import (
	"fmt"
	"learn/http/internal/request"
	"learn/http/internal/response"
	"log"
	"net"
	"sync/atomic"
)

type Server struct {
	listener net.Listener
	isClosed atomic.Bool
	Handler  Handler
}

type Handler func(w *response.Writer, req *request.Request)

func (s *Server) closed() bool {
	return s.isClosed.Load()
}
func Serve(port int, handler Handler) (*Server, error) {

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, fmt.Errorf("error starting server:%v", err)
	}
	s := &Server{listener: listener, Handler: handler}
	go s.listen()
	return s, nil
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if s.closed() {
			continue
		}
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		go s.handle(conn)
	}
}
func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	w := response.NewWritter(conn)

	r, err := request.RequestFromReader(conn)
	if err != nil {
		statusText := response.StatusText(response.StatusBadRequest)
		headers := response.GetDefaultHeaders()
		headers.Set("Content-Length", fmt.Sprint(len(statusText)))
		headers.Set("Content-Type", "text/plain")
		w.WriteStatusLine(response.StatusBadRequest)
		w.WriteHeaders(headers)
		w.WriteBody([]byte(statusText))
		return
	}
	s.Handler(w, r)
}

func (s *Server) Close() {
	s.isClosed.Store(true)
	if s.listener != nil {
		s.listener.Close()
	}
}
