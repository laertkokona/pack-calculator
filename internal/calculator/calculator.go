package calculator

import (
	"sort"

	"pack-calculator/internal/models"
)

// Calculator handles pack size configuration and calculations
type Calculator struct {
	PackSizes []int
}

// New creates a new calculator with default pack sizes
func New() *Calculator {
	return &Calculator{
		PackSizes: []int{250, 500, 1000, 2000, 5000},
	}
}

// SetPackSizes updates the pack sizes configuration
func (c *Calculator) SetPackSizes(sizes []int) {
	c.PackSizes = make([]int, len(sizes))
	copy(c.PackSizes, sizes)
	sort.Sort(sort.Reverse(sort.IntSlice(c.PackSizes)))
}

// GetPackSizes returns the current pack sizes
func (c *Calculator) GetPackSizes() []int {
	result := make([]int, len(c.PackSizes))
	copy(result, c.PackSizes)
	return result
}

// CalculatePacks finds the optimal pack combination for a given order quantity
func (c *Calculator) CalculatePacks(orderQuantity int) models.CalculateResponse {
	if orderQuantity <= 0 {
		return models.CalculateResponse{
			OrderQuantity: orderQuantity,
			TotalItems:    0,
			TotalPacks:    0,
			Packs:         []models.PackResult{},
		}
	}

	packs := c.findOptimalCombination(orderQuantity)

	var packResults []models.PackResult
	totalItems := 0
	totalPacks := 0

	for packSize, quantity := range packs {
		if quantity > 0 {
			packResults = append(packResults, models.PackResult{
				PackSize: packSize,
				Quantity: quantity,
			})
			totalItems += packSize * quantity
			totalPacks += quantity
		}
	}

	// Sort by pack size descending for consistent output
	sort.Slice(packResults, func(i, j int) bool {
		return packResults[i].PackSize > packResults[j].PackSize
	})

	return models.CalculateResponse{
		OrderQuantity: orderQuantity,
		TotalItems:    totalItems,
		TotalPacks:    totalPacks,
		Packs:         packResults,
	}
}