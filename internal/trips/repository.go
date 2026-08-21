package trips

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type Trip struct {
	ID            int64      `json:"id"`
	FishingSpotID int64      `json:"fishing_spot_id"`
	StartedAt     time.Time  `json:"started_at"`
	EndedAt       *time.Time `json:"ended_at,omitempty"`
	Notes         *string    `json:"notes,omitempty"`
}

type Repository struct {
	db *pgx.Conn
}

func NewRepository(db *pgx.Conn) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, trip Trip) (Trip, error) {
	err := r.db.QueryRow(
		ctx,
		`
		INSERT INTO trips (
			fishing_spot_id,
			started_at,
			ended_at,
			notes
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id
		`,
		trip.FishingSpotID,
		trip.StartedAt,
		trip.EndedAt,
		trip.Notes,
	).Scan(&trip.ID)

	return trip, err
}

func (r *Repository) GetAll(ctx context.Context) ([]Trip, error) {
	rows, err := r.db.Query(
		ctx,
		`
		SELECT
			id,
			fishing_spot_id,
			started_at,
			ended_at,
			notes
		FROM trips
		ORDER BY started_at DESC
		`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trips []Trip

	for rows.Next() {
		var trip Trip

		if err := rows.Scan(
			&trip.ID,
			&trip.FishingSpotID,
			&trip.StartedAt,
			&trip.EndedAt,
			&trip.Notes,
		); err != nil {
			return nil, err
		}

		trips = append(trips, trip)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return trips, nil
}
