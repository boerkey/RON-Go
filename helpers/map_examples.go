package helpers

import (
	"fmt"
	"ron/data"
	"ron/models"
	"sort"
	"strings"
)

// RegionDistanceExample represents a distance calculation example
type RegionDistanceExample struct {
	Region1  models.Region
	Region2  models.Region
	Distance float64
	Category string
}

// GetInterestingDistanceExamples returns interesting distance examples across the map
func GetInterestingDistanceExamples() []RegionDistanceExample {
	var examples []RegionDistanceExample
	
	// Define interesting region pairs with categories
	interestingPairs := []struct {
		id1      int
		id2      int
		category string
	}{
		// Cross-continental examples
		{1, 27, "Cross-Continental: Spain to Hungary"},
		{15, 30, "Cross-Continental: UK to Balkans"},
		{19, 3, "Cross-Continental: Norway to Southern Spain"},
		
		// Neighboring countries
		{8, 11, "Neighboring: France to Germany"},
		{17, 19, "Neighboring: Denmark to Norway"},
		{25, 27, "Neighboring: Czech Republic to Hungary"},
		
		// Same country regions
		{1, 2, "Same Country: Northern to Central Spain"},
		{21, 24, "Same Country: Baltic States to Polish Coast"},
		{17, 18, "Same Country: Danish regions"},
		
		// Strategic routes
		{15, 8, "Strategic: UK to France (Channel crossing)"},
		{6, 13, "Strategic: Southern France to Alpine regions"},
		{22, 11, "Strategic: Poland to Germany (Historical route)"},
	}
	
	// Helper function to find region by ID
	findRegion := func(id int) *models.Region {
		for _, region := range data.Regions {
			if region.ID == id {
				return &region
			}
		}
		return nil
	}
	
	// Calculate distances for all interesting pairs
	for _, pair := range interestingPairs {
		region1 := findRegion(pair.id1)
		region2 := findRegion(pair.id2)
		
		if region1 != nil && region2 != nil {
			distance := CalculateDistanceBetweenTwoRegions(*region1, *region2)
			examples = append(examples, RegionDistanceExample{
				Region1:  *region1,
				Region2:  *region2,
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

// PrintDistanceExamples prints formatted distance examples
func PrintDistanceExamples() {
	examples := GetInterestingDistanceExamples()
	
	fmt.Println("🗺️ REBIRTH OF NATIONS - DISTANCE CALCULATIONS")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println()
	
	currentCategory := ""
	for _, example := range examples {
		if example.Category != currentCategory {
			currentCategory = example.Category
			fmt.Printf("\n📏 %s\n", currentCategory)
			fmt.Println(strings.Repeat("-", 40))
		}
		
		fmt.Printf("  %s → %s: %.1f km\n",
			example.Region1.Name,
			example.Region2.Name,
			example.Distance)
	}
	
	fmt.Println("\n📊 DISTANCE STATISTICS")
	fmt.Println(strings.Repeat("-", 20))
	
	if len(examples) > 0 {
		shortest := examples[0]
		longest := examples[len(examples)-1]
		
		fmt.Printf("  Shortest: %.1f km (%s → %s)\n",
			shortest.Distance, shortest.Region1.Name, shortest.Region2.Name)
		fmt.Printf("  Longest:  %.1f km (%s → %s)\n",
			longest.Distance, longest.Region1.Name, longest.Region2.Name)
		
		var total float64
		for _, example := range examples {
			total += example.Distance
		}
		average := total / float64(len(examples))
		fmt.Printf("  Average:  %.1f km\n", average)
	}
}

// GetRegionNeighborDistances calculates distances to all neighboring regions
func GetRegionNeighborDistances(regionID int) map[string]float64 {
	distances := make(map[string]float64)
	
	// Find the target region
	var targetRegion *models.Region
	for _, region := range data.Regions {
		if region.ID == regionID {
			targetRegion = &region
			break
		}
	}
	
	if targetRegion == nil {
		return distances
	}
	
	// Calculate distances to all neighboring regions
	for _, neighborID := range targetRegion.NeighboringRegions {
		for _, region := range data.Regions {
			if region.ID == int(neighborID) {
				distance := CalculateDistanceBetweenTwoRegions(*targetRegion, region)
				distances[region.Name] = distance
				break
			}
		}
	}
	
	return distances
}

// FindClosestRegions finds the N closest regions to a given region
func FindClosestRegions(regionID int, n int) []RegionDistanceExample {
	var results []RegionDistanceExample
	
	// Find the target region
	var targetRegion *models.Region
	for _, region := range data.Regions {
		if region.ID == regionID {
			targetRegion = &region
			break
		}
	}
	
	if targetRegion == nil {
		return results
	}
	
	// Calculate distances to all other regions
	for _, region := range data.Regions {
		if region.ID != regionID {
			distance := CalculateDistanceBetweenTwoRegions(*targetRegion, region)
			results = append(results, RegionDistanceExample{
				Region1:  *targetRegion,
				Region2:  region,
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