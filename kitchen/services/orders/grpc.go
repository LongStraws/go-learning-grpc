package main

import (
	"log"
	"net"

	handler "github.com/longstraws/go-learning-grpc/kitchen/services/orders/handler/orders"
	"github.com/longstraws/go-learning-grpc/kitchen/services/orders/service"
	"google.golang.org/grpc"
)

type gRPCServer struct {
	addr string
}

func NewGPRCServer(addr string) *gRPCServer {
	return &gRPCServer{addr: addr}
}

func (s *gRPCServer) Run() error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		log.Fatalf("failed to list: %v", err)
	}
	grpcServer := grpc.NewServer()

	// register our grpc services
	orderService := service.NewOrderService()
	handler.NewGrpcOrdersService(grpcServer, orderService)

	log.Println("Starting gRPC server on: ", s.addr)

	return grpcServer.Serve(lis)
}
