package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"verify/inits"
	"verify/internal/server"
	"verify/internal/svc"
	"verify/verify"

	"google.golang.org/grpc"
)

var (
	port = flag.Int("port", 8080, "The server port")
)

func main() {
	inits.Init()
	flag.Parse()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	verify.RegisterVerifyServer(s, server.NewVerifyServer(svc.NewServiceContext()))
	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
