CREATE TABLE fishing_spots (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE trips (
    id BIGSERIAL PRIMARY KEY,
    fishing_spot_id BIGINT NOT NULL REFERENCES fishing_spots(id),
    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE catches (
    id BIGSERIAL PRIMARY KEY,
    trip_id BIGINT NOT NULL REFERENCES trips(id),
    caught_at TIMESTAMPTZ NOT NULL,
    species TEXT NOT NULL,
    length_cm DOUBLE PRECISION,
    weight_kg DOUBLE PRECISION,
    lure TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);