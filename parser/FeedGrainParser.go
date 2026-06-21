package parser

import (
	"csv_database_api/models"
	"strconv"
)

type FeedGrainParser struct {
	columns map[string]int
}

func NewFeedGrainParser() *FeedGrainParser {
	cols := make(map[string]int)

	return &FeedGrainParser{
		columns: cols,
	}
}

func (p *FeedGrainParser) Setup(headers []string) {
	cols := make(map[string]int)

	for i, header := range headers {
		cols[header] = i
	}

	p.columns = cols
}

func (p *FeedGrainParser) Parse(row []string) (models.FeedGrain, error) {

	year, err := strconv.Atoi(row[p.columns["year"]])
	if err != nil {
		return models.FeedGrain{}, err
	}

	amount, err := strconv.ParseFloat(row[p.columns["amount"]], 64)
	if err != nil {
		return models.FeedGrain{}, err
	}

	return models.FeedGrain{
		TableGroup:     row[p.columns["table_group"]],
		TableName:      row[p.columns["table_name"]],
		CommodityGroup: row[p.columns["commodity_group"]],
		Commodity:      row[p.columns["commodity"]],
		Attribute:      row[p.columns["attribute"]],
		Geography:      row[p.columns["geography"]],
		Year:           year,
		Frequency:      row[p.columns["frequency"]],
		TimePeriod:     row[p.columns["time_period"]],
		Unit:           row[p.columns["unit"]],
		Amount:         amount,
	}, nil
}
