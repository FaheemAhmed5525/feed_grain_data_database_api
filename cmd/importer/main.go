package main

import (
	"context"
	"csv_database_api/parser"
	"csv_database_api/reader"
	"csv_database_api/repository"
	"csv_database_api/services"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	ctx := context.Background()

	// CSV reader
	reader, err := reader.NewCSVReader("../../data/feed-grains-yearbook-all-years.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer reader.Close()

	// Parser
	parser := parser.NewFeedGrainParser()

	// Pool
	connString := "postgres://faheemahmed5525:Faheem5525@localhost:5432/feedgrains?sslmode=disable"

	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	// Repository
	repo := repository.NewFeedGrainRepository(
		pool,
	)

	// Service
	importService := services.NewImportService(
		*repo,
		1000, // batch size
	)

	err = importService.Import(
		ctx,
		*reader,
		parser,
	)

	if err != nil {
		log.Fatal(err)
	}
}
