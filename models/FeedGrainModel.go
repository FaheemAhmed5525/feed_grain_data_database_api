package models

type FeedGrain struct {
	TableGroup     string
	TableName      string
	CommodityGroup string
	Commodity      string
	Attribute      string
	Geography      string
	Year           int
	Frequency      string
	TimePeriod     string
	Unit           string
	Amount         float64
}
