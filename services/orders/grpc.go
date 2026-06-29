package main

import (
	"log"
	"net"

	handler "github.com/sikozonpc/kitchen/services/orders/handler/orders"
	"github.com/sikozonpc/kitchen/services/orders/service"
	"google.golang.org/grpc"
)

type gRPCServer struct {
	addr       string
	grpcServer *grpc.Server
	lis        net.Listener
}

func NewGRPCServer(addr string) *gRPCServer {
	return &gRPCServer{addr: addr}
}

func (s *gRPCServer) Run() error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}

	s.lis = lis
	s.grpcServer = grpc.NewServer()

	// register our grpc services
	orderService := service.NewOrderService()
	handler.NewGrpcOrdersService(s.grpcServer, orderService)

	log.Println("Starting gRPC server on", s.addr)

	return s.grpcServer.Serve(lis)
}

func (s *gRPCServer) Stop() {
	if s.grpcServer != nil {
		log.Println("Stopping gRPC server")
		s.grpcServer.GracefulStop()
	}
	if s.lis != nil {
		_ = s.lis.Close()
	}
}
