package trips

import (
	"encoding/json"
	"net/http"
	"time"
)

type Handler struct {
	repository *Repository
}

func NewHandler(repository *Repository) *Handler {
	return &Handler{
		repository: repository,
	}
}

type createTripRequest struct {
	FishingSpotID int64      `json:"fishing_spot_id"`
	StartedAt     time.Time  `json:"started_at"`
	EndedAt       *time.Time `json:"ended_at,omitempty"`
	Notes         *string    `json:"notes,omitempty"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var request createTripRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	trip := Trip{
		FishingSpotID: request.FishingSpotID,
		StartedAt:     request.StartedAt,
		EndedAt:       request.EndedAt,
		Notes:         request.Notes,
	}

	trip, err := h.repository.Create(r.Context(), trip)
	if err != nil {
		http.Error(w, "failed to create trip", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(trip)
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	trips, err := h.repository.GetAll(r.Context())
	if err != nil {
		http.Error(w, "failed to retrieve trips", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(trips)
}
