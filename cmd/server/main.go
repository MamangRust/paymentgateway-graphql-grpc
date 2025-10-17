package main

import "github.com/MamangRust/paymentgateway-graphql-grpc/internal/apps"

func main() {
	server, err := apps.NewServer()

	if err != nil {
		panic(err)
	}

	server.Run()
}
