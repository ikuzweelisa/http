
## HTTP Server

A Minimal and express-like `http-parser` and `server` written in `go`

> **WARNING**: This package is not intended for any production use.

### Installation

```bash
go get github.com/ikuzweelisa/http
```

### example

```go

package main

import (
	"fmt"
	
	"github.com/ikuzweelisa/http"
)

const port int = 8080

func main() {
	s := server.NewServer(func(res *response.Response, req *request.Request) {
		resp := make(map[string]string)
		if req.Target == "/" && req.Method == "GET" {
			resp["message"] = "Hello world"
			res.JSON(resp)
			return
		}
		resp["error"] = "method not allowed"
		res.Status(response.StatusNotAllowed)
		res.JSON(resp)
	})
	fmt.Println("Server started on port", port)
	panic(s.ListenAndServe(port))
}
```

### Resources

[HTTP Protocol Course](https://www.boot.dev/courses/learn-http-protocol-golang)

[RFC](https://datatracker.ietf.org/doc/html/rfc9112)

### LICENSE

MIT LICENSE