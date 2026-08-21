package catches

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type Catch struct {
	ID       int64     `json:"id"`
	TripID   int64     `json:"trip_id"`
	CaughtAt time.Time `json:"caught_at"`
	Species  string    `json:"species"`
	LengthCM *float64  `json:"length_cm,omitempty"`
	WeightKG *float64  `json:"weight_kg,omitempty"`
	Lure     *string   `json:"lure,omitempty"`
	Notes    *string   `json:"notes,omitempty"`
}

type Repository struct {
	db *pgx.Conn
}

func NewRepository(db *pgx.Conn) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, catch Catch) (Catch, error) {
	err := r.db.QueryRow(
		ctx,
		`
		INSERT INTO catches (
			trip_id,
			caught_at,
			species,
			length_cm,
			weight_kg,
			lure,
			notes
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
		`,
		catch.TripID,
		catch.CaughtAt,
		catch.Species,
		catch.LengthCM,
		catch.WeightKG,
		catch.Lure,
		catch.Notes,
	).Scan(&catch.ID)

	return catch, err
}

func (r *Repository) GetByTripID(
	ctx context.Context,
	tripID int64,
) ([]Catch, error) {
	rows, err := r.db.Query(
		ctx,
		`
		SELECT
			id,
			trip_id,
			caught_at,
			species,
			length_cm,
			weight_kg,
			lure,
			notes
		FROM catches
		WHERE trip_id = $1
		ORDER BY caught_at
		`,
		tripID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var catches []Catch

	for rows.Next() {
		var catch Catch

		if err := rows.Scan(
			&catch.ID,
			&catch.TripID,
			&catch.CaughtAt,
			&catch.Species,
			&catch.LengthCM,
			&catch.WeightKG,
			&catch.Lure,
			&catch.Notes,
		); err != nil {
			return nil, err
		}

		catches = append(catches, catch)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return catches, nil
}
