package fishingspots

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type FishingSpot struct {
	ID        int64
	Name      string
	Latitude  float64
	Longitude float64
}

type Repository struct {
	db *pgx.Conn
}

func NewRepository(db *pgx.Conn) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(
	ctx context.Context,
	spot FishingSpot,
) (FishingSpot, error) {
	err := r.db.QueryRow(
		ctx,
		`
		INSERT INTO fishing_spots (name, latitude, longitude)
		VALUES ($1, $2, $3)
		RETURNING id
		`,
		spot.Name,
		spot.Latitude,
		spot.Longitude,
	).Scan(&spot.ID)

	return spot, err
}

func (r *Repository) GetAll(
	ctx context.Context,
) ([]FishingSpot, error) {
	rows, err := r.db.Query(
		ctx,
		`
		SELECT id, name, latitude, longitude
		FROM fishing_spots
		ORDER BY id
		`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var spots []FishingSpot

	for rows.Next() {
		var spot FishingSpot

		if err := rows.Scan(
			&spot.ID,
			&spot.Name,
			&spot.Latitude,
			&spot.Longitude,
		); err != nil {
			return nil, err
		}

		spots = append(spots, spot)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return spots, nil
}
