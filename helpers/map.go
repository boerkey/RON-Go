package helpers

import (
	"math"
	"ron/data"
	"ron/enums"
	"ron/models"
)

func CalculateDistanceBetweenTwoRegions(region1, region2 models.Region) float64 {
	// Calculate Euclidean distance using Figma coordinates
	// This gives us pixel distance which we can convert to game distance units
	deltaX := region1.Left - region2.Left
	deltaY := region1.Top - region2.Top
	
	pixelDistance := math.Sqrt(deltaX*deltaX + deltaY*deltaY)
	
	// Convert pixel distance to game units
	// Assuming 1 pixel ≈ 1 km for simplicity (you can adjust this scale factor)
	gameDistance := pixelDistance * 1.0
	
	return gameDistance
}

// CalculateDistanceBetweenTwoCountries calculates distance between country centers
func CalculateDistanceBetweenTwoCountries(country1, country2 models.Country) float64 {
	// Calculate the center point of each country using their bounding box
	center1X := country1.Left + (country1.Width / 2)
	center1Y := country1.Top + (country1.Height / 2)
	
	center2X := country2.Left + (country2.Width / 2)
	center2Y := country2.Top + (country2.Height / 2)
	
	// Calculate Euclidean distance between centers
	deltaX := center1X - center2X
	deltaY := center1Y - center2Y
	
	pixelDistance := math.Sqrt(deltaX*deltaX + deltaY*deltaY)
	
	// Convert pixel distance to game units (1 pixel ≈ 1 km)
	gameDistance := pixelDistance * 1.0
	
	return gameDistance
}

// GetCountryCenter returns the center coordinates of a country
func GetCountryCenter(country models.Country) (float64, float64) {
	centerX := country.Left + (country.Width / 2)
	centerY := country.Top + (country.Height / 2)
	return centerX, centerY
}

// canConnectByLand checks if there's a land path between two regions using BFS
func canConnectByLand(region1, region2 models.Region, allRegions []models.Region) bool {
	if region1.ID == region2.ID {
		return true
	}
	
	// Create a map for quick region lookup by ID
	regionMap := make(map[int]models.Region)
	for _, region := range allRegions {
		regionMap[region.ID] = region
	}
	
	// BFS to find path
	visited := make(map[int]bool)
	queue := []int{region1.ID}
	visited[region1.ID] = true
	
	for len(queue) > 0 {
		currentID := queue[0]
		queue = queue[1:]
		
		currentRegion := regionMap[currentID]
		
		// Check all neighbors
		for _, neighborID := range currentRegion.NeighboringRegions {
			neighborIDInt := int(neighborID)
			
			// Found target region
			if neighborIDInt == region2.ID {
				return true
			}
			
			// Add unvisited neighbors to queue
			if !visited[neighborIDInt] {
				visited[neighborIDInt] = true
				queue = append(queue, neighborIDInt)
			}
		}
	}
	
	return false
}

// canConnectBySea checks if two regions can connect by sea with enhanced logic
func canConnectBySea(region1, region2 models.Region) bool {
	// Both regions must have sea access
	if !region1.HasSeaConnection || !region2.HasSeaConnection {
		return false
	}
	
	// Enhanced sea connection logic
	// For now, we'll use geographic proximity as a proxy for connected sea zones
	// Calculate rough distance to determine if they're in connected waters
	
	dx := region1.Left - region2.Left
	dy := region1.Top - region2.Top
	distance := math.Sqrt(dx*dx + dy*dy)
	
	// If regions are very far apart (different continents), 
	// we assume they're not in connected sea zones
	// This is a simplified heuristic - in reality we'd need proper sea zone data
	maxSeaDistance := 800.0 // Rough threshold for connected waters
	
	return distance <= maxSeaDistance
}

func GetConnectionTypeBetweenTwoRegions(region1, region2 models.Region) []int {
	connectionTypes := []int{}
	
	// AIR connection is always possible between any two regions
	connectionTypes = append(connectionTypes, enums.AIR)
	
	// LAND connection using enhanced pathfinding
	// We need all regions for pathfinding - this is a limitation of the current design
	// In a real implementation, you'd pass allRegions as a parameter or use a service
	allRegions := data.Regions // Access to all regions for pathfinding
	
	if canConnectByLand(region1, region2, allRegions) {
		connectionTypes = append(connectionTypes, enums.LAND)
	}
	
	// SEA connection with enhanced logic
	if canConnectBySea(region1, region2) {
		connectionTypes = append(connectionTypes, enums.SEA)
	}
	
	return connectionTypes
}