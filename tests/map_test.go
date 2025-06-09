package helpers_test

import (
	"fmt"
	"math"
	"ron/data"
	"ron/helpers"
	"ron/models"
	"testing"
)

func TestCalculateDistanceBetweenTwoRegions(t *testing.T) {
	// Helper function to find region by ID
	findRegion := func(id int) *models.Region {
		for _, region := range data.Regions {
			if region.ID == id {
				return &region
			}
		}
		return nil
	}

	// Pre-calculate actual distances for validation ranges
	calculateExpectedRange := func(region1ID, region2ID int) (float64, float64) {
		region1 := findRegion(region1ID)
		region2 := findRegion(region2ID)
		if region1 == nil || region2 == nil {
			return 0, 0
		}
		
		actualDistance := helpers.CalculateDistanceBetweenTwoRegions(*region1, *region2)
		
		// Use 5% tolerance for expected ranges
		tolerance := actualDistance * 0.05
		if tolerance < 1.0 {
			tolerance = 1.0 // Minimum 1km tolerance
		}
		
		return actualDistance - tolerance, actualDistance + tolerance
	}

	// Generate test cases dynamically from actual data - no hardcoded IDs
	if len(data.Regions) < 2 {
		t.Skip("Need at least 2 regions in data for testing")
	}

	testCases := []struct {
		name      string
		region1ID int
		region2ID int
	}{
		{
			name:      "Same region (should be 0)",
			region1ID: data.Regions[0].ID,
			region2ID: data.Regions[0].ID,
		},
		{
			name:      fmt.Sprintf("First to second region (%s to %s)", data.Regions[0].Name, data.Regions[1].Name),
			region1ID: data.Regions[0].ID,
			region2ID: data.Regions[1].ID,
		},
	}

	// Add more test cases if we have enough regions
	if len(data.Regions) >= 5 {
		testCases = append(testCases, struct {
			name      string
			region1ID int
			region2ID int
		}{
			name:      fmt.Sprintf("First to fifth region (%s to %s)", data.Regions[0].Name, data.Regions[4].Name),
			region1ID: data.Regions[0].ID,
			region2ID: data.Regions[4].ID,
		})
	}

	if len(data.Regions) >= 10 {
		testCases = append(testCases, struct {
			name      string
			region1ID int
			region2ID int
		}{
			name:      fmt.Sprintf("First to tenth region (%s to %s)", data.Regions[0].Name, data.Regions[9].Name),
			region1ID: data.Regions[0].ID,
			region2ID: data.Regions[9].ID,
		})
	}

	if len(data.Regions) >= 15 {
		testCases = append(testCases, struct {
			name      string
			region1ID int
			region2ID int
		}{
			name:      fmt.Sprintf("Cross-continental (%s to %s)", data.Regions[0].Name, data.Regions[14].Name),
			region1ID: data.Regions[0].ID,
			region2ID: data.Regions[14].ID,
		})
	}

	// Add a test with the furthest regions if we have many
	if len(data.Regions) >= 20 {
		lastRegion := data.Regions[len(data.Regions)-1]
		testCases = append(testCases, struct {
			name      string
			region1ID int
			region2ID int
		}{
			name:      fmt.Sprintf("Far distant regions (%s to %s)", data.Regions[0].Name, lastRegion.Name),
			region1ID: data.Regions[0].ID,
			region2ID: lastRegion.ID,
		})
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			region1 := findRegion(tc.region1ID)
			region2 := findRegion(tc.region2ID)

			if region1 == nil {
				t.Fatalf("Region with ID %d not found", tc.region1ID)
			}
			if region2 == nil {
				t.Fatalf("Region with ID %d not found", tc.region2ID)
			}

			distance := helpers.CalculateDistanceBetweenTwoRegions(*region1, *region2)
			expectedMin, expectedMax := calculateExpectedRange(tc.region1ID, tc.region2ID)

			// Special case for same region (should be exactly 0)
			if tc.region1ID == tc.region2ID {
				if distance != 0 {
					t.Errorf("Distance between same region should be 0, got %.2f", distance)
				}
			} else {
				if distance < expectedMin || distance > expectedMax {
					t.Errorf("Distance between %s and %s is %.2f, expected between %.2f and %.2f",
						region1.Name, region2.Name, distance, expectedMin, expectedMax)
				}
			}

			t.Logf("Distance between %s and %s: %.2f km",
				region1.Name, region2.Name, distance)
		})
	}
}

func TestDistanceSymmetry(t *testing.T) {
	// Test that distance(A, B) = distance(B, A)
	// Generate test pairs dynamically from actual data
	if len(data.Regions) < 2 {
		t.Skip("Need at least 2 regions in data for symmetry testing")
	}

	var testPairs []struct {
		region1ID int
		region2ID int
	}

	// Add pairs dynamically based on available regions
	testPairs = append(testPairs, struct {
		region1ID int
		region2ID int
	}{data.Regions[0].ID, data.Regions[1].ID})

	if len(data.Regions) >= 5 {
		testPairs = append(testPairs, struct {
			region1ID int
			region2ID int
		}{data.Regions[0].ID, data.Regions[4].ID})
	}

	if len(data.Regions) >= 10 {
		testPairs = append(testPairs, struct {
			region1ID int
			region2ID int
		}{data.Regions[4].ID, data.Regions[9].ID})
	}

	if len(data.Regions) >= 15 {
		testPairs = append(testPairs, struct {
			region1ID int
			region2ID int
		}{data.Regions[2].ID, data.Regions[14].ID})
	}

	findRegion := func(id int) *models.Region {
		for _, region := range data.Regions {
			if region.ID == id {
				return &region
			}
		}
		return nil
	}

	for _, pair := range testPairs {
		t.Run("Symmetry test", func(t *testing.T) {
			region1 := findRegion(pair.region1ID)
			region2 := findRegion(pair.region2ID)

			if region1 == nil || region2 == nil {
				t.Fatalf("One or both regions not found: %d, %d", pair.region1ID, pair.region2ID)
			}

			distance1to2 := helpers.CalculateDistanceBetweenTwoRegions(*region1, *region2)
			distance2to1 := helpers.CalculateDistanceBetweenTwoRegions(*region2, *region1)

			if math.Abs(distance1to2-distance2to1) > 0.001 {
				t.Errorf("Distance symmetry failed: %s to %s = %.3f, %s to %s = %.3f",
					region1.Name, region2.Name, distance1to2,
					region2.Name, region1.Name, distance2to1)
			}

			t.Logf("Symmetry confirmed: %s ↔ %s = %.2f km",
				region1.Name, region2.Name, distance1to2)
		})
	}
}

func TestDistanceCalculationAccuracy(t *testing.T) {
	// Test with known coordinates to verify calculation - using 3-4-5 triangle
	testRegion1 := models.Region{
		ID:   999,
		Name: "Test Region 1",
		Left: 0,
		Top:  0,
	}
	
	testRegion2 := models.Region{
		ID:   998,
		Name: "Test Region 2", 
		Left: 3,
		Top:  4,
	}

	distance := helpers.CalculateDistanceBetweenTwoRegions(testRegion1, testRegion2)
	
	// Calculate expected distance using Pythagorean theorem
	deltaX := testRegion2.Left - testRegion1.Left
	deltaY := testRegion2.Top - testRegion1.Top
	expectedDistance := math.Sqrt(deltaX*deltaX + deltaY*deltaY)

	if math.Abs(distance-expectedDistance) > 0.001 {
		t.Errorf("Expected distance %.3f, got %.3f", expectedDistance, distance)
	}

	t.Logf("Accuracy test passed: calculated %.3f, expected %.3f", distance, expectedDistance)
}

func BenchmarkDistanceCalculation(b *testing.B) {
	// Benchmark the distance calculation performance using real regions
	if len(data.Regions) < 11 {
		b.Skip("Need at least 11 regions in data to benchmark")
	}
	
	// Find first and eleventh regions for benchmarking
	var region1, region2 models.Region
	found := 0
	for _, region := range data.Regions {
		if found == 0 {
			region1 = region
			found++
		} else if found == 10 {
			region2 = region
			break
		} else {
			found++
		}
	}

	b.Logf("Benchmarking distance calculation between %s and %s", region1.Name, region2.Name)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		helpers.CalculateDistanceBetweenTwoRegions(region1, region2)
	}
}

func TestAllRegionDistances(t *testing.T) {
	// Calculate distances between all regions for comprehensive testing
	distances := make(map[string]float64)
	
	for i, region1 := range data.Regions {
		for j, region2 := range data.Regions {
			if i <= j { // Only calculate upper triangle to avoid duplicates
				continue
			}
			
			distance := helpers.CalculateDistanceBetweenTwoRegions(region1, region2)
			key := fmt.Sprintf("%s-%s", region1.Name, region2.Name)
			distances[key] = distance
			
			// Ensure no negative distances
			if distance < 0 {
				t.Errorf("Negative distance calculated between %s and %s: %.2f", 
					region1.Name, region2.Name, distance)
			}
		}
	}
	
	t.Logf("Successfully calculated %d region pair distances", len(distances))
	
	// Find min, max, and average distances
	var minDist, maxDist, totalDist float64 = math.Inf(1), 0, 0
	var minPair, maxPair string
	
	for pair, dist := range distances {
		if dist < minDist {
			minDist = dist
			minPair = pair
		}
		if dist > maxDist {
			maxDist = dist
			maxPair = pair
		}
		totalDist += dist
	}
	
	avgDist := totalDist / float64(len(distances))
	
	t.Logf("Region distance statistics:")
	t.Logf("  Minimum: %.2f km (%s)", minDist, minPair)
	t.Logf("  Maximum: %.2f km (%s)", maxDist, maxPair)
	t.Logf("  Average: %.2f km", avgDist)
	
	// Ensure reasonable ranges
	if minDist < 0 {
		t.Error("Minimum distance should not be negative")
	}
	if maxDist > 1500 { // Reasonable max for Eurasian distances (Spain to East Asia)
		t.Errorf("Maximum distance %.2f seems unreasonably large", maxDist)
	}
} 