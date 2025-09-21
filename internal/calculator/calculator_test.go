package calculator

import (
	"reflect"
	"testing"

	"pack-calculator/internal/models"
)

func TestNew(t *testing.T) {
	calc := New()
	if calc == nil {
		t.Fatal("Expected calculator to be created, got nil")
	}

	expected := []int{250, 500, 1000, 2000, 5000}
	if !reflect.DeepEqual(calc.PackSizes, expected) {
		t.Errorf("Expected default pack sizes %v, got %v", expected, calc.PackSizes)
	}
}

func TestSetPackSizes(t *testing.T) {
	calc := New()
	newSizes := []int{100, 300, 600}
	calc.SetPackSizes(newSizes)

	// Should be sorted in descending order
	expected := []int{600, 300, 100}
	if !reflect.DeepEqual(calc.PackSizes, expected) {
		t.Errorf("Expected pack sizes %v, got %v", expected, calc.PackSizes)
	}
}

func TestGetPackSizes(t *testing.T) {
	calc := New()
	sizes := calc.GetPackSizes()

	// Should return a copy, not the original slice
	sizes[0] = 999
	if calc.PackSizes[0] == 999 {
		t.Error("GetPackSizes should return a copy, not the original slice")
	}
}

func TestCalculatePacks_ZeroQuantity(t *testing.T) {
	calc := New()
	result := calc.CalculatePacks(0)

	expected := models.CalculateResponse{
		OrderQuantity: 0,
		TotalItems:    0,
		TotalPacks:    0,
		Packs:         []models.PackResult{},
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Expected %+v, got %+v", expected, result)
	}
}

func TestCalculatePacks_NegativeQuantity(t *testing.T) {
	calc := New()
	result := calc.CalculatePacks(-10)

	expected := models.CalculateResponse{
		OrderQuantity: -10,
		TotalItems:    0,
		TotalPacks:    0,
		Packs:         []models.PackResult{},
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Expected %+v, got %+v", expected, result)
	}
}

func TestCalculatePacks_ExampleCases(t *testing.T) {
	calc := New()

	testCases := []struct {
		name          string
		quantity      int
		expectedPacks map[int]int // pack_size -> quantity
		expectedTotal int
	}{
		{
			name:     "1 item",
			quantity: 1,
			expectedPacks: map[int]int{
				250: 1,
			},
			expectedTotal: 250,
		},
		{
			name:     "250 items",
			quantity: 250,
			expectedPacks: map[int]int{
				250: 1,
			},
			expectedTotal: 250,
		},
		{
			name:     "251 items",
			quantity: 251,
			expectedPacks: map[int]int{
				500: 1,
			},
			expectedTotal: 500,
		},
		{
			name:     "501 items",
			quantity: 501,
			expectedPacks: map[int]int{
				500: 1,
				250: 1,
			},
			expectedTotal: 750,
		},
		{
			name:     "12001 items",
			quantity: 12001,
			expectedPacks: map[int]int{
				5000: 2,
				2000: 1,
				250:  1,
			},
			expectedTotal: 12250,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := calc.CalculatePacks(tc.quantity)

			if result.OrderQuantity != tc.quantity {
				t.Errorf("Expected order quantity %d, got %d", tc.quantity, result.OrderQuantity)
			}

			if result.TotalItems != tc.expectedTotal {
				t.Errorf("Expected total items %d, got %d", tc.expectedTotal, result.TotalItems)
			}

			// Convert result to map for easier comparison
			resultMap := make(map[int]int)
			totalPacks := 0
			for _, pack := range result.Packs {
				resultMap[pack.PackSize] = pack.Quantity
				totalPacks += pack.Quantity
			}

			if !reflect.DeepEqual(resultMap, tc.expectedPacks) {
				t.Errorf("Expected packs %v, got %v", tc.expectedPacks, resultMap)
			}

			if result.TotalPacks != totalPacks {
				t.Errorf("TotalPacks field (%d) doesn't match sum of pack quantities (%d)", result.TotalPacks, totalPacks)
			}

			// Verify result is sorted by pack size descending
			for i := 1; i < len(result.Packs); i++ {
				if result.Packs[i-1].PackSize < result.Packs[i].PackSize {
					t.Error("Result packs should be sorted by pack size in descending order")
				}
			}
		})
	}
}

func TestCalculatePacks_EdgeCase(t *testing.T) {
	// Test the specific edge case mentioned in requirements
	calc := New()
	calc.SetPackSizes([]int{23, 31, 53})

	result := calc.CalculatePacks(500000)

	// Expected: {23: 2, 31: 7, 53: 9429}
	expectedPacks := map[int]int{
		23: 2,
		31: 7,
		53: 9429,
	}

	// Convert result to map
	resultMap := make(map[int]int)
	for _, pack := range result.Packs {
		resultMap[pack.PackSize] = pack.Quantity
	}

	if !reflect.DeepEqual(resultMap, expectedPacks) {
		t.Errorf("Edge case failed. Expected %v, got %v", expectedPacks, resultMap)
	}

	// Verify total items
	expectedTotal := 23*2 + 31*7 + 53*9429
	if result.TotalItems != expectedTotal {
		t.Errorf("Expected total items %d, got %d", expectedTotal, result.TotalItems)
	}

	// Verify minimum items rule (total >= order quantity)
	if result.TotalItems < 500000 {
		t.Errorf("Total items (%d) should be >= order quantity (%d)", result.TotalItems, 500000)
	}
}

func TestCalculatePacks_MinimumItemsRule(t *testing.T) {
	calc := New()

	testCases := []struct {
		name     string
		quantity int
	}{
		{"Small order", 100},
		{"Medium order", 1500},
		{"Large order", 10000},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := calc.CalculatePacks(tc.quantity)

			// Rule 2: Send least amount of items to fulfill order
			if result.TotalItems < tc.quantity {
				t.Errorf("Total items (%d) should be >= order quantity (%d)", result.TotalItems, tc.quantity)
			}

			// Verify we can't do better with fewer items
			// This is a complex test, but we can at least verify basic requirements
			if result.TotalItems > 0 && len(result.Packs) == 0 {
				t.Error("If total items > 0, should have at least one pack")
			}
		})
	}
}

func TestCalculatePacks_CustomPackSizes(t *testing.T) {
	calc := New()
	calc.SetPackSizes([]int{10, 25, 50})

	testCases := []struct {
		name     string
		quantity int
		verify   func(t *testing.T, result models.CalculateResponse)
	}{
		{
			name:     "Exact match",
			quantity: 50,
			verify: func(t *testing.T, result models.CalculateResponse) {
				if result.TotalItems != 50 || result.TotalPacks != 1 {
					t.Errorf("Expected 1 pack of 50, got %d items in %d packs", result.TotalItems, result.TotalPacks)
				}
			},
		},
		{
			name:     "Multiple packs needed",
			quantity: 85,
			verify: func(t *testing.T, result models.CalculateResponse) {
				if result.TotalItems < 85 {
					t.Errorf("Total items (%d) should be >= order quantity (85)", result.TotalItems)
				}
				// Should be able to satisfy with 2x50 = 100 (not 85 exactly, but minimum overshoot)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := calc.CalculatePacks(tc.quantity)
			tc.verify(t, result)
		})
	}
}

func TestCalculateTotalItems(t *testing.T) {
	calc := New()

	packs := map[int]int{
		250:  2,
		500:  1,
		1000: 3,
	}

	expected := 250*2 + 500*1 + 1000*3
	result := calc.calculateTotalItems(packs)

	if result != expected {
		t.Errorf("Expected total items %d, got %d", expected, result)
	}
}

func TestMeetsOrder(t *testing.T) {
	calc := New()

	testCases := []struct {
		name         string
		packs        map[int]int
		orderQty     int
		shouldMeet   bool
	}{
		{
			name:       "Meets exactly",
			packs:      map[int]int{250: 2, 500: 1},
			orderQty:   1000,
			shouldMeet: true,
		},
		{
			name:       "Exceeds order",
			packs:      map[int]int{250: 2, 500: 1},
			orderQty:   900,
			shouldMeet: true,
		},
		{
			name:       "Falls short",
			packs:      map[int]int{250: 2},
			orderQty:   600,
			shouldMeet: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := calc.meetsOrder(tc.packs, tc.orderQty)
			if result != tc.shouldMeet {
				t.Errorf("Expected meetsOrder to return %v, got %v", tc.shouldMeet, result)
			}
		})
	}
}

// Benchmark tests
func BenchmarkCalculatePacks_Small(b *testing.B) {
	calc := New()
	for i := 0; i < b.N; i++ {
		calc.CalculatePacks(1000)
	}
}

func BenchmarkCalculatePacks_Large(b *testing.B) {
	calc := New()
	for i := 0; i < b.N; i++ {
		calc.CalculatePacks(100000)
	}
}

func TestCalculatePacks_AdditionalEdgeCases(t *testing.T) {
	testCases := []struct {
		name          string
		packSizes     []int
		orderQuantity int
		expectedMin   int // minimum total items expected
		description   string
	}{
		{
			name:          "Large packs with small order",
			packSizes:     []int{1000, 5000, 10000},
			orderQuantity: 1,
			expectedMin:   1000,
			description:   "Should use smallest available pack even if much larger than order",
		},
		{
			name:          "Prime number pack sizes",
			packSizes:     []int{7, 11, 13},
			orderQuantity: 100,
			expectedMin:   100,
			description:   "Should handle prime number pack sizes efficiently",
		},
		{
			name:          "Single pack size",
			packSizes:     []int{100},
			orderQuantity: 350,
			expectedMin:   400,
			description:   "Should handle single pack size correctly",
		},
		{
			name:          "Zero quantity",
			packSizes:     []int{250, 500},
			orderQuantity: 0,
			expectedMin:   0,
			description:   "Should handle zero quantity",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			calc := New()
			calc.SetPackSizes(tc.packSizes)
			result := calc.CalculatePacks(tc.orderQuantity)

			// Rule #1: Only whole packs
			for _, pack := range result.Packs {
				if pack.Quantity <= 0 {
					t.Errorf("Invalid pack quantity: %d", pack.Quantity)
				}
			}

			// Rule #2: Minimum total items to fulfill order
			if result.TotalItems < tc.orderQuantity {
				t.Errorf("Total items (%d) should be >= order quantity (%d)",
					result.TotalItems, tc.orderQuantity)
			}

			if result.TotalItems != tc.expectedMin {
				t.Errorf("Expected minimum items %d, got %d for %s",
					tc.expectedMin, result.TotalItems, tc.description)
			}

			// Verify calculation consistency
			calculatedTotal := 0
			calculatedPacks := 0
			for _, pack := range result.Packs {
				calculatedTotal += pack.PackSize * pack.Quantity
				calculatedPacks += pack.Quantity
			}

			if calculatedTotal != result.TotalItems {
				t.Errorf("TotalItems mismatch: reported %d, calculated %d",
					result.TotalItems, calculatedTotal)
			}

			if calculatedPacks != result.TotalPacks {
				t.Errorf("TotalPacks mismatch: reported %d, calculated %d",
					result.TotalPacks, calculatedPacks)
			}
		})
	}
}

func BenchmarkCalculatePacks_EdgeCase(b *testing.B) {
	calc := New()
	calc.SetPackSizes([]int{23, 31, 53})
	for i := 0; i < b.N; i++ {
		calc.CalculatePacks(500000)
	}
}