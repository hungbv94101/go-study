package main

import (
	"context"
	"log"
	"time"

	pb "github.com/hungbv/go-study/gRPC/hellopb"

	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial(
		"localhost:50051",
		grpc.WithInsecure(),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := pb.NewGreeterClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	resp, err := client.SayHello(ctx, &pb.HelloRequest{
		Name: "Golang",
	})
	if err != nil {
		log.Fatal(err)
	}

	resp2, err := client.GoodBye(ctx, &pb.GoodByeRequest{
		Name:    "Golang",
		Summary: "10",
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Println(resp.Message)
	log.Println(resp2.Message + " | " + resp2.Data)
}
