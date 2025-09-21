package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"pack-calculator/internal/calculator"
	"pack-calculator/internal/models"
)

// Handler contains dependencies for HTTP handlers
type Handler struct {
	calculator *calculator.Calculator
}

// New creates a new handler instance
func New(calc *calculator.Calculator) *Handler {
	return &Handler{
		calculator: calc,
	}
}

// CalculatePacks handles POST /api/calculate
func (h *Handler) CalculatePacks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req models.CalculateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON request")
		return
	}

	if req.OrderQuantity < 0 {
		h.writeError(w, http.StatusBadRequest, "Order quantity must be non-negative")
		return
	}

	result := h.calculator.CalculatePacks(req.OrderQuantity)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GetPackSizes handles GET /api/pack-sizes
func (h *Handler) GetPackSizes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	response := models.PackSizesResponse{
		PackSizes: h.calculator.GetPackSizes(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// UpdatePackSizes handles PUT /api/pack-sizes
func (h *Handler) UpdatePackSizes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		h.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req models.PackSizesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON request")
		return
	}

	if len(req.PackSizes) == 0 {
		h.writeError(w, http.StatusBadRequest, "Pack sizes cannot be empty")
		return
	}

	// Validate pack sizes
	for _, size := range req.PackSizes {
		if size <= 0 {
			h.writeError(w, http.StatusBadRequest, "Pack sizes must be positive integers")
			return
		}
	}

	h.calculator.SetPackSizes(req.PackSizes)

	response := models.PackSizesResponse{
		PackSizes: h.calculator.GetPackSizes(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// CalculatePacksQuery handles GET /api/calculate?quantity=X for URL-based queries
func (h *Handler) CalculatePacksQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	quantityStr := r.URL.Query().Get("quantity")
	if quantityStr == "" {
		h.writeError(w, http.StatusBadRequest, "quantity parameter is required")
		return
	}

	quantity, err := strconv.Atoi(quantityStr)
	if err != nil || quantity < 0 {
		h.writeError(w, http.StatusBadRequest, "quantity must be a non-negative integer")
		return
	}

	result := h.calculator.CalculatePacks(quantity)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// writeError writes an error response
func (h *Handler) writeError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResp := models.ErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
	}

	json.NewEncoder(w).Encode(errorResp)
}