package main

import (
	"context"
	"fmt"
	"log"

	"github.com/anatolijostaninmailru-dot/order-service/internal/app/config"
	rhealth "github.com/anatolijostaninmailru-dot/order-service/internal/app/handler/http/health"
	rprocessor "github.com/anatolijostaninmailru-dot/order-service/internal/app/processor/http"
	rpostgres "github.com/anatolijostaninmailru-dot/order-service/internal/app/repository/conn/postgres"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	config.Load()
	cfg := config.Root

	client, err := rpostgres.NewClient(context.Background(), cfg.Repository.Postgres)
	if err != nil {
		return fmt.Errorf("failed to connect to postgres: %w", err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			log.Printf("Failed to close database connection: %v", err)
		}
	}()

	log.Printf("Connected to database: %s", cfg.Repository.Postgres.Name)

	health := rhealth.NewHandler()
	server := rprocessor.NewHTTP(health, cfg.Processor.WebServer)

	return server.Serve()
}
