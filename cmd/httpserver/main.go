package main

import (
	"fmt"
	"learn/http/internal/request"
	"learn/http/internal/response"
	"learn/http/internal/server"
	"log"
	"os"
	"os/signal"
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
		switch r.RequestLine.RequestTarget {
		case "/yourproblem":
			res := fmt.Sprintf(template, "400 Bad Request", response.StatusText(response.StatusBadRequest), "Your request honestly kinda sucked.")
			headers.Set("Content-Length", fmt.Sprint(len(res)))
			w.WriteStatusLine(response.StatusBadRequest)
			w.WriteHeaders(headers)
			w.WriteBody([]byte(res))
			return
		case "/myproblem":
			statusText := response.StatusText(response.StatusInternalServerError)
			res := fmt.Sprintf(template, fmt.Sprintf("%d %s", response.StatusInternalServerError, statusText), statusText, "Okay, you know what? This one is on me.")
			headers.Set("Content-Length", fmt.Sprint(len(res)))
			w.WriteStatusLine(response.StatusInternalServerError)
			w.WriteHeaders(headers)
			w.WriteBody([]byte(res))
			return
		default:
			statusText := response.StatusText(response.StatusOK)
			res := fmt.Sprintf(template, fmt.Sprintf("%d %s", response.StatusOK, statusText), "Success!", "Your request was an absolute banger.")
			headers.Set("Content-Length", fmt.Sprint(len(res)))
			w.WriteStatusLine(response.StatusOK)
			w.WriteHeaders(headers)
			w.WriteBody([]byte(res))
		}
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
