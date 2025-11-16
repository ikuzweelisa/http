## HTTP Server

A Minimal and faster `http-parser` and `server` written in `go`

### Installation

```bash
https://github.com/ikuzweelisa/http.git
go mod tidy
```

### Testing

```bash
go test ./... -v --timeout 30s
```

### running

```bash
# Http Server
go run ./examples/httpserver
# Tcp Server 
go run ./examples/tcpserver
```

### example

```go
package main

import (
	"learn/http/internal/request"
	"learn/http/internal/response"
	"learn/http/internal/server"
	"log"
	"os"
	"os/signal"
	"syscall"
)

const port int = 8080

func main() {
	s, err := server.Serve(port, func(res *response.Response, req *request.Request) {
		if req.Target == "/" && req.Method == "GET" {
			res.Status(response.StatusOK)
			resp := make(map[string]string)
			resp["message"] = "Hello world"
			res.JSON(resp)
			res.Write()
			return
		}
		resp := make(map[string]string)
		resp["error"] = "method not allowed"
		res.Status(response.StatusNotAllowed)
		res.JSON(resp)
		res.Write()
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
```

### Resources

[HTTP Protocol Course](https://www.boot.dev/courses/learn-http-protocol-golang)
[RFC](https://datatracker.ietf.org/doc/html/rfc9112)

### LICENSE

MIT LICENSE