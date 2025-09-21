package models

// PackResult represents the result of pack calculation
type PackResult struct {
	PackSize int `json:"pack_size"`
	Quantity int `json:"quantity"`
}

// CalculateRequest represents a request to calculate packs
type CalculateRequest struct {
	OrderQuantity int `json:"order_quantity"`
}

// CalculateResponse represents the response from pack calculation
type CalculateResponse struct {
	OrderQuantity int          `json:"order_quantity"`
	TotalItems    int          `json:"total_items"`
	TotalPacks    int          `json:"total_packs"`
	Packs         []PackResult `json:"packs"`
}

// PackSizesRequest represents a request to update pack sizes
type PackSizesRequest struct {
	PackSizes []int `json:"pack_sizes"`
}

// PackSizesResponse represents the current pack sizes configuration
type PackSizesResponse struct {
	PackSizes []int `json:"pack_sizes"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}