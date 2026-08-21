package catches

import (
	"encoding/json"
	"net/http"
	"strconv"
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

type createCatchRequest struct {
	CaughtAt time.Time `json:"caught_at"`
	Species  string    `json:"species"`
	LengthCM *float64  `json:"length_cm,omitempty"`
	WeightKG *float64  `json:"weight_kg,omitempty"`
	Lure     *string   `json:"lure,omitempty"`
	Notes    *string   `json:"notes,omitempty"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	tripID, err := strconv.ParseInt(r.PathValue("trip_id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid trip id", http.StatusBadRequest)
		return
	}

	var request createCatchRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	catch := Catch{
		TripID:   tripID,
		CaughtAt: request.CaughtAt,
		Species:  request.Species,
		LengthCM: request.LengthCM,
		WeightKG: request.WeightKG,
		Lure:     request.Lure,
		Notes:    request.Notes,
	}

	catch, err = h.repository.Create(r.Context(), catch)
	if err != nil {
		http.Error(w, "failed to create catch", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(catch)
}

func (h *Handler) GetByTripID(w http.ResponseWriter, r *http.Request) {
	tripID, err := strconv.ParseInt(r.PathValue("trip_id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid trip id", http.StatusBadRequest)
		return
	}

	catches, err := h.repository.GetByTripID(r.Context(), tripID)
	if err != nil {
		http.Error(w, "failed to retrieve catches", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(catches)
}
