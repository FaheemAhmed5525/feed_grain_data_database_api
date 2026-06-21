CREATE TABLE feed_grains (
    id BIGSERIAL PRIMARY KEY,

    table_group TEXT NOT NULL,
    table_name TEXT NOT NULL,

    commodity_group TEXT NOT NULL,
    commodity TEXT NOT NULL,

    attribute TEXT NOT NULL,
    geography TEXT NOT NULL,

    year INTEGER NOT NULL,

    frequency TEXT NOT NULL,
    time_period TEXT NOT NULL,

    unit TEXT NOT NULL,

    amount DOUBLE PRECISION NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);