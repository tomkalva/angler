package fishingspots

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	repository *Repository
}

func NewHandler(repository *Repository) *Handler {
	return &Handler{
		repository: repository,
	}
}

type createFishingSpotRequest struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var request createFishingSpotRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	spot := FishingSpot{
		Name:      request.Name,
		Latitude:  request.Latitude,
		Longitude: request.Longitude,
	}

	spot, err := h.repository.Create(r.Context(), spot)
	if err != nil {
		http.Error(w, "failed to create fishing spot", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(spot)
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	spots, err := h.repository.GetAll(r.Context())
	if err != nil {
		http.Error(w, "failed to retrieve fishing spots", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(spots)
}
