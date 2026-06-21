package repository

import (
	"context"
	"csv_database_api/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RepositoryInterface interface {
	InsertBatch(
		ctx context.Context,
		feedGrains []models.FeedGrain,
	) error
}

type FeedGrainRepository struct {
	pool *pgxpool.Pool
}

func NewFeedGrainRepository(
	pool *pgxpool.Pool,
) *FeedGrainRepository {
	return &FeedGrainRepository{
		pool: pool,
	}
}

func (r *FeedGrainRepository) InsertBatch(
	ctx context.Context,
	feedGrains []models.FeedGrain,
) error {

	batch := &pgx.Batch{}

	for _, grain := range feedGrains {

		batch.Queue(`
			INSERT INTO feed_grains (
				table_group,
				table_name,
				commodity_group,
				commodity,
				attribute,
				geography,
				year,
				frequency,
				time_period,
				unit,
				amount
			)
			VALUES (
				$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11
			)
		`,
			grain.TableGroup,
			grain.TableName,
			grain.CommodityGroup,
			grain.Commodity,
			grain.Attribute,
			grain.Geography,
			grain.Year,
			grain.Frequency,
			grain.TimePeriod,
			grain.Unit,
			grain.Amount,
		)
	}

	results := r.pool.SendBatch(ctx, batch)

	defer results.Close()

	return results.Close()
}
