package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"pack-calculator/internal/calculator"
	"pack-calculator/internal/models"
)

func TestCalculatePacks_POST(t *testing.T) {
	calc := calculator.New()
	handler := New(calc)

	testCases := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		checkResponse  func(t *testing.T, response *models.CalculateResponse)
	}{
		{
			name:           "Valid request",
			requestBody:    models.CalculateRequest{OrderQuantity: 250},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response *models.CalculateResponse) {
				if response.OrderQuantity != 250 {
					t.Errorf("Expected order quantity 250, got %d", response.OrderQuantity)
				}
				if response.TotalItems < 250 {
					t.Errorf("Total items should be >= 250, got %d", response.TotalItems)
				}
			},
		},
		{
			name:           "Zero quantity",
			requestBody:    models.CalculateRequest{OrderQuantity: 0},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response *models.CalculateResponse) {
				if response.TotalItems != 0 || response.TotalPacks != 0 {
					t.Errorf("Expected no items/packs for zero quantity")
				}
			},
		},
		{
			name:           "Negative quantity",
			requestBody:    models.CalculateRequest{OrderQuantity: -10},
			expectedStatus: http.StatusBadRequest,
			checkResponse:  nil,
		},
		{
			name:           "Invalid JSON",
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
			checkResponse:  nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var body []byte
			var err error

			if str, ok := tc.requestBody.(string); ok {
				body = []byte(str)
			} else {
				body, err = json.Marshal(tc.requestBody)
				if err != nil {
					t.Fatalf("Failed to marshal request body: %v", err)
				}
			}

			req := httptest.NewRequest(http.MethodPost, "/api/calculate", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			handler.CalculatePacks(w, req)

			if w.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d", tc.expectedStatus, w.Code)
			}

			if tc.checkResponse != nil && w.Code == http.StatusOK {
				var response models.CalculateResponse
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}
				tc.checkResponse(t, &response)
			}
		})
	}
}

func TestCalculatePacks_WrongMethod(t *testing.T) {
	calc := calculator.New()
	handler := New(calc)

	req := httptest.NewRequest(http.MethodGet, "/api/calculate", nil)
	w := httptest.NewRecorder()

	handler.CalculatePacks(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

func TestGetPackSizes(t *testing.T) {
	calc := calculator.New()
	handler := New(calc)

	req := httptest.NewRequest(http.MethodGet, "/api/pack-sizes", nil)
	w := httptest.NewRecorder()

	handler.GetPackSizes(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response models.PackSizesResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	expectedSizes := []int{250, 500, 1000, 2000, 5000}
	if len(response.PackSizes) != len(expectedSizes) {
		t.Errorf("Expected %d pack sizes, got %d", len(expectedSizes), len(response.PackSizes))
	}
}

func TestUpdatePackSizes(t *testing.T) {
	calc := calculator.New()
	handler := New(calc)

	testCases := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		checkResponse  func(t *testing.T, response *models.PackSizesResponse)
	}{
		{
			name:           "Valid update",
			requestBody:    models.PackSizesRequest{PackSizes: []int{100, 200, 300}},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response *models.PackSizesResponse) {
				if len(response.PackSizes) != 3 {
					t.Errorf("Expected 3 pack sizes, got %d", len(response.PackSizes))
				}
				// Should be sorted in descending order
				for i := 1; i < len(response.PackSizes); i++ {
					if response.PackSizes[i-1] < response.PackSizes[i] {
						t.Error("Pack sizes should be sorted in descending order")
					}
				}
			},
		},
		{
			name:           "Empty pack sizes",
			requestBody:    models.PackSizesRequest{PackSizes: []int{}},
			expectedStatus: http.StatusBadRequest,
			checkResponse:  nil,
		},
		{
			name:           "Invalid pack size (zero)",
			requestBody:    models.PackSizesRequest{PackSizes: []int{100, 0, 300}},
			expectedStatus: http.StatusBadRequest,
			checkResponse:  nil,
		},
		{
			name:           "Invalid pack size (negative)",
			requestBody:    models.PackSizesRequest{PackSizes: []int{100, -50, 300}},
			expectedStatus: http.StatusBadRequest,
			checkResponse:  nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(tc.requestBody)
			if err != nil {
				t.Fatalf("Failed to marshal request body: %v", err)
			}

			req := httptest.NewRequest(http.MethodPut, "/api/pack-sizes", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			handler.UpdatePackSizes(w, req)

			if w.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d", tc.expectedStatus, w.Code)
			}

			if tc.checkResponse != nil && w.Code == http.StatusOK {
				var response models.PackSizesResponse
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}
				tc.checkResponse(t, &response)
			}
		})
	}
}

func TestCalculatePacksQuery(t *testing.T) {
	calc := calculator.New()
	handler := New(calc)

	testCases := []struct {
		name           string
		queryParam     string
		expectedStatus int
		checkResponse  func(t *testing.T, response *models.CalculateResponse)
	}{
		{
			name:           "Valid quantity",
			queryParam:     "?quantity=500",
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response *models.CalculateResponse) {
				if response.OrderQuantity != 500 {
					t.Errorf("Expected order quantity 500, got %d", response.OrderQuantity)
				}
			},
		},
		{
			name:           "Zero quantity",
			queryParam:     "?quantity=0",
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response *models.CalculateResponse) {
				if response.OrderQuantity != 0 {
					t.Errorf("Expected order quantity 0, got %d", response.OrderQuantity)
				}
			},
		},
		{
			name:           "Missing quantity",
			queryParam:     "",
			expectedStatus: http.StatusBadRequest,
			checkResponse:  nil,
		},
		{
			name:           "Invalid quantity",
			queryParam:     "?quantity=abc",
			expectedStatus: http.StatusBadRequest,
			checkResponse:  nil,
		},
		{
			name:           "Negative quantity",
			queryParam:     "?quantity=-10",
			expectedStatus: http.StatusBadRequest,
			checkResponse:  nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/calculate/query"+tc.queryParam, nil)
			w := httptest.NewRecorder()

			handler.CalculatePacksQuery(w, req)

			if w.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d", tc.expectedStatus, w.Code)
			}

			if tc.checkResponse != nil && w.Code == http.StatusOK {
				var response models.CalculateResponse
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}
				tc.checkResponse(t, &response)
			}
		})
	}
}

func TestWriteError(t *testing.T) {
	calc := calculator.New()
	handler := New(calc)

	w := httptest.NewRecorder()
	handler.writeError(w, http.StatusBadRequest, "Test error message")

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var response models.ErrorResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode error response: %v", err)
	}

	if response.Error != "Bad Request" {
		t.Errorf("Expected error 'Bad Request', got '%s'", response.Error)
	}

	if response.Message != "Test error message" {
		t.Errorf("Expected message 'Test error message', got '%s'", response.Message)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
	}
}