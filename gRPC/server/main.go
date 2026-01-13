package main

import (
	"context"
	"log"
	"net"

	pb "github.com/hungbv/go-study/gRPC/hellopb"

	"google.golang.org/grpc"
)

// Implement service
type server struct {
	pb.UnimplementedGreeterServer
}

// Implement method
func (s *server) SayHello(
	ctx context.Context,
	req *pb.HelloRequest,
) (*pb.HelloResponse, error) {

	return &pb.HelloResponse{
		Message: "Hello " + req.Name,
	}, nil
}

// Implement method
func (s *server) GoodBye(
	ctx context.Context,
	req *pb.GoodByeRequest,
) (*pb.GoodByeResponse, error) {

	return &pb.GoodByeResponse{
		Message: "Goodbye " + req.Name,
		Data:    "Count :  " + req.Summary,
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterGreeterServer(grpcServer, &server{})

	log.Println("gRPC server running on :50051")
	grpcServer.Serve(lis)
}
