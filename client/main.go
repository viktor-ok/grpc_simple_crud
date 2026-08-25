package main

import (
	"log"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// tomamos el primer argumento como IP addr
	args := os.Args[1:]
	if len(args) == 0 {
		log.Fatalln("usage: client [IP_ADDR]")
	}

	// optenermos la dirección IP para el servidor
	addr := args[0]

	// DialOption para uso genérico de transporte
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	// crea el cliente gRPC
	conn, err := grpc.NewClient(addr, opts...)
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	log.Printf("listening client at %s\n", addr)

	// cerramos la conexión al final
	defer func(c *grpc.ClientConn) {
		if err := c.Close(); err != nil {
			log.Fatalf("unexpected error: %v", err)
		}
	}(conn)

	// -----------------------------------------

	client(conn)
}
