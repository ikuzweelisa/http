package main

import (
	"fmt"
	"learn/http/internal/request"
	"log"
	"log/slog"
	"net"
)

func main() {
	l, err := net.Listen("tcp", ":42069")
	if err != nil {
		panic(err)
	}
	for {
		conn, err := l.Accept()
		if err != nil {
			log.Panicln(err)
		}

		request, err := request.RequestFromReader(conn)
		if err != nil {
			slog.Error("Error", "error", err)
		}
		fmt.Printf("Request line:\n")
		fmt.Printf("- Method: %s\n", request.RequestLine.Method)
		fmt.Printf("- Target: %s\n", request.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", request.RequestLine.HttpVersion)
		fmt.Printf("Headers:\n")
		request.Headers.ForEach(func(k, v string) {
			fmt.Printf("- %s: %s\n", k, v)
		})
		fmt.Println("Body:")
		fmt.Println(string(request.Body))
	}
}
