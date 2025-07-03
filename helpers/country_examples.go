package helpers

import (
	"fmt"
	"ron/data"
	"ron/models"
	"sort"
	"strings"
)

// CountryDistanceExample represents a distance calculation example between countries
type CountryDistanceExample struct {
	Country1 models.Country
	Country2 models.Country
	Distance float64
	Category string
}

// GetCountryDistanceExamples returns interesting distance examples between countries
func GetCountryDistanceExamples() []CountryDistanceExample {
	var examples []CountryDistanceExample
	
	// Define interesting country pairs with categories
	interestingPairs := []struct {
		id1      int
		id2      int
		category string
	}{
		// Neighboring countries
		{1, 2, "Neighboring: Spain to Southern France"},
		{3, 4, "Neighboring: Northern France to Germany"},
		{6, 7, "Neighboring: Denmark to Norway"},
		{8, 9, "Neighboring: Poland to Czech Republic"},
		{9, 10, "Neighboring: Czech Republic to Hungary"},
		
		// Cross-continental
		{1, 10, "Cross-Continental: Spain to Hungary"},
		{5, 8, "Cross-Continental: UK to Poland"},
		{7, 10, "Cross-Continental: Norway to Hungary"},
		
		// Strategic routes
		{5, 3, "Strategic: UK to France (Channel crossing)"},
		{4, 8, "Strategic: Germany to Poland (Historical route)"},
		{2, 4, "Strategic: Southern France to Germany"},
	}
	
	// Helper function to find country by ID
	findCountry := func(id int) *models.Country {
		for _, country := range data.Countries {
			if country.ID == id {
				return &country
			}
		}
		return nil
	}
	
	// Calculate distances for all interesting pairs
	for _, pair := range interestingPairs {
		country1 := findCountry(pair.id1)
		country2 := findCountry(pair.id2)
		
		if country1 != nil && country2 != nil {
			distance := CalculateDistanceBetweenTwoCountries(*country1, *country2, false)
			examples = append(examples, CountryDistanceExample{
				Country1: *country1,
				Country2: *country2,
				Distance: distance,
				Category: pair.category,
			})
		}
	}
	
	// Sort by distance
	sort.Slice(examples, func(i, j int) bool {
		return examples[i].Distance < examples[j].Distance
	})
	
	return examples
}

// PrintCountryDistanceExamples prints formatted distance examples between countries
func PrintCountryDistanceExamples() {
	examples := GetCountryDistanceExamples()
	
	fmt.Println("🗺️ REBIRTH OF NATIONS - COUNTRY DISTANCE CALCULATIONS")
	fmt.Println(strings.Repeat("=", 65))
	fmt.Println()
	
	currentCategory := ""
	for _, example := range examples {
		if example.Category != currentCategory {
			currentCategory = example.Category
			fmt.Printf("\n📏 %s\n", currentCategory)
			fmt.Println(strings.Repeat("-", 45))
		}
		
		fmt.Printf("  %s → %s: %.1f km\n",
			example.Country1.Name,
			example.Country2.Name,
			example.Distance)
	}
	
	fmt.Println("\n📊 COUNTRY DISTANCE STATISTICS")
	fmt.Println(strings.Repeat("-", 25))
	
	if len(examples) > 0 {
		shortest := examples[0]
		longest := examples[len(examples)-1]
		
		fmt.Printf("  Shortest: %.1f km (%s → %s)\n",
			shortest.Distance, shortest.Country1.Name, shortest.Country2.Name)
		fmt.Printf("  Longest:  %.1f km (%s → %s)\n",
			longest.Distance, longest.Country1.Name, longest.Country2.Name)
		
		var total float64
		for _, example := range examples {
			total += example.Distance
		}
		average := total / float64(len(examples))
		fmt.Printf("  Average:  %.1f km\n", average)
	}
}

// FindClosestCountries finds the N closest countries to a given country
func FindClosestCountries(countryID int, n int) []CountryDistanceExample {
	var results []CountryDistanceExample
	
	// Find the target country
	var targetCountry *models.Country
	for _, country := range data.Countries {
		if country.ID == countryID {
			targetCountry = &country
			break
		}
	}
	
	if targetCountry == nil {
		return results
	}
	
	// Calculate distances to all other countries
	for _, country := range data.Countries {
		if country.ID != countryID {
			distance := CalculateDistanceBetweenTwoCountries(*targetCountry, country, false)
			results = append(results, CountryDistanceExample{
				Country1: *targetCountry,
				Country2: country,
				Distance: distance,
				Category: "Proximity",
			})
		}
	}
	
	// Sort by distance and return top N
	sort.Slice(results, func(i, j int) bool {
		return results[i].Distance < results[j].Distance
	})
	
	if n > len(results) {
		n = len(results)
	}
	
	return results[:n]
}

// GetAllCountryDistances returns all country-to-country distances
func GetAllCountryDistances() map[string]float64 {
	distances := make(map[string]float64)
	
	for i, country1 := range data.Countries {
		for j, country2 := range data.Countries {
			if i >= j { // Only calculate upper triangle to avoid duplicates
				continue
			}
			
			distance := CalculateDistanceBetweenTwoCountries(country1, country2, false)
			key := fmt.Sprintf("%s-%s", country1.Name, country2.Name)
			distances[key] = distance
		}
	}
	
	return distances
}

// PrintCountryCenters prints the center coordinates of all countries
func PrintCountryCenters() {
	fmt.Println("🎯 COUNTRY CENTERS")
	fmt.Println(strings.Repeat("=", 40))
	
	for _, country := range data.Countries {
		centerX, centerY := GetCountryCenter(country)
		fmt.Printf("  %s: (%.1f, %.1f)\n", country.Name, centerX, centerY)
	}
} 