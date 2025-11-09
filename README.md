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
go run ./cmd/httpserver
# Tcp Server 
go run ./cmd/tcpserver
```

### LICENSE

MIT LICENSE