package http

import (
	"errors"
	"fmt"
	"log"
	"net"
	"sync/atomic"
)

type Server struct {
	listener net.Listener
	isClosed atomic.Bool
	Handler  Handler
	Addres   string
}

var (
	ErrServerClosed = errors.New("server closed")
)

type Handler func(res *Response, req *Request)

func (s *Server) closed() bool {
	return s.isClosed.Load()
}
func NewServer(handler Handler) *Server {
	s := &Server{Handler: handler}
	return s
}
func (s *Server) ListenAndServe(port int) error {
	if s.closed() {
		return ErrServerClosed
	}
	defer s.close()
	s.Addres = fmt.Sprintf(":%d", port)
	listener, err := net.Listen("tcp", s.Addres)
	if err != nil {
		return fmt.Errorf("error starting server:%v", err)
	}
	s.listener = listener
	return s.listen()
}

func (s *Server) listen() error {
	for {
		conn, err := s.listener.Accept()
		if s.closed() {
			break
		}
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		go s.handle(conn)
	}
	return ErrServerClosed
}
func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	res := NewResponse(conn)

	r, err := requestFromReader(conn)
	if err != nil {
		res.Headers.Set("Content-Type", "text/plain")
		res.Status(StatusBadRequest)
		res.Send([]byte(statusText(StatusBadRequest)))
		return
	}
	s.Handler(res, r)
}

func (s *Server) close() {
	s.isClosed.Store(true)
	if s.listener != nil {
		s.listener.Close()
	}
}
