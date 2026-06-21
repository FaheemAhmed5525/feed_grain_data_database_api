package services

import (
	"context"
	"csv_database_api/models"
	"csv_database_api/parser"
	"csv_database_api/reader"
	"csv_database_api/repository"
	"io"
)

type ImportService struct {
	repository repository.FeedGrainRepository
	batchSize  int
}

func NewImportService(
	repo repository.FeedGrainRepository,
	batchSize int,
) *ImportService {
	return &ImportService{
		repository: repo,
		batchSize:  batchSize,
	}
}

func (s *ImportService) Import(
	ctx context.Context,
	reader reader.CSVReader,
	parser parser.Parser,
) error {

	headers, err := reader.ReadBatch(1)
	if err != nil {
		return err
	}

	print("Header Record: ", headers[0])

	parser.Setup(headers[0])

	for {
		print("Reading next batch of size: ", s.batchSize)
		records, err := reader.ReadBatch(s.batchSize)
		if err != nil && err != io.EOF {
			return err
		}

		if len(records) == 0 {
			break
		}

		grains := make([]models.FeedGrain, 0, len(records))

		for _, row := range records {
			grain, err := parser.Parse(row)
			if err != nil {
				return err
			}
			grains = append(grains, grain)
		}

		if err := s.repository.InsertBatch(ctx, grains); err != nil {
			continue
		}

		if err == io.EOF {
			break
		}
	}

	print("Import completed successfully")
	return nil
}
