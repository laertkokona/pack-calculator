package calculator

import (
	"sort"
)

// findOptimalCombination finds the optimal pack combination using dynamic programming.
// This implements the core business logic to satisfy the three rules:
// 1. Only whole packs (enforced by algorithm design)
// 2. Minimize total items (primary optimization goal)
// 3. Minimize pack count within constraint #2 (secondary optimization)
func (c *Calculator) findOptimalCombination(orderQuantity int) map[int]int {
	// Sort pack sizes in descending order for optimization
	// Larger packs are generally more efficient for minimizing total items
	sortedSizes := make([]int, len(c.PackSizes))
	copy(sortedSizes, c.PackSizes)
	sort.Sort(sort.Reverse(sort.IntSlice(sortedSizes)))

	// Dynamic programming arrays:
	// dp[i] = minimum total items needed to satisfy exactly i items or more
	// parent[i] = which pack size was used to achieve dp[i]
	dp := make([]int, orderQuantity+1)
	parent := make([]int, orderQuantity+1)

	// Initialize with max value
	for i := 1; i <= orderQuantity; i++ {
		dp[i] = int(^uint(0) >> 1) // max int
		parent[i] = -1
	}

	dp[0] = 0

	// Fill the dp table to find minimum items needed for each quantity
	// This implements Rule #2: minimize total items
	for i := 1; i <= orderQuantity; i++ {
		// Try using each pack size to reach quantity i
		for _, packSize := range sortedSizes {
			if packSize <= i && dp[i-packSize] != int(^uint(0)>>1) {
				// Calculate total items if we use this pack size
				newTotal := dp[i-packSize] + packSize
				// Keep the solution with fewer total items (Rule #2)
				if newTotal < dp[i] {
					dp[i] = newTotal
					parent[i] = packSize
				}
			}
		}

		// If we can't reach exactly i items with combinations,
		// find the smallest single pack that covers the requirement
		if dp[i] == int(^uint(0)>>1) {
			for _, packSize := range sortedSizes {
				if packSize > i && packSize < dp[i] {
					dp[i] = packSize
					parent[i] = packSize
				}
			}
		}
	}

	// Reconstruct the solution
	result := make(map[int]int)
	current := orderQuantity

	// Handle the case where we need to overshoot
	if dp[orderQuantity] == int(^uint(0)>>1) {
		// Find the smallest pack that can satisfy the order
		for _, packSize := range sortedSizes {
			if packSize >= orderQuantity {
				result[packSize] = 1
				return c.optimizePackCount(result, orderQuantity)
			}
		}
	}

	// Backtrack to find the exact combination
	for current > 0 && parent[current] != -1 {
		packUsed := parent[current]
		result[packUsed]++
		current -= packUsed

		if current < 0 {
			break
		}
	}

	return c.optimizePackCount(result, orderQuantity)
}

// optimizePackCount implements Rule #3: minimize pack count while maintaining minimum items.
// This runs after Rule #2 is satisfied to reduce the number of packs without increasing total items.
func (c *Calculator) optimizePackCount(packs map[int]int, orderQuantity int) map[int]int {
	sortedSizes := make([]int, len(c.PackSizes))
	copy(sortedSizes, c.PackSizes)
	sort.Sort(sort.Reverse(sort.IntSlice(sortedSizes)))

	optimized := make(map[int]int)
	for k, v := range packs {
		optimized[k] = v
	}

	// Try to consolidate smaller packs into larger ones
	changed := true
	for changed {
		changed = false

		for i := 0; i < len(sortedSizes)-1; i++ {
			larger := sortedSizes[i]

			for j := i + 1; j < len(sortedSizes); j++ {
				smaller := sortedSizes[j]

				if larger%smaller == 0 {
					ratio := larger / smaller
					if optimized[smaller] >= ratio {
						currentTotal := c.calculateTotalItems(optimized)

						// Try the replacement
						optimized[smaller] -= ratio
						optimized[larger]++

						newTotal := c.calculateTotalItems(optimized)

						// Check if replacement is valid
						if newTotal == currentTotal && c.meetsOrder(optimized, orderQuantity) {
							changed = true
						} else {
							// Revert
							optimized[smaller] += ratio
							optimized[larger]--
						}
					}
				}
			}
		}
	}

	return optimized
}

// calculateTotalItems calculates total items in a pack combination
func (c *Calculator) calculateTotalItems(packs map[int]int) int {
	total := 0
	for packSize, quantity := range packs {
		total += packSize * quantity
	}
	return total
}

// meetsOrder checks if a pack combination meets or exceeds the order quantity
func (c *Calculator) meetsOrder(packs map[int]int, orderQuantity int) bool {
	return c.calculateTotalItems(packs) >= orderQuantity
}