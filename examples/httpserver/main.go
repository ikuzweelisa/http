package main

import (
	"github.com/ikuzweelisa/http/internal/request"
	"github.com/ikuzweelisa/http/internal/response"
	"github.com/ikuzweelisa/http/internal/server"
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
