package main

import (
	"log"
	"os"

	dapr "github.com/dapr/go-sdk/client"
	daprd "github.com/dapr/go-sdk/service/grpc"
	"github.com/xiaoyi-claude/eiker-company-update/handler"
)

func main() {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "50010"
	}

	daprClient, err := dapr.NewClient()
	if err != nil {
		log.Printf("warning: failed to create Dapr client, persistence will be disabled: %v", err)
		daprClient = nil
	}
	if daprClient != nil {
		defer daprClient.Close()
	}

	s, err := daprd.NewService(":" + port)
	if err != nil {
		log.Fatalf("failed to create Dapr gRPC service on port %s: %v", port, err)
	}

	h := handler.New(daprClient)

	if err := s.AddServiceInvocationHandler("create-task", h.CreateTask); err != nil {
		log.Fatalf("failed to register create-task handler: %v", err)
	}
	if err := s.AddServiceInvocationHandler("query-task", h.QueryTask); err != nil {
		log.Fatalf("failed to register query-task handler: %v", err)
	}

	log.Printf("eiker-company-update listening on :%s (Dapr gRPC)", port)
	if err := s.Start(); err != nil {
		log.Fatalf("service stopped with error: %v", err)
	}
}
