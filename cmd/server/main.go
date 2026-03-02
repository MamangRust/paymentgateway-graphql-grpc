package main

import "github.com/MamangRust/paymentgateway-graphql-grpc/internal/apps"

func main() {
	server, err := apps.NewServer(&apps.Config{
		ServiceName:    "server",
		ServiceVersion: "1.0.0",
		Environment:    "production",
		OtelEndpoint:   "otel-collector:4317",
	})

	if err != nil {
		panic(err)
	}

	server.Run()
}
