package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	hdrs "learn/http/internal/headers"
	"learn/http/internal/request"
	"learn/http/internal/response"
	"learn/http/internal/server"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

const port int = 42069
const template string = `<html>
  <head>
    <title>%s</title>
  </head>
  <body>
    <h1>%s</h1>
    <p>%s</p>
  </body>
 </html>`

func main() {
	s, err := server.Serve(port, func(w *response.Writer, r *request.Request) {
		headers := response.GetDefaultHeaders()
		headers.Set("Content-Type", "text/html")
		if r.RequestLine.RequestTarget == "/yourproblem" {
			res := fmt.Sprintf(template, "400 Bad Request", response.StatusText(response.StatusBadRequest), "Your request honestly kinda sucked.")
			headers.Set("Content-Length", fmt.Sprint(len(res)))
			w.WriteStatusLine(response.StatusBadRequest)
			w.WriteHeaders(headers)
			w.WriteBody([]byte(res))
			return
		}
		if r.RequestLine.RequestTarget == "/myproblem" {
			statusText := response.StatusText(response.StatusInternalServerError)
			res := fmt.Sprintf(template, fmt.Sprintf("%d %s", response.StatusInternalServerError, statusText), statusText, "Okay, you know what? This one is on me.")
			headers.Set("Content-Length", fmt.Sprint(len(res)))
			w.WriteStatusLine(response.StatusInternalServerError)
			w.WriteHeaders(headers)
			w.WriteBody([]byte(res))
			return
		}
		if target, ok := strings.CutPrefix(r.RequestLine.RequestTarget, "/httpbin/"); ok {
			res, err := http.Get(fmt.Sprintf("https://httpbin.org/%s", target))
			if err != nil {
				statusText := response.StatusText(response.StatusBadGateway)
				headers.Set("Content-Length", fmt.Sprint(len(statusText)))
				headers.ReplaceOrSet("Content-Type", "text/plain")
				w.WriteStatusLine(response.StatusBadGateway)
				w.WriteHeaders(headers)
				w.WriteBody([]byte(statusText))
				return
			}
			defer res.Body.Close()
			headers.Delete("Content-Length")
			headers.Set("Transfer-Encoding", "chunked")
			headers.Set("Trailer", "X-Content-SHA256")
			headers.Set("Trailer", "X-Content-Length")
			headers.ReplaceOrSet("Content-Type", "text/plain")
			w.WriteStatusLine(response.StatusOK)
			w.WriteHeaders(headers)
			body := []byte{}
			for {
				buff := make([]byte, 32)
				n, err := res.Body.Read(buff)
				if err != nil {
					break
				}
				body = append(body, buff[:n]...)
				w.WriteChunkedBody(buff[:n])
			}
			w.WriteChunkedBodyDone()
			trailers := hdrs.NewHeaders()
			hash := sha256.Sum256(body)
			trailers.Set("X-Content-Length", fmt.Sprint(len(body)))
			trailers.Set("X-Content-SHA256", hex.EncodeToString(hash[:]))
			w.WriteTrailers(trailers)
			return
		}
		if r.RequestLine.RequestTarget == "/video" {
			f, err := os.ReadFile("assets/vim.mp4")
			if err != nil {
				statusText := response.StatusText(response.StatusInternalServerError)
				headers.ReplaceOrSet("Content-Lenght", fmt.Sprint(len(statusText)))
				headers.ReplaceOrSet("Content-Type", "text/plain")
				w.WriteStatusLine(response.StatusInternalServerError)
				w.WriteHeaders(headers)
				w.WriteBody([]byte(statusText))
				return
			}
			headers.ReplaceOrSet("Content-Lenght", fmt.Sprint(len(f)))
			headers.ReplaceOrSet("Content-Type", "video/mp4")
			w.WriteStatusLine(response.StatusOK)
			w.WriteHeaders(headers)
			w.WriteBody(f)
			return
		}
		statusText := response.StatusText(response.StatusOK)
		res := fmt.Sprintf(template, fmt.Sprintf("%d %s", response.StatusOK, statusText), "Success!", "Your request was an absolute banger.")
		headers.Set("Content-Length", fmt.Sprint(len(res)))
		w.WriteStatusLine(response.StatusOK)
		w.WriteHeaders(headers)
		w.WriteBody([]byte(res))
	})
	if err != nil {
		log.Panicf("Error starting server: %v", err)
	}
	defer s.Close()
	log.Println("Server started on port", port)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
