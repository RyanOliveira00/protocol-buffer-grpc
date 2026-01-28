package main

import (
	"context"
	"log"

	pb "protocol-buffer-grpc/proto"
)

func (s *Server) SayHello(ctx context.Context, request *pb.HelloRequest) (*pb.HelloReply, error) {
	log.Printf("Great call received")

	return &pb.HelloReply{
		Message: "Hello " + request.Name,
	}, nil
}
