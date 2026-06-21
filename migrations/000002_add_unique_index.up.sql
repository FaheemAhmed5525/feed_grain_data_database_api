CREATE UNIQUE INDEX idx_feed_grains_unique
ON feed_grains (
    commodity,
    attribute,
    geography,
    year,
    frequency,
    time_period,
    unit
);