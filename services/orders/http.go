package main

import (
	"context"
	"log"
	"net/http"

	handler "github.com/sikozonpc/kitchen/services/orders/handler/orders"
	"github.com/sikozonpc/kitchen/services/orders/service"
)

type httpServer struct {
	addr   string
	server *http.Server
}

func NewHttpServer(addr string) *httpServer {
	return &httpServer{addr: addr}
}

func (s *httpServer) Run() error {
	router := http.NewServeMux()

	orderService := service.NewOrderService()
	orderHandler := handler.NewHttpOrdersHandler(orderService)
	orderHandler.RegisterRouter(router)

	s.server = &http.Server{Addr: s.addr, Handler: router}

	log.Println("Starting server on", s.addr)
	return s.server.ListenAndServe()
}

func (s *httpServer) Shutdown(ctx context.Context) error {
	if s.server == nil {
		return nil
	}
	log.Println("Shutting down orders HTTP server")
	return s.server.Shutdown(ctx)
}
