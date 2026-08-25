package main

import (
	"log"
	"net"
	"os"

	pb "github.com/viktor-ok/crud_grpc/gen/todo/v1"
	"google.golang.org/grpc"
)

func main() {
	// tomamos el primer argumento como IP addr
	args := os.Args[1:]
	if len(args) == 0 {
		log.Fatalln("usage: server [IP_ADDR]")
	}

	// optenemos la dirección IP para el servidor
	addr := args[0]

	// escucha llamadas entrantes en la dirección IP local
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen network: %v\n", err)
	}
	defer func(lis net.Listener) {
		if err := lis.Close(); err != nil {
			log.Fatalf("unexpected error: %v", err)
		}
	}(lis)

	// slice de opciones de servidor
	var opts []grpc.ServerOption
	// creamos un servidor grpc
	s := grpc.NewServer(opts...)

	// vincula el servidor gRPC (s) con la instancia de servidor creada.
	// registarmos la implementacion de nuestro server
	pb.RegisterTodoServiceServer(s, &server{db: newDB()})

	// lista de endpoints
	//..

	log.Printf("listening server at %s\n", addr)

	// cerramos la conexión de NewServer al final
	defer s.GracefulStop()

	// aceptamos conexiones entrantes (requests)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v\n", err)
	}

	// test:
	// go run server/main.go 0.0.0.0:50051
}
