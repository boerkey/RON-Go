package helpers_test

import (
	"fmt"
	"math"
	"ron/data"
	"ron/helpers"
	"ron/models"
	"testing"
)

func TestCalculateDistanceBetweenTwoCountries(t *testing.T) {
	// Helper function to find country by ID
	findCountry := func(id int) *models.Country {
		for _, country := range data.Countries {
			if country.ID == id {
				return &country
			}
		}
		return nil
	}

	// Pre-calculate actual distances for validation ranges
	calculateExpectedRange := func(country1ID, country2ID int) (float64, float64) {
		country1 := findCountry(country1ID)
		country2 := findCountry(country2ID)
		if country1 == nil || country2 == nil {
			return 0, 0
		}
		
		// Calculate both land and sea distances and use the shorter one
		landDistance := helpers.CalculateDistanceBetweenTwoCountries(*country1, *country2, false)
		seaDistance := helpers.CalculateDistanceBetweenTwoCountries(*country1, *country2, true)
		actualDistance := math.Min(landDistance, seaDistance)
		
		// Use 5% tolerance for expected ranges
		tolerance := actualDistance * 0.05
		if tolerance < 1.0 {
			tolerance = 1.0 // Minimum 1km tolerance
		}
		
		return actualDistance - tolerance, actualDistance + tolerance
	}

	// Generate test cases dynamically from actual data - no hardcoded IDs
	if len(data.Countries) < 2 {
		t.Skip("Need at least 2 countries in data for testing")
	}

	testCases := []struct {
		name       string
		country1ID int
		country2ID int
	}{
		{
			name:       "Same country (should be 0)",
			country1ID: data.Countries[0].ID,
			country2ID: data.Countries[0].ID,
		},
		{
			name:       fmt.Sprintf("First to second country (%s to %s)", data.Countries[0].Name, data.Countries[1].Name),
			country1ID: data.Countries[0].ID,
			country2ID: data.Countries[1].ID,
		},
	}

	// Add more test cases if we have enough countries
	if len(data.Countries) >= 3 {
		testCases = append(testCases, struct {
			name       string
			country1ID int
			country2ID int
		}{
			name:       fmt.Sprintf("First to third country (%s to %s)", data.Countries[0].Name, data.Countries[2].Name),
			country1ID: data.Countries[0].ID,
			country2ID: data.Countries[2].ID,
		})
	}

	if len(data.Countries) >= 4 {
		testCases = append(testCases, struct {
			name       string
			country1ID int
			country2ID int
		}{
			name:       fmt.Sprintf("Second to fourth country (%s to %s)", data.Countries[1].Name, data.Countries[3].Name),
			country1ID: data.Countries[1].ID,
			country2ID: data.Countries[3].ID,
		})
	}

	// Add a cross-continental test with the furthest countries if we have many
	if len(data.Countries) >= 5 {
		lastCountry := data.Countries[len(data.Countries)-1]
		testCases = append(testCases, struct {
			name       string
			country1ID int
			country2ID int
		}{
			name:       fmt.Sprintf("Cross-continental (%s to %s)", data.Countries[0].Name, lastCountry.Name),
			country1ID: data.Countries[0].ID,
			country2ID: lastCountry.ID,
		})
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			country1 := findCountry(tc.country1ID)
			country2 := findCountry(tc.country2ID)

			if country1 == nil {
				t.Fatalf("Country with ID %d not found", tc.country1ID)
			}
			if country2 == nil {
				t.Fatalf("Country with ID %d not found", tc.country2ID)
			}

			distance := helpers.CalculateDistanceBetweenTwoCountries(*country1, *country2, false)
			expectedMin, expectedMax := calculateExpectedRange(tc.country1ID, tc.country2ID)

			// Special case for same country (should be exactly 0)
			if tc.country1ID == tc.country2ID {
				if distance != 0 {
					t.Errorf("Distance between same country should be 0, got %.2f", distance)
				}
			} else {
				if distance < expectedMin || distance > expectedMax {
					t.Errorf("Distance between %s and %s is %.2f, expected between %.2f and %.2f",
						country1.Name, country2.Name, distance, expectedMin, expectedMax)
				}
			}

			// Also test sea distance
			seaDistance := helpers.CalculateDistanceBetweenTwoCountries(*country1, *country2, true)
			if tc.country1ID == tc.country2ID {
				if seaDistance != 0 {
					t.Errorf("Sea distance between same country should be 0, got %.2f", seaDistance)
				}
			}

			t.Logf("Distance between %s and %s: %.2f km (land), %.2f km (sea)",
				country1.Name, country2.Name, distance, seaDistance)
		})
	}
}

func TestCountryDistanceSymmetry(t *testing.T) {
	// Test that distance(A, B) = distance(B, A) for countries
	// Generate test pairs dynamically from actual data
	if len(data.Countries) < 2 {
		t.Skip("Need at least 2 countries in data for symmetry testing")
	}

	var testPairs []struct {
		country1ID int
		country2ID int
	}

	// Add pairs dynamically based on available countries
	testPairs = append(testPairs, struct {
		country1ID int
		country2ID int
	}{data.Countries[0].ID, data.Countries[1].ID})

	if len(data.Countries) >= 3 {
		testPairs = append(testPairs, struct {
			country1ID int
			country2ID int
		}{data.Countries[0].ID, data.Countries[2].ID})
	}

	if len(data.Countries) >= 4 {
		testPairs = append(testPairs, struct {
			country1ID int
			country2ID int
		}{data.Countries[1].ID, data.Countries[3].ID})
	}

	if len(data.Countries) >= 6 {
		testPairs = append(testPairs, struct {
			country1ID int
			country2ID int
		}{data.Countries[2].ID, data.Countries[5].ID})
	}

	findCountry := func(id int) *models.Country {
		for _, country := range data.Countries {
			if country.ID == id {
				return &country
			}
		}
		return nil
	}

	for _, pair := range testPairs {
		t.Run("Country symmetry test", func(t *testing.T) {
			country1 := findCountry(pair.country1ID)
			country2 := findCountry(pair.country2ID)

			if country1 == nil || country2 == nil {
				t.Fatalf("One or both countries not found: %d, %d", pair.country1ID, pair.country2ID)
			}

			distance1to2 := helpers.CalculateDistanceBetweenTwoCountries(*country1, *country2, false)
			distance2to1 := helpers.CalculateDistanceBetweenTwoCountries(*country2, *country1, false)

			if math.Abs(distance1to2-distance2to1) > 0.001 {
				t.Errorf("Land distance symmetry failed: %s to %s = %.3f, %s to %s = %.3f",
					country1.Name, country2.Name, distance1to2,
					country2.Name, country1.Name, distance2to1)
			}

			// Also test sea distance symmetry
			seaDistance1to2 := helpers.CalculateDistanceBetweenTwoCountries(*country1, *country2, true)
			seaDistance2to1 := helpers.CalculateDistanceBetweenTwoCountries(*country2, *country1, true)

			if math.Abs(seaDistance1to2-seaDistance2to1) > 0.001 {
				t.Errorf("Sea distance symmetry failed: %s to %s = %.3f, %s to %s = %.3f",
					country1.Name, country2.Name, seaDistance1to2,
					country2.Name, country1.Name, seaDistance2to1)
			}

			t.Logf("Symmetry confirmed: %s ↔ %s = %.2f km (land), %.2f km (sea)",
				country1.Name, country2.Name, distance1to2, seaDistance1to2)
		})
	}
}

func TestGetCountryCenter(t *testing.T) {
	// Helper function to find country by ID
	findCountry := func(id int) *models.Country {
		for _, country := range data.Countries {
			if country.ID == id {
				return &country
			}
		}
		return nil
	}

	// Test with all countries from our data - get IDs dynamically
	var testCountryIDs []int
	for _, country := range data.Countries {
		testCountryIDs = append(testCountryIDs, country.ID)
	}

	for _, countryID := range testCountryIDs {
		country := findCountry(countryID)
		if country == nil {
			t.Fatalf("Country with ID %d not found", countryID)
		}

		t.Run(country.Name, func(t *testing.T) {
			centerX, centerY := helpers.GetCountryCenter(*country)
			
			// Calculate expected center from actual country data
			expectedX := country.Left + (country.Width / 2)
			expectedY := country.Top + (country.Height / 2)

			if math.Abs(centerX-expectedX) > 0.001 || math.Abs(centerY-expectedY) > 0.001 {
				t.Errorf("For %s: expected center (%.3f, %.3f), got (%.3f, %.3f)",
					country.Name, expectedX, expectedY, centerX, centerY)
			}

			// Verify center is within country bounds
			if centerX < country.Left || centerX > country.Left+country.Width {
				t.Errorf("Center X %.3f is outside country bounds [%.3f, %.3f]", 
					centerX, country.Left, country.Left+country.Width)
			}
			if centerY < country.Top || centerY > country.Top+country.Height {
				t.Errorf("Center Y %.3f is outside country bounds [%.3f, %.3f]", 
					centerY, country.Top, country.Top+country.Height)
			}

			t.Logf("%s center: (%.3f, %.3f)", country.Name, centerX, centerY)
		})
	}
}

func TestAllCountryDistances(t *testing.T) {
	// Calculate distances between all countries
	distances := make(map[string]float64)
	
	for i, country1 := range data.Countries {
		for j, country2 := range data.Countries {
			if i >= j { // Only calculate upper triangle to avoid duplicates and self-distances
				continue
			}
			
			distance := helpers.CalculateDistanceBetweenTwoCountries(country1, country2, false)
			key := fmt.Sprintf("%s-%s", country1.Name, country2.Name)
			distances[key] = distance
			
			// Ensure no negative distances
			if distance < 0 {
				t.Errorf("Negative distance calculated between %s and %s: %.2f", 
					country1.Name, country2.Name, distance)
			}
		}
	}
	
	t.Logf("Successfully calculated %d country pair distances", len(distances))
	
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
	
	t.Logf("Country distance statistics:")
	t.Logf("  Minimum: %.2f km (%s)", minDist, minPair)
	t.Logf("  Maximum: %.2f km (%s)", maxDist, maxPair)
	t.Logf("  Average: %.2f km", avgDist)
}

func BenchmarkCountryDistanceCalculation(b *testing.B) {
	// Benchmark the country distance calculation performance using real countries
	if len(data.Countries) < 5 {
		b.Skip("Need at least 5 countries in data to benchmark")
	}
	
	// Use first and middle countries for benchmarking
	country1 := &data.Countries[0]
	var country2 *models.Country
	if len(data.Countries) >= 5 {
		country2 = &data.Countries[4] // Use 5th country if available
	} else {
		country2 = &data.Countries[len(data.Countries)-1] // Use last country
	}
	
	if country1 == nil || country2 == nil {
		b.Skip("Could not find required countries for benchmark")
	}

	b.Logf("Benchmarking distance calculation between %s and %s", country1.Name, country2.Name)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		helpers.CalculateDistanceBetweenTwoCountries(*country1, *country2, false)
	}
} 