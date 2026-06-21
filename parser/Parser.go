package parser

import "csv_database_api/models"

type Parser interface {
	Parse(data []string) (models.FeedGrain, error)
	Setup(headers []string)
}
